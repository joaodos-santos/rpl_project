export interface AerodromeFileInfo {
  fir: string;
  configured: boolean;
  count: number;
  updatedAt?: string;
}

export interface CindactaSummary {
  fir: string;
  slug: string;
  cindacta: string;
  region: string;
  usesAerodromesFile: boolean;
  exclusionRuleCount: number;
  modificationRuleCount: number;
  aerodromes: AerodromeFileInfo;
}

export interface CGNAStatus {
  available: boolean;
  info: string;
  portalUrl: string;
}

export interface RuleMetadata {
  id: string;
  fir: string;
  order: number;
  kind: 'exclusion' | 'modification';
  description: string;
  enabled: boolean;
}

export interface RuleStat {
  rule: RuleMetadata;
  count: number;
  callsignCounts?: Record<string, number>;
}

export interface InfoSummary {
  reprocessedWarning?: string;
  fir: string;
  date: string;
  totalRead: number;
  totalRemoved: number;
  totalModifiedPlans: number;
  totalModifications: number;
  totalResulting: number;
}

export type PlanViewStatus = 'unchanged' | 'modified' | 'removed';

export interface PlanView {
  index: number;
  callsign: string;
  adep: string;
  ades: string;
  status: PlanViewStatus;
  originalLines: string[];
  correctedLines?: string[];
  excludedBy?: RuleMetadata;
  modifiedBy?: RuleMetadata[];
}

export interface CountItem {
  code: string;
  label: string;
  count: number;
}

export interface HourBucket {
  hour: number;
  label: string;
  count: number;
}

export interface CycleDayStats {
  date: string;
  displayDate: string;
  shortDate: string;
  dayOfWeek: number;
  shortLabel: string;
  axisLabel: string;
  fullLabel: string;
  count: number;
  hourlyDistribution: HourBucket[];
}

export interface DashboardSummary {
  totalRead: number;
  totalResulting: number;
  totalRemoved: number;
  totalModifiedPlans: number;
  totalModifications: number;
  totalWeeklyFlights: number;
  uniqueOperators: number;
  uniqueADEPs: number;
  uniqueADESs: number;
  uniqueRoutePairs: number;
  uniqueAircraftTypes: number;
}

export interface DashboardSnapshot {
  schemaVersion: string;
  rplName?: string;
  fir: string;
  rplDate: string;
  cycleStartDate: string;
  cycleEndDate: string;
  generatedAt: string;
  summary: DashboardSummary;
  byOperator: CountItem[];
  byADEP: CountItem[];
  byADES: CountItem[];
  byRoutePair: CountItem[];
  byAircraftType: CountItem[];
  cycleDays: CycleDayStats[];
}

export interface ValidateResponse {
  valid: boolean;
  fir?: string;
  date?: string;
  totalPlans?: number;
  filename?: string;
  error?: string;
  errors?: string[];
}

export interface ProcessResponse {
  jobId: string;
  rplName: string;
  info: InfoSummary;
  infoText: string;
  files: {
    corrigido: string;
    removidos: string;
    estatistica: string;
    detalhado: string;
  };
  filenames: {
    corrigido: string;
    removidos: string;
    estatistica: string;
    detalhado: string;
  };
  exclusionStats: RuleStat[];
  modificationStats: RuleStat[];
  plans: PlanView[];
  dashboard: DashboardSnapshot;
}

export class ValidationApiError extends Error {
  errors: string[];
  constructor(errors: string[]) {
    super(errors[0] || 'Arquivo RPL inválido.');
    this.name = 'ValidationApiError';
    this.errors = errors;
  }
}

async function parseResponse<T>(res: Response): Promise<T> {
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const msg = typeof data?.error === 'string' ? data.error : `Erro inesperado (HTTP ${res.status})`;
    throw new Error(msg);
  }
  return data as T;
}

export async function fetchCindactas(): Promise<CindactaSummary[]> {
  const res = await fetch('/api/v1/cindactas');
  return parseResponse<CindactaSummary[]>(res);
}

export async function fetchCGNAStatus(): Promise<CGNAStatus> {
  const res = await fetch('/api/v1/cgna-status');
  return parseResponse<CGNAStatus>(res);
}

export async function validateRPLFile(fir: string, file: File): Promise<ValidateResponse> {
  const form = new FormData();
  form.append('file', file);
  const res = await fetch(`/api/v1/cindactas/${encodeURIComponent(fir)}/validate`, {
    method: 'POST',
    body: form,
  });
  const data = (await res.json().catch(() => ({}))) as ValidateResponse;
  if (!res.ok || !data.valid) {
    const list =
      Array.isArray(data.errors) && data.errors.length > 0
        ? data.errors
        : [data.error || `Falha na validação do arquivo (HTTP ${res.status})`];
    throw new ValidationApiError(list);
  }
  return data;
}

export async function processRPLFile(
  fir: string,
  file: File,
  rplName: string
): Promise<ProcessResponse> {
  const form = new FormData();
  form.append('file', file);
  form.append('rplName', rplName);
  const res = await fetch(`/api/v1/cindactas/${encodeURIComponent(fir)}/process`, {
    method: 'POST',
    body: form,
  });
  return parseResponse<ProcessResponse>(res);
}

export async function fetchAerodromesInfo(fir: string): Promise<AerodromeFileInfo> {
  const res = await fetch(`/api/v1/cindactas/${encodeURIComponent(fir)}/aerodromes`);
  return parseResponse<AerodromeFileInfo>(res);
}

export interface RuleConditionNode {
  all?: RuleConditionNode[];
  any?: RuleConditionNode[];
  not?: RuleConditionNode;
  field?: string;
  op?: string;
  value?: string;
  values?: string[];
  index?: number;
  intValue?: number;
}

export interface RuleConditionGroup {
  all?: RuleConditionNode[];
  any?: RuleConditionNode[];
  not?: RuleConditionNode;
}

export interface RuleActionSpec {
  type: string;
  when?: RuleConditionGroup;
  stopIfApplied?: boolean;
  field?: string;
  target?: string;
  sequence?: string[];
  tokens?: string[];
  value?: string;
  values?: string[];
  location?: string;
  elapsed?: string;
  index?: number;
  avoidDuplicate?: boolean;
}

export interface RuleImpactView {
  count: number;
  callsigns: string[];
  callsignCounts?: Record<string, number>;
}

export interface RuleItemView {
  id: string;
  fir: string;
  order: number;
  kind: 'exclusion' | 'modification';
  enabled: boolean;
  automatic?: boolean;
  description: string;
  conditions?: RuleConditionGroup;
  actions?: RuleActionSpec[];
  impact?: RuleImpactView;
}

export interface RulesListResponse {
  fir: string;
  cindacta: string;
  region: string;
  aerodromes: AerodromeFileInfo;
  jobId?: string;
  jobMatched: boolean;
  exclusions: RuleItemView[];
  modifications: RuleItemView[];
}

export interface WikiResponse {
  content: string;
  updatedAt: string;
}

export async function fetchWiki(): Promise<WikiResponse> {
  const res = await fetch('/api/v1/wiki');
  return parseResponse<WikiResponse>(res);
}

export async function fetchCindactaRules(
  fir: string,
  jobId?: string
): Promise<RulesListResponse> {
  const qs = jobId ? `?jobId=${encodeURIComponent(jobId)}` : '';
  const res = await fetch(`/api/v1/cindactas/${encodeURIComponent(fir)}/rules${qs}`);
  return parseResponse<RulesListResponse>(res);
}

export async function replaceAerodromesFile(
  fir: string,
  file: File
): Promise<{ message: string; aerodromes: AerodromeFileInfo }> {
  const form = new FormData();
  form.append('file', file);
  const res = await fetch(`/api/v1/cindactas/${encodeURIComponent(fir)}/aerodromes`, {
    method: 'POST',
    body: form,
  });
  return parseResponse<{ message: string; aerodromes: AerodromeFileInfo }>(res);
}
