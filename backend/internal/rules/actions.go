package rules

import (
	"fmt"
	"strings"

	"rpl-v2/internal/domain"
)

type compiledAction struct {
	when          compiledCondition
	stopIfApplied bool
	exec          func(p *domain.Plan) bool
}

// CompileExclusionRule valida e compila uma RuleDefinition de exclusão para uso em tempo real.
func CompileExclusionRule(defaultFIR domain.FIR, def RuleDefinition) (ExclusionRule, error) {
	if strings.TrimSpace(def.ID) == "" {
		return nil, fmt.Errorf("regra de exclusão sem ID")
	}
	fir := def.FIR
	if fir == "" {
		fir = defaultFIR
	}
	condFn, err := compileConditionGroup(def.Conditions)
	if err != nil {
		return nil, fmt.Errorf("regra %s: erro nas condições: %w", def.ID, err)
	}
	return FuncExclusionRule{
		Meta: domain.RuleMetadata{
			ID:          def.ID,
			FIR:         fir,
			Order:       def.Order,
			Kind:        domain.RuleKindExclusion,
			Description: def.Description,
			Enabled:     def.Enabled,
		},
		Matcher: condFn,
	}, nil
}

// CompileModificationRule valida e compila uma RuleDefinition de modificação para uso em tempo real.
func CompileModificationRule(defaultFIR domain.FIR, def RuleDefinition) (ModificationRule, error) {
	if strings.TrimSpace(def.ID) == "" {
		return nil, fmt.Errorf("regra de modificação sem ID")
	}
	if len(def.Actions) == 0 {
		return nil, fmt.Errorf("regra de modificação %s não possui ações definidas", def.ID)
	}
	fir := def.FIR
	if fir == "" {
		fir = defaultFIR
	}

	condFn, err := compileConditionGroup(def.Conditions)
	if err != nil {
		return nil, fmt.Errorf("regra %s: erro nas condições: %w", def.ID, err)
	}

	actions := make([]compiledAction, 0, len(def.Actions))
	for i, spec := range def.Actions {
		act, err := compileActionSpec(spec)
		if err != nil {
			return nil, fmt.Errorf("regra %s: action[%d] (%s): %w", def.ID, i, spec.Type, err)
		}
		actions = append(actions, act)
	}

	return FuncModificationRule{
		Meta: domain.RuleMetadata{
			ID:          def.ID,
			FIR:         fir,
			Order:       def.Order,
			Kind:        domain.RuleKindModification,
			Description: def.Description,
			Enabled:     def.Enabled,
		},
		Applier: func(p *domain.Plan) bool {
			if !condFn(p) {
				return false
			}
			applied := false
			for _, act := range actions {
				if act.when != nil && !act.when(p) {
					continue
				}
				if act.exec(p) {
					applied = true
					if act.stopIfApplied {
						break
					}
				}
			}
			return applied
		},
	}, nil
}

func compileActionSpec(spec ActionSpec) (compiledAction, error) {
	var whenFn compiledCondition
	if spec.When != nil {
		fn, err := compileConditionGroup(spec.When)
		if err != nil {
			return compiledAction{}, fmt.Errorf("when: %w", err)
		}
		whenFn = fn
	}

	actType := strings.ToLower(strings.TrimSpace(spec.Type))
	var execFn func(p *domain.Plan) bool

	switch actType {
	case "replace_token":
		if spec.Target == "" || len(spec.Tokens) == 0 {
			return compiledAction{}, fmt.Errorf("replace_token exige target e tokens")
		}
		target := spec.Target
		tokens := expandActionTokens(spec.Tokens)
		execFn = func(p *domain.Plan) bool {
			return p.ReplaceFirstToken(target, tokens...)
		}

	case "replace_all_tokens":
		if spec.Target == "" || len(spec.Tokens) == 0 {
			return compiledAction{}, fmt.Errorf("replace_all_tokens exige target e tokens")
		}
		target := spec.Target
		tokens := expandActionTokens(spec.Tokens)
		execFn = func(p *domain.Plan) bool {
			changed := false
			out := make([]string, 0, len(p.Route))
			for _, tok := range p.Route {
				if tok == target {
					out = append(out, tokens...)
					changed = true
				} else {
					out = append(out, tok)
				}
			}
			if changed {
				p.Route = out
			}
			return changed
		}

	case "replace_sequence":
		if len(spec.Sequence) == 0 {
			return compiledAction{}, fmt.Errorf("replace_sequence exige sequence")
		}
		seq := copyStrings(spec.Sequence)
		tokens := expandActionTokens(spec.Tokens)
		execFn = func(p *domain.Plan) bool {
			idx := p.SubsequenceIndex(seq...)
			if idx < 0 {
				return false
			}
			p.ReplaceRange(idx, len(seq), tokens...)
			return true
		}

	case "insert_before_token":
		if spec.Target == "" || len(spec.Tokens) == 0 {
			return compiledAction{}, fmt.Errorf("insert_before_token exige target e tokens")
		}
		target := spec.Target
		tokens := expandActionTokens(spec.Tokens)
		avoidDup := spec.AvoidDuplicate
		execFn = func(p *domain.Plan) bool {
			idx := p.TokenIndex(target)
			if idx < 0 {
				return false
			}
			if avoidDup && idx >= len(tokens) && equalStringSlice(p.Route[idx-len(tokens):idx], tokens) {
				return false
			}
			p.InsertBeforeIndex(idx, tokens...)
			return true
		}

	case "insert_after_token":
		if spec.Target == "" || len(spec.Tokens) == 0 {
			return compiledAction{}, fmt.Errorf("insert_after_token exige target e tokens")
		}
		target := spec.Target
		tokens := expandActionTokens(spec.Tokens)
		avoidDup := spec.AvoidDuplicate
		execFn = func(p *domain.Plan) bool {
			idx := p.TokenIndex(target)
			if idx < 0 {
				return false
			}
			if avoidDup && idx+1+len(tokens) <= len(p.Route) && equalStringSlice(p.Route[idx+1:idx+1+len(tokens)], tokens) {
				return false
			}
			p.InsertAfterIndex(idx, tokens...)
			return true
		}

	case "insert_at_index":
		if spec.Index == nil || len(spec.Tokens) == 0 {
			return compiledAction{}, fmt.Errorf("insert_at_index exige index e tokens")
		}
		idx := *spec.Index
		tokens := expandActionTokens(spec.Tokens)
		avoidDup := spec.AvoidDuplicate
		execFn = func(p *domain.Plan) bool {
			if idx < 0 || idx > len(p.Route) {
				return false
			}
			if avoidDup && idx+len(tokens) <= len(p.Route) && equalStringSlice(p.Route[idx:idx+len(tokens)], tokens) {
				return false
			}
			p.InsertBeforeIndex(idx, tokens...)
			return true
		}

	case "remove_token":
		target := spec.Target
		if target == "" {
			target = spec.Value
		}
		if target == "" {
			return compiledAction{}, fmt.Errorf("remove_token exige target")
		}
		execFn = func(p *domain.Plan) bool {
			return p.RemoveFirstToken(target)
		}

	case "remove_all_tokens":
		target := spec.Target
		if target == "" {
			target = spec.Value
		}
		if target == "" {
			return compiledAction{}, fmt.Errorf("remove_all_tokens exige target")
		}
		execFn = func(p *domain.Plan) bool {
			return p.RemoveAllTokens(target)
		}

	case "remove_sequence":
		if len(spec.Sequence) == 0 {
			return compiledAction{}, fmt.Errorf("remove_sequence exige sequence")
		}
		seq := copyStrings(spec.Sequence)
		execFn = func(p *domain.Plan) bool {
			idx := p.SubsequenceIndex(seq...)
			if idx < 0 {
				return false
			}
			p.ReplaceRange(idx, len(seq))
			return true
		}

	case "append_tokens":
		if len(spec.Tokens) == 0 {
			return compiledAction{}, fmt.Errorf("append_tokens exige tokens")
		}
		tokens := expandActionTokens(spec.Tokens)
		avoidDup := spec.AvoidDuplicate
		execFn = func(p *domain.Plan) bool {
			if avoidDup {
				toAdd := make([]string, 0, len(tokens))
				for _, tok := range tokens {
					if !p.HasToken(tok) {
						toAdd = append(toAdd, tok)
					}
				}
				if len(toAdd) == 0 {
					return false
				}
				p.AppendTokens(toAdd...)
				return true
			}
			p.AppendTokens(tokens...)
			return true
		}

	case "set_route_keep_speed_level":
		if len(spec.Tokens) == 0 {
			return compiledAction{}, fmt.Errorf("set_route_keep_speed_level exige tokens")
		}
		tokens := expandActionTokens(spec.Tokens)
		execFn = func(p *domain.Plan) bool {
			p.SetRouteKeepSpeedLevel(tokens...)
			return true
		}

	case "set_route_full":
		if len(spec.Tokens) == 0 {
			return compiledAction{}, fmt.Errorf("set_route_full exige tokens")
		}
		tokens := expandActionTokens(spec.Tokens)
		execFn = func(p *domain.Plan) bool {
			p.SetRouteFull(tokens...)
			return true
		}

	case "remove_eet":
		targets := copyStrings(spec.Values)
		if len(targets) == 0 {
			if spec.Target != "" {
				targets = []string{spec.Target}
			} else if spec.Value != "" {
				targets = []string{spec.Value}
			} else if spec.Location != "" {
				targets = []string{spec.Location}
			}
		}
		if len(targets) == 0 {
			return compiledAction{}, fmt.Errorf("remove_eet exige target, value, location ou values")
		}
		execFn = func(p *domain.Plan) bool {
			removed := false
			for _, loc := range targets {
				if p.RemoveEET(loc) {
					removed = true
				}
			}
			return removed
		}

	case "insert_eet":
		loc := spec.Location
		if loc == "" {
			loc = spec.Target
		}
		if len(loc) != 4 {
			return compiledAction{}, fmt.Errorf("insert_eet exige location de 4 caracteres, obtido %q", loc)
		}
		elapsed := spec.Elapsed
		if elapsed == "" {
			elapsed = spec.Value
		}
		avoidDup := spec.AvoidDuplicate
		execFn = func(p *domain.Plan) bool {
			if avoidDup && p.HasEETLocation(loc) {
				return false
			}
			p.InsertEET(loc, elapsed)
			return true
		}

	case "replace_eet_location":
		oldLoc := spec.Target
		newLoc := spec.Value
		if newLoc == "" {
			newLoc = spec.Location
		}
		if len(oldLoc) != 4 || len(newLoc) != 4 {
			return compiledAction{}, fmt.Errorf("replace_eet_location exige target e value de 4 caracteres")
		}
		execFn = func(p *domain.Plan) bool {
			return p.ReplaceEETLocation(oldLoc, newLoc)
		}

	case "keep_only_last_eet":
		execFn = func(p *domain.Plan) bool {
			return p.KeepOnlyLastEET()
		}

	case "add_pbn":
		codes := nonEmptyValues(spec.Values, spec.Value)
		if len(codes) == 0 {
			return compiledAction{}, fmt.Errorf("add_pbn exige value ou values")
		}
		execFn = func(p *domain.Plan) bool {
			return p.AddPBN(codes...)
		}

	case "remove_pbn":
		codes := nonEmptyValues(spec.Values, spec.Value)
		if len(codes) == 0 {
			return compiledAction{}, fmt.Errorf("remove_pbn exige value ou values")
		}
		execFn = func(p *domain.Plan) bool {
			return p.RemovePBN(codes...)
		}

	case "set_pbn":
		codes := nonEmptyValues(spec.Values, spec.Value)
		execFn = func(p *domain.Plan) bool {
			return p.SetPBN(codes...)
		}

	case "set_field":
		field := strings.ToLower(strings.TrimSpace(spec.Field))
		if field == "" {
			return compiledAction{}, fmt.Errorf("set_field exige field")
		}
		// Valida antecipadamente se o campo é suportado.
		probe := &domain.Plan{}
		if _, err := probe.SetScalarField(field, spec.Value); err != nil {
			return compiledAction{}, err
		}
		val := spec.Value
		execFn = func(p *domain.Plan) bool {
			changed, _ := p.SetScalarField(field, val)
			return changed
		}

	case "append_rmk":
		if strings.TrimSpace(spec.Value) == "" {
			return compiledAction{}, fmt.Errorf("append_rmk exige value")
		}
		val := spec.Value
		execFn = func(p *domain.Plan) bool {
			return p.AppendRMK(val)
		}

	case "remove_rmk":
		val := spec.Value
		if val == "" {
			val = spec.Target
		}
		execFn = func(p *domain.Plan) bool {
			return p.RemoveRMK(val)
		}

	default:
		return compiledAction{}, fmt.Errorf("tipo de ação desconhecido: %q", spec.Type)
	}

	return compiledAction{
		when:          whenFn,
		stopIfApplied: spec.StopIfApplied,
		exec:          execFn,
	}, nil
}

func expandActionTokens(tokens []string) []string {
	out := make([]string, 0, len(tokens))
	for _, t := range tokens {
		out = append(out, strings.Fields(t)...)
	}
	return out
}

func copyStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, len(in))
	copy(out, in)
	return out
}

func nonEmptyValues(values []string, single string) []string {
	if len(values) > 0 {
		return copyStrings(values)
	}
	if strings.TrimSpace(single) != "" {
		return []string{single}
	}
	return nil
}
