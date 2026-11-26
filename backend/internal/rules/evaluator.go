package rules

import (
	"fmt"
	"regexp"
	"strings"

	"rpl-v2/internal/domain"
)

type compiledCondition func(p *domain.Plan) bool

type fieldKind int

const (
	fieldKindInvalid fieldKind = iota
	fieldKindScalar
	fieldKindList
)

func classifyField(field string) (string, fieldKind) {
	f := strings.ToLower(strings.TrimSpace(field))
	switch f {
	case "callsign", "operator", "adep", "ades",
		"aircraft", "aircraft_type", "eobt",
		"days", "days_of_week", "valid_from", "valid_to",
		"speed", "level", "rmk",
		"line0", "line1", "line2", "line3":
		return f, fieldKindScalar
	case "route", "eet", "eet_full", "pbn":
		return f, fieldKindList
	default:
		return f, fieldKindInvalid
	}
}

func extractScalarField(p *domain.Plan, field string) string {
	switch field {
	case "callsign":
		return p.Callsign
	case "operator":
		return p.Operator
	case "adep":
		return p.ADEP
	case "ades":
		return p.ADES
	case "aircraft", "aircraft_type":
		return p.AircraftType
	case "eobt":
		return p.EOBT
	case "days", "days_of_week":
		return p.DaysOfWeek
	case "valid_from":
		return p.ValidFrom
	case "valid_to":
		return p.ValidTo
	case "speed":
		return p.Speed
	case "level":
		return p.Level
	case "rmk":
		return p.RMK()
	case "line0":
		return p.Line0
	case "line1":
		return strings.Join(p.Route, " ")
	case "line2":
		return p.Line2Raw
	case "line3":
		return p.Line3
	default:
		return ""
	}
}

func extractListField(p *domain.Plan, field string) []string {
	switch field {
	case "route":
		return p.Route
	case "eet":
		out := make([]string, len(p.EET))
		for i, e := range p.EET {
			out[i] = e.Location
		}
		return out
	case "eet_full":
		out := make([]string, len(p.EET))
		for i, e := range p.EET {
			out[i] = e.Location + e.Elapsed
		}
		return out
	case "pbn":
		return p.PBN
	default:
		return nil
	}
}

func compileConditionGroup(g *ConditionGroup) (compiledCondition, error) {
	if g == nil {
		return func(*domain.Plan) bool { return true }, nil
	}

	var allFns []compiledCondition
	for i, node := range g.All {
		fn, err := compileConditionNode(node)
		if err != nil {
			return nil, fmt.Errorf("all[%d]: %w", i, err)
		}
		allFns = append(allFns, fn)
	}

	var anyFns []compiledCondition
	for i, node := range g.Any {
		fn, err := compileConditionNode(node)
		if err != nil {
			return nil, fmt.Errorf("any[%d]: %w", i, err)
		}
		anyFns = append(anyFns, fn)
	}

	var notFn compiledCondition
	if g.Not != nil {
		fn, err := compileConditionNode(*g.Not)
		if err != nil {
			return nil, fmt.Errorf("not: %w", err)
		}
		notFn = fn
	}

	return func(p *domain.Plan) bool {
		for _, fn := range allFns {
			if !fn(p) {
				return false
			}
		}
		if len(anyFns) > 0 {
			matchedAny := false
			for _, fn := range anyFns {
				if fn(p) {
					matchedAny = true
					break
				}
			}
			if !matchedAny {
				return false
			}
		}
		if notFn != nil && notFn(p) {
			return false
		}
		return true
	}, nil
}

func compileConditionNode(node ConditionNode) (compiledCondition, error) {
	isGroup := len(node.All) > 0 || len(node.Any) > 0 || node.Not != nil
	if isGroup {
		if node.Field != "" || node.Op != "" {
			return nil, fmt.Errorf("nó de condição não pode misturar grupo lógico (all/any/not) com field/op")
		}
		return compileConditionGroup(&ConditionGroup{
			All: node.All,
			Any: node.Any,
			Not: node.Not,
		})
	}

	field, kind := classifyField(node.Field)
	if kind == fieldKindInvalid {
		return nil, fmt.Errorf("campo de condição desconhecido: %q", node.Field)
	}
	op := strings.ToLower(strings.TrimSpace(node.Op))

	if kind == fieldKindScalar {
		return compileScalarPredicate(field, op, node)
	}
	return compileListPredicate(field, op, node)
}

func compileScalarPredicate(field, op string, node ConditionNode) (compiledCondition, error) {
	switch op {
	case "equals":
		val := node.Value
		return func(p *domain.Plan) bool { return extractScalarField(p, field) == val }, nil
	case "not_equals":
		val := node.Value
		return func(p *domain.Plan) bool { return extractScalarField(p, field) != val }, nil
	case "in":
		set := toSet(node.Values)
		return func(p *domain.Plan) bool { return set[extractScalarField(p, field)] }, nil
	case "not_in":
		set := toSet(node.Values)
		return func(p *domain.Plan) bool { return !set[extractScalarField(p, field)] }, nil
	case "contains":
		val := node.Value
		return func(p *domain.Plan) bool { return strings.Contains(extractScalarField(p, field), val) }, nil
	case "not_contains":
		val := node.Value
		return func(p *domain.Plan) bool { return !strings.Contains(extractScalarField(p, field), val) }, nil
	case "starts_with":
		val := node.Value
		return func(p *domain.Plan) bool { return strings.HasPrefix(extractScalarField(p, field), val) }, nil
	case "ends_with":
		val := node.Value
		return func(p *domain.Plan) bool { return strings.HasSuffix(extractScalarField(p, field), val) }, nil
	case "regex", "not_regex":
		re, err := regexp.Compile(node.Value)
		if err != nil {
			return nil, fmt.Errorf("regex inválida %q: %w", node.Value, err)
		}
		negate := op == "not_regex"
		return func(p *domain.Plan) bool {
			m := re.MatchString(extractScalarField(p, field))
			if negate {
				return !m
			}
			return m
		}, nil
	case "exists":
		return func(p *domain.Plan) bool { return extractScalarField(p, field) != "" }, nil
	case "not_exists":
		return func(p *domain.Plan) bool { return extractScalarField(p, field) == "" }, nil
	case "length_eq", "length_gt", "length_gte", "length_lt", "length_lte":
		if node.IntValue == nil {
			return nil, fmt.Errorf("operador %q exige intValue", op)
		}
		target := *node.IntValue
		return func(p *domain.Plan) bool {
			return compareLength(len(extractScalarField(p, field)), op, target)
		}, nil
	default:
		return nil, fmt.Errorf("operador %q não suportado para campo escalar %q", op, field)
	}
}

func compileListPredicate(field, op string, node ConditionNode) (compiledCondition, error) {
	switch op {
	case "contains":
		val := node.Value
		return func(p *domain.Plan) bool {
			for _, tok := range extractListField(p, field) {
				if tok == val {
					return true
				}
			}
			return false
		}, nil
	case "not_contains":
		val := node.Value
		return func(p *domain.Plan) bool {
			for _, tok := range extractListField(p, field) {
				if tok == val {
					return false
				}
			}
			return true
		}, nil
	case "equals":
		expected := node.Values
		if len(expected) == 0 && node.Value != "" {
			expected = strings.Fields(node.Value)
		}
		return func(p *domain.Plan) bool {
			return equalStringSlice(extractListField(p, field), expected)
		}, nil
	case "not_equals":
		expected := node.Values
		if len(expected) == 0 && node.Value != "" {
			expected = strings.Fields(node.Value)
		}
		return func(p *domain.Plan) bool {
			return !equalStringSlice(extractListField(p, field), expected)
		}, nil
	case "in":
		set := toSet(node.Values)
		return func(p *domain.Plan) bool {
			for _, tok := range extractListField(p, field) {
				if set[tok] {
					return true
				}
			}
			return false
		}, nil
	case "not_in":
		set := toSet(node.Values)
		return func(p *domain.Plan) bool {
			for _, tok := range extractListField(p, field) {
				if set[tok] {
					return false
				}
			}
			return true
		}, nil
	case "regex", "not_regex":
		re, err := regexp.Compile(node.Value)
		if err != nil {
			return nil, fmt.Errorf("regex inválida %q: %w", node.Value, err)
		}
		negate := op == "not_regex"
		return func(p *domain.Plan) bool {
			matched := false
			for _, tok := range extractListField(p, field) {
				if re.MatchString(tok) {
					matched = true
					break
				}
			}
			if negate {
				return !matched
			}
			return matched
		}, nil
	case "sequence", "not_sequence":
		if len(node.Values) == 0 {
			return nil, fmt.Errorf("operador %q exige lista non-empty em values", op)
		}
		seq := make([]string, len(node.Values))
		copy(seq, node.Values)
		negate := op == "not_sequence"
		return func(p *domain.Plan) bool {
			found := subsequenceIndex(extractListField(p, field), seq) >= 0
			if negate {
				return !found
			}
			return found
		}, nil
	case "token_at", "not_token_at":
		if node.Index == nil {
			return nil, fmt.Errorf("operador %q exige index", op)
		}
		idx := *node.Index
		negate := op == "not_token_at"
		if len(node.Values) > 0 {
			set := toSet(node.Values)
			return func(p *domain.Plan) bool {
				list := extractListField(p, field)
				pos := resolveIndex(len(list), idx)
				if pos < 0 {
					return negate
				}
				m := set[list[pos]]
				if negate {
					return !m
				}
				return m
			}, nil
		}
		val := node.Value
		return func(p *domain.Plan) bool {
			list := extractListField(p, field)
			pos := resolveIndex(len(list), idx)
			if pos < 0 {
				return negate
			}
			m := list[pos] == val
			if negate {
				return !m
			}
			return m
		}, nil
	case "exists":
		return func(p *domain.Plan) bool { return len(extractListField(p, field)) > 0 }, nil
	case "not_exists":
		return func(p *domain.Plan) bool { return len(extractListField(p, field)) == 0 }, nil
	case "length_eq", "length_gt", "length_gte", "length_lt", "length_lte":
		if node.IntValue == nil {
			return nil, fmt.Errorf("operador %q exige intValue", op)
		}
		target := *node.IntValue
		return func(p *domain.Plan) bool {
			return compareLength(len(extractListField(p, field)), op, target)
		}, nil
	default:
		return nil, fmt.Errorf("operador %q não suportado para campo de lista %q", op, field)
	}
}

func toSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, v := range values {
		set[v] = true
	}
	return set
}

func resolveIndex(length, idx int) int {
	if idx < 0 {
		idx = length + idx
	}
	if idx < 0 || idx >= length {
		return -1
	}
	return idx
}

func compareLength(actual int, op string, target int) bool {
	switch op {
	case "length_eq":
		return actual == target
	case "length_gt":
		return actual > target
	case "length_gte":
		return actual >= target
	case "length_lt":
		return actual < target
	case "length_lte":
		return actual <= target
	default:
		return false
	}
}

func subsequenceIndex(list, seq []string) int {
	if len(seq) == 0 || len(list) < len(seq) {
		return -1
	}
	for i := 0; i <= len(list)-len(seq); i++ {
		if equalStringSlice(list[i:i+len(seq)], seq) {
			return i
		}
	}
	return -1
}

func equalStringSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
