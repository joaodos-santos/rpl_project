import {
  AerodromeFileInfo,
  RuleActionSpec,
  RuleConditionGroup,
  RuleConditionNode,
  RuleItemView,
} from '../api/client';

export interface TranslatedPhrase {
  text: string;
  connectorBefore?: 'E' | 'OU' | 'SE';
  highlightValues?: string[];
}

export interface TranslatedRule {
  conditions: TranslatedPhrase[];
  actions: TranslatedPhrase[];
  searchIndex: string;
}

const fieldLabels: Record<string, string> = {
  adep: 'ADEP',
  ades: 'ADES',
  callsign: 'CALLSIGN',
  operator: 'Operador',
  aircraft: 'Aeronave',
  aircraft_type: 'Aeronave',
  eobt: 'EOBT',
  days: 'Dias da semana',
  days_of_week: 'Dias da semana',
  valid_from: 'Validade inicial',
  valid_to: 'Validade final',
  speed: 'Velocidade',
  level: 'Nível de voo',
  rmk: 'RMK',
  route: 'Rota',
  eet: 'EET',
  eet_full: 'EET',
  pbn: 'PBN',
  line0: 'Linha 0',
  line1: 'Rota',
  line2: 'Linha 2',
  line3: 'Linha 3',
};

function fieldName(raw?: string): string {
  if (!raw) return 'Campo';
  return fieldLabels[raw.toLowerCase()] || raw.toUpperCase();
}

function formatPattern(pattern: string): string {
  return pattern.replace(/\.\*$/g, '*');
}

function describeConditionNode(node: RuleConditionNode): string {
  if (node.all?.length || node.any?.length || node.not) {
    const parts = flattenConditionGroup(node);
    return parts.map((p, idx) => (idx > 0 && p.connectorBefore ? `${p.connectorBefore} ${p.text}` : p.text)).join(' ');
  }

  const field = (node.field || '').toLowerCase();
  const label = fieldName(field);
  const op = (node.op || '').toLowerCase();
  const val = node.value || '';
  const vals = node.values || [];

  switch (op) {
    case 'equals':
      return `${label} é ${val}`;
    case 'not_equals':
      return `${label} não é ${val}`;
    case 'in':
      if (vals.length === 1) return `${label} é ${vals[0]}`;
      if (vals.length <= 4) return `${label} é ${vals.join(', ')}`;
      return `${label} está entre (${vals.length}): ${vals.join(', ')}`;
    case 'not_in':
      return `${label} não está em: ${vals.join(', ')}`;
    case 'contains':
      return `${label} contém ${val}`;
    case 'not_contains':
      return `${label} não contém ${val}`;
    case 'starts_with':
      return `${label} inicia com ${val}`;
    case 'ends_with':
      return `${label} termina com ${val}`;
    case 'regex':
      return `${label} contém padrão ${formatPattern(val)}`;
    case 'not_regex':
      return `${label} não contém padrão ${formatPattern(val)}`;
    case 'sequence':
      return `${label} contém o trecho "${vals.join(' ')}"`;
    case 'not_sequence':
      return `${label} não contém o trecho "${vals.join(' ')}"`;
    case 'token_at': {
      const idx = node.index ?? 0;
      if (field === 'route' && idx === 1) {
        return `Rota inicia em ${val}`;
      }
      if (field === 'eet') {
        return `${idx + 1}º EET é ${val}`;
      }
      return `${label} na posição ${idx + 1} é ${val}`;
    }
    case 'not_token_at': {
      const idx = node.index ?? 0;
      if (field === 'eet') {
        return `${idx + 1}º EET não é ${val}`;
      }
      return `${label} na posição ${idx + 1} não é ${val}`;
    }
    case 'length_eq': {
      const n = node.intValue ?? 0;
      if (field === 'route' && n === 2) return 'Rota possui apenas 1 fixo/aerovia';
      if (field === 'eet') return `Possui exatamente ${n} EET${n === 1 ? '' : 's'}`;
      return `${label} tem tamanho igual a ${n}`;
    }
    case 'length_gt': {
      const n = node.intValue ?? 0;
      if (field === 'eet') return `Possui mais de ${n} EET${n === 1 ? '' : 's'}`;
      return `${label} tem mais de ${n} elementos`;
    }
    case 'length_gte': {
      const n = node.intValue ?? 0;
      if (field === 'eet') return `Possui pelo menos ${n} EET${n === 1 ? '' : 's'}`;
      return `${label} tem pelo menos ${n} elementos`;
    }
    case 'length_lt': {
      const n = node.intValue ?? 0;
      if (field === 'eet') return `Possui menos de ${n} EET${n === 1 ? '' : 's'}`;
      return `${label} tem menos de ${n} elementos`;
    }
    case 'length_lte': {
      const n = node.intValue ?? 0;
      if (field === 'eet') return `Possui até ${n} EET${n === 1 ? '' : 's'}`;
      return `${label} tem no máximo ${n} elementos`;
    }
    case 'exists':
      return `${label} está preenchido`;
    case 'not_exists':
      return `${label} está vazio`;
    default:
      return `${label} ${op} ${val || vals.join(', ')}`.trim();
  }
}

function flattenConditionGroup(group?: RuleConditionGroup): TranslatedPhrase[] {
  if (!group) return [];
  const out: TranslatedPhrase[] = [];

  if (group.all && group.all.length > 0) {
    group.all.forEach((node) => {
      out.push({
        text: describeConditionNode(node),
        connectorBefore: out.length > 0 ? 'E' : undefined,
      });
    });
  }

  if (group.any && group.any.length > 0) {
    const anyText = group.any.map((n) => describeConditionNode(n)).join(' OU ');
    out.push({
      text: group.any.length > 1 ? `(${anyText})` : anyText,
      connectorBefore: out.length > 0 ? 'E' : undefined,
    });
  }

  if (group.not) {
    out.push({
      text: `NÃO (${describeConditionNode(group.not)})`,
      connectorBefore: out.length > 0 ? 'E' : undefined,
    });
  }

  return out;
}

function describeActionCore(action: RuleActionSpec): string {
  const tokens = (action.tokens || []).join(' ');
  const seq = (action.sequence || []).join(' ');
  const vals = action.values || [];

  switch (action.type) {
    case 'replace_token':
      return `Substituir ${action.target} por ${tokens}`;
    case 'replace_all_tokens':
      return `Substituir todas as ocorrências de ${action.target} por ${tokens}`;
    case 'replace_sequence':
      return `Substituir trecho "${seq}" por "${tokens}"`;
    case 'insert_before_token':
      return `Inserir ${tokens} antes de ${action.target}`;
    case 'insert_after_token':
      return `Inserir ${tokens} após ${action.target}`;
    case 'insert_at_index':
      if (action.index === 1) {
        return `Inserir ${tokens} no início da rota`;
      }
      return `Inserir ${tokens} na posição ${(action.index ?? 0) + 1} da rota`;
    case 'remove_token':
      return `Remover ${action.target || action.value} da rota`;
    case 'remove_all_tokens':
      return `Remover todas as ocorrências de ${action.target || action.value} da rota`;
    case 'remove_sequence':
      return `Remover trecho "${seq}" da rota`;
    case 'append_tokens':
      return `Adicionar ${tokens} ao final da rota`;
    case 'set_route_keep_speed_level':
      return `Substituir rota por "${tokens}" (mantendo velocidade/nível)`;
    case 'set_route_full':
      return `Substituir rota completa por "${tokens}"`;
    case 'remove_eet': {
      const locs = vals.length > 0 ? vals : [action.target || action.value || action.location || ''].filter(Boolean);
      return `Remover ${locs.map((l) => `EET/${l}`).join(' e ')}`;
    }
    case 'insert_eet':
      return `Inserir EET/${action.location}${action.elapsed || ''}`;
    case 'replace_eet_location':
      return `Substituir EET/${action.target} por EET/${action.value || action.location}`;
    case 'keep_only_last_eet':
      return 'Manter apenas o último EET';
    case 'add_pbn':
      return `Adicionar PBN ${(vals.length ? vals : [action.value]).filter(Boolean).join(', ')}`;
    case 'remove_pbn':
      return `Remover PBN ${(vals.length ? vals : [action.value]).filter(Boolean).join(', ')}`;
    case 'set_pbn':
      return `Definir PBN como ${vals.join('')}`;
    case 'set_field':
      return `Alterar ${fieldName(action.field)} para ${action.value}`;
    case 'append_rmk':
      return `Adicionar "${action.value}" em RMK/`;
    case 'remove_rmk':
      return action.value ? `Remover "${action.value}" de RMK/` : 'Remover bloco RMK/';
    default:
      return action.type;
  }
}

function inferImplicitConditionsFromActions(actions?: RuleActionSpec[]): TranslatedPhrase[] {
  if (!actions || actions.length === 0) return [];
  const inferred: string[] = [];

  for (const act of actions) {
    switch (act.type) {
      case 'replace_token':
      case 'replace_all_tokens':
      case 'insert_before_token':
      case 'insert_after_token':
      case 'remove_token':
      case 'remove_all_tokens':
        if (act.target) inferred.push(`Rota contém ${act.target}`);
        break;
      case 'replace_sequence':
      case 'remove_sequence':
        if (act.sequence && act.sequence.length > 0) {
          inferred.push(`Rota contém o trecho "${act.sequence.join(' ')}"`);
        }
        break;
      case 'replace_eet_location':
        if (act.target) inferred.push(`Plano possui EET/${act.target}`);
        break;
      case 'remove_eet': {
        const locs =
          act.values && act.values.length > 0
            ? act.values
            : [act.target || act.value || act.location || ''].filter(Boolean);
        if (locs.length > 0) inferred.push(`Plano possui ${locs.map((l) => `EET/${l}`).join(' ou ')}`);
        break;
      }
      default:
        break;
    }
  }

  const unique = Array.from(new Set(inferred));
  const useOr = actions.length > 1 && actions.every((a) => a.type === 'replace_sequence');
  return unique.map((text, idx) => ({
    text,
    connectorBefore: idx > 0 ? (useOr ? 'OU' : 'E') : undefined,
  }));
}

export function translateRule(rule: RuleItemView, aerodromes?: AerodromeFileInfo): TranslatedRule {
  // Regra automática unificada de aerodromos.txt (BDS)
  if (rule.automatic) {
    const countLabel = aerodromes?.configured ? `${aerodromes.count} aeródromos cadastrados` : 'lista da BDS';
    const conds: TranslatedPhrase[] = [
      { text: `ADEP não consta em aerodromos.txt (${countLabel})` },
    ];
    const acts: TranslatedPhrase[] = [
      { text: 'Excluir o plano do arquivo corrigido (avaliada antes das demais regras)' },
    ];
    return {
      conditions: conds,
      actions: acts,
      searchIndex: `${rule.id} ${rule.description} aerodromos bds adep ${conds[0].text} ${acts[0].text}`.toLowerCase(),
    };
  }

  let conditions = flattenConditionGroup(rule.conditions);
  if (conditions.length === 0 && rule.kind === 'modification') {
    conditions = inferImplicitConditionsFromActions(rule.actions);
  }

  // Para regras com condição de ADEP/ADES mas cujo alvo (fixo/EET) está apenas na ação, enriquece o bloco SE.
  if (rule.kind === 'modification' && rule.conditions && rule.actions?.length === 1) {
    const act = rule.actions[0];
    const existingText = conditions.map((c) => c.text).join(' ').toUpperCase();
    if (
      (act.type === 'replace_token' ||
        act.type === 'remove_token' ||
        act.type === 'insert_before_token' ||
        act.type === 'insert_after_token') &&
      act.target &&
      !existingText.includes(act.target.toUpperCase())
    ) {
      conditions = [
        ...conditions,
        { text: `Rota contém ${act.target}`, connectorBefore: conditions.length > 0 ? 'E' : undefined },
      ];
    } else if (
      act.type === 'replace_sequence' &&
      act.sequence &&
      act.sequence.length > 0 &&
      !existingText.includes(act.sequence.join(' ').toUpperCase())
    ) {
      conditions = [
        ...conditions,
        {
          text: `Rota contém o trecho "${act.sequence.join(' ')}"`,
          connectorBefore: conditions.length > 0 ? 'E' : undefined,
        },
      ];
    } else if (
      act.type === 'remove_eet' &&
      !existingText.includes('EET')
    ) {
      const locs =
        act.values && act.values.length > 0
          ? act.values
          : [act.target || act.value || act.location || ''].filter(Boolean);
      if (locs.length > 0) {
        conditions = [
          ...conditions,
          {
            text: `Plano possui ${locs.map((l) => `EET/${l}`).join(' ou ')}`,
            connectorBefore: conditions.length > 0 ? 'E' : undefined,
          },
        ];
      }
    }
  }

  let actions: TranslatedPhrase[];
  if (rule.kind === 'exclusion') {
    actions = [{ text: 'Excluir o plano de voo (enviar para _REMOVIDOS.txt)' }];
  } else {
    actions = (rule.actions || []).map((act, idx) => {
      const core = describeActionCore(act);
      if (act.when) {
        const whenParts = flattenConditionGroup(act.when)
          .map((p, i) => (i > 0 && p.connectorBefore ? `${p.connectorBefore} ${p.text}` : p.text))
          .join(' ');
        return {
          text: `Se ${whenParts}: ${core}`,
          connectorBefore: idx > 0 ? 'E' : undefined,
        };
      }
      return {
        text: core,
        connectorBefore: idx > 0 ? (rule.actions?.[idx - 1]?.stopIfApplied ? 'OU' : 'E') : undefined,
      };
    });
  }

  const searchBlob = [
    rule.id,
    rule.description,
    ...conditions.map((c) => c.text),
    ...actions.map((a) => a.text),
  ]
    .join(' ')
    .toLowerCase();

  return {
    conditions,
    actions,
    searchIndex: searchBlob,
  };
}
