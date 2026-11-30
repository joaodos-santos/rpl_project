import React, { useEffect, useMemo, useState } from 'react';
import {
  RuleItemView,
  RulesListResponse,
  fetchCindactaRules,
} from '../api/client';
import { Layout } from '../components/Layout';
import { translateRule } from '../utils/ruleTranslator';

interface RulesPageProps {
  fir: string;
  activeJobId?: string;
  activeRplName?: string;
  onBackToTreatment: () => void;
  onNavigateHome: () => void;
  onOpenWiki: () => void;
  onOpenNotice: () => void;
}

type KindFilter = 'all' | 'exclusion' | 'modification';

const firThemeClass: Record<string, string> = {
  SBBS: 'theme-sbbs',
  SBCW: 'theme-sbcw',
  SBRE: 'theme-sbre',
  SBAZ: 'theme-sbaz',
};

const LockIcon: React.FC = () => (
  <svg
    width="15"
    height="15"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth="2.2"
    strokeLinecap="round"
    strokeLinejoin="round"
    aria-hidden="true"
  >
    <rect x="3" y="11" width="18" height="11" rx="2" ry="2" />
    <path d="M7 11V7a5 5 0 0 1 10 0v4" />
  </svg>
);

export const RulesPage: React.FC<RulesPageProps> = ({
  fir,
  activeJobId,
  activeRplName,
  onBackToTreatment,
  onNavigateHome,
  onOpenWiki,
  onOpenNotice,
}) => {
  const [data, setData] = useState<RulesListResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [search, setSearch] = useState('');
  const [kindFilter, setKindFilter] = useState<KindFilter>('all');
  const [onlyImpacted, setOnlyImpacted] = useState(false);

  const [showManageModal, setShowManageModal] = useState(false);
  const [callsignsRule, setCallsignsRule] = useState<RuleItemView | null>(null);
  const [callsignQuery, setCallsignQuery] = useState('');

  const firUpper = fir.toUpperCase();
  const themeClass = firThemeClass[firUpper] || 'theme-sbbs';

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);
    setSearch('');
    setKindFilter('all');
    setOnlyImpacted(false);
    setCallsignsRule(null);

    fetchCindactaRules(firUpper, activeJobId)
      .then((res) => {
        if (!cancelled) {
          setData(res);
          setLoading(false);
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : 'Erro ao carregar regras da FIR.');
          setLoading(false);
        }
      });

    return () => {
      cancelled = true;
    };
  }, [firUpper, activeJobId]);

  const enrichedRules = useMemo(() => {
    if (!data) return [];
    const combined = [...data.exclusions, ...data.modifications];
    return combined.map((rule) => ({
      rule,
      translated: translateRule(rule, data.aerodromes),
    }));
  }, [data]);

  const filteredRules = useMemo(() => {
    const q = search.trim().toLowerCase();
    return enrichedRules.filter(({ rule, translated }) => {
      if (kindFilter !== 'all' && rule.kind !== kindFilter) return false;
      if (onlyImpacted && data?.jobMatched && (rule.impact?.count ?? 0) === 0) return false;
      if (!q) return true;
      return translated.searchIndex.includes(q);
    });
  }, [enrichedRules, kindFilter, onlyImpacted, search, data?.jobMatched]);

  const totalExclusions = data?.exclusions.length ?? 0;
  const totalModifications = data?.modifications.length ?? 0;
  const totalAll = totalExclusions + totalModifications;

  const filteredCallsigns = useMemo(() => {
    if (!callsignsRule?.impact?.callsigns) return [];
    const q = callsignQuery.trim().toUpperCase();
    if (!q) return callsignsRule.impact.callsigns;
    return callsignsRule.impact.callsigns.filter((cs) => cs.toUpperCase().includes(q));
  }, [callsignsRule, callsignQuery]);

  const titleLabel = data ? `${data.cindacta} — ${data.fir}` : `FIR ${firUpper}`;
  const subtitleLabel = data ? `Consulta de Regras • ${data.region}` : 'Consulta de Regras Operacionais';

  return (
    <Layout
      title={titleLabel}
      subtitle={subtitleLabel}
      onNavigateHome={onNavigateHome}
      onOpenWiki={onOpenWiki}
      onOpenNotice={onOpenNotice}
      showBackHome
    >
      <div className={`rules-shell ${themeClass}`}>
        {/* Cabeçalho fixo / de destaque da tela isolada de Consulta de Regras */}
        <section className="card rules-header-card">
          <div className="rules-header-left">
            <img
              src={`/firs/${firUpper.toLowerCase()}.png?v=2`}
              alt={`Área da FIR ${firUpper}`}
              className="fir-mini-map"
            />
            <div>
              <div className="rules-header-tags">
                <span className="fir-tag">{firUpper}</span>
                {data?.aerodromes.configured ? (
                  <span className="rules-meta-pill pill-bds-on">
                    aerodromos.txt ativo ({data.aerodromes.count} localidades)
                  </span>
                ) : (
                  <span className="rules-meta-pill pill-bds-off">
                    Sem aerodromos.txt configurado
                  </span>
                )}
                {data?.jobMatched && (
                  <span className="rules-meta-pill pill-job-active">
                    Impacto ativo{activeRplName ? `: ${activeRplName}` : ' (RPL da sessão)'}
                  </span>
                )}
              </div>
              <h2>Consulta de Regras Operacionais</h2>
              <p className="muted small">
                Visualização didática das regras vigentes em ordem de execução —{' '}
                <strong>{totalExclusions}</strong> exclusões e <strong>{totalModifications}</strong>{' '}
                modificações ativas.
              </p>
            </div>
          </div>

          <div className="rules-header-actions">
            <button type="button" className="btn btn-primary" onClick={onBackToTreatment}>
              ← Voltar ao Tratamento
            </button>
            <button
              type="button"
              className="btn btn-manage-locked"
              onClick={() => setShowManageModal(true)}
            >
              <LockIcon />
              <span>Gerenciar Regras</span>
            </button>
          </div>
        </section>

        {/* Barra de busca e filtros rápidos */}
        <section className="card rules-toolbar-card">
          <div className="rules-search-wrap">
            <input
              type="text"
              className="rules-search-input"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Pesquisar por fixo, aerovia, ADEP, ADES, código ou descrição (ex: KALUK, SBGL, EET)..."
              aria-label="Pesquisar regras"
            />
            {search && (
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => setSearch('')}
              >
                Limpar
              </button>
            )}
          </div>

          <div className="rules-filter-group">
            <button
              type="button"
              className={`rules-filter-pill ${kindFilter === 'all' ? 'is-active' : ''}`}
              onClick={() => setKindFilter('all')}
            >
              Todas ({totalAll})
            </button>
            <button
              type="button"
              className={`rules-filter-pill pill-exc ${kindFilter === 'exclusion' ? 'is-active' : ''}`}
              onClick={() => setKindFilter('exclusion')}
            >
              Exclusão ({totalExclusions})
            </button>
            <button
              type="button"
              className={`rules-filter-pill pill-mod ${kindFilter === 'modification' ? 'is-active' : ''}`}
              onClick={() => setKindFilter('modification')}
            >
              Modificação ({totalModifications})
            </button>
            {data?.jobMatched && (
              <button
                type="button"
                className={`rules-filter-pill pill-impact-toggle ${onlyImpacted ? 'is-active' : ''}`}
                onClick={() => setOnlyImpacted((prev) => !prev)}
              >
                Com impacto no RPL
              </button>
            )}
          </div>
        </section>

        {/* Lista de Cards Didáticos */}
        {loading ? (
          <div className="card rules-empty-box">Carregando regras da FIR {firUpper}...</div>
        ) : error ? (
          <div className="alert alert-danger">{error}</div>
        ) : filteredRules.length === 0 ? (
          <div className="card rules-empty-box">
            <strong>Nenhuma regra encontrada com os filtros atuais.</strong>
            <span className="muted small">
              Tente limpar a busca ou selecionar "Todas" para visualizar o conjunto completo.
            </span>
          </div>
        ) : (
          <div className="rules-cards-list">
            {filteredRules.map(({ rule, translated }, idx) => {
              const isExclusion = rule.kind === 'exclusion';
              const impactCount = rule.impact?.count ?? 0;
              const orderDisplay = rule.automatic ? '1ª (BDS)' : `#${rule.order}`;

              return (
                <article
                  key={`${rule.id}-${idx}`}
                  className={`card rule-card ${isExclusion ? 'rule-card-exclusion' : 'rule-card-modification'}`}
                >
                  <div className="rule-card-header">
                    <div className="rule-card-title-block">
                      <div className="rule-badges-row">
                        <span
                          className={`rule-kind-badge ${
                            isExclusion ? 'badge-exclusion' : 'badge-modification'
                          }`}
                        >
                          {isExclusion ? 'Exclusão' : 'Modificação'}
                        </span>
                        <span className="rule-order-badge" title="Ordem de avaliação">
                          Ordem {orderDisplay}
                        </span>
                        <span className="rule-id-code">{rule.id}</span>
                        {rule.automatic && (
                          <span className="rule-auto-badge">Automática • BDS</span>
                        )}
                      </div>
                      <h3 className="rule-description">{rule.description}</h3>
                    </div>

                    {data?.jobMatched && rule.impact && (
                      <div className="rule-impact-area">
                        {impactCount > 0 ? (
                          <button
                            type="button"
                            className={`rule-impact-pill has-impact ${
                              isExclusion ? 'impact-exc' : 'impact-mod'
                            }`}
                            onClick={() => {
                              setCallsignQuery('');
                              setCallsignsRule(rule);
                            }}
                          >
                            <span>
                              Afeta <strong>{impactCount.toLocaleString('pt-BR')}</strong>{' '}
                              {impactCount === 1 ? 'plano' : 'planos'} neste arquivo
                            </span>
                            <span className="impact-cta">Ver callsigns →</span>
                          </button>
                        ) : (
                          <span className="rule-impact-pill no-impact">
                            0 planos afetados neste arquivo
                          </span>
                        )}
                      </div>
                    )}
                  </div>

                  {/* Bloco Didático SE (Condições) -> ENTÃO (Ações) */}
                  <div className="rule-logic-grid">
                    <div className="rule-logic-box logic-if">
                      <span className="logic-kicker kicker-if">SE (Condições)</span>
                      <div className="logic-chips">
                        {translated.conditions.map((cond, cIdx) => (
                          <React.Fragment key={cIdx}>
                            {cond.connectorBefore && (
                              <span className="logic-connector">{cond.connectorBefore}</span>
                            )}
                            <span className="logic-chip chip-if">{cond.text}</span>
                          </React.Fragment>
                        ))}
                      </div>
                    </div>

                    <div className="rule-logic-arrow" aria-hidden="true">
                      →
                    </div>

                    <div className="rule-logic-box logic-then">
                      <span
                        className={`logic-kicker ${
                          isExclusion ? 'kicker-then-exc' : 'kicker-then-mod'
                        }`}
                      >
                        ENTÃO (Ação)
                      </span>
                      <div className="logic-chips">
                        {translated.actions.map((act, aIdx) => (
                          <React.Fragment key={aIdx}>
                            {act.connectorBefore && (
                              <span className="logic-connector">{act.connectorBefore}</span>
                            )}
                            <span
                              className={`logic-chip ${
                                isExclusion ? 'chip-then-exc' : 'chip-then-mod'
                              }`}
                            >
                              {act.text}
                            </span>
                          </React.Fragment>
                        ))}
                      </div>
                    </div>
                  </div>
                </article>
              );
            })}
          </div>
        )}
      </div>

      {/* Modal de CALLSIGNs afetados por uma regra */}
      {callsignsRule && callsignsRule.impact && (
        <div
          className="modal-backdrop"
          role="dialog"
          aria-modal="true"
          aria-labelledby="callsigns-modal-title"
          onClick={(e) => {
            if (e.target === e.currentTarget) setCallsignsRule(null);
          }}
        >
          <div className="modal-card modal-card-wide">
            <div className="modal-header">
              <div>
                <div className="rule-badges-row" style={{ marginBottom: 6 }}>
                  <span
                    className={`rule-kind-badge ${
                      callsignsRule.kind === 'exclusion' ? 'badge-exclusion' : 'badge-modification'
                    }`}
                  >
                    {callsignsRule.kind === 'exclusion' ? 'Exclusão' : 'Modificação'}
                  </span>
                  <span className="rule-id-code">{callsignsRule.id}</span>
                </div>
                <h3 id="callsigns-modal-title">CALLSIGNs Afetados pela Regra</h3>
              </div>
              <button
                type="button"
                className="icon-close"
                onClick={() => setCallsignsRule(null)}
                aria-label="Fechar"
              >
                ×
              </button>
            </div>

            <div className="modal-body">
              <p className="muted small" style={{ marginTop: 0 }}>
                <strong>{callsignsRule.description}</strong>
              </p>
              <div className="callsigns-modal-bar">
                <span className="small">
                  Total: <strong>{callsignsRule.impact.count.toLocaleString('pt-BR')}</strong>{' '}
                  {callsignsRule.impact.count === 1 ? 'plano' : 'planos'} em{' '}
                  <strong>{callsignsRule.impact.callsigns.length.toLocaleString('pt-BR')}</strong>{' '}
                  {callsignsRule.impact.callsigns.length === 1 ? 'CALLSIGN distinto' : 'CALLSIGNs distintos'}
                </span>
                <input
                  type="text"
                  className="callsigns-filter-input"
                  value={callsignQuery}
                  onChange={(e) => setCallsignQuery(e.target.value)}
                  placeholder="Filtrar CALLSIGN..."
                  autoFocus
                />
              </div>

              <div className="callsigns-scroll-grid">
                {filteredCallsigns.length === 0 ? (
                  <p className="muted small">Nenhum CALLSIGN corresponde ao filtro.</p>
                ) : (
                  filteredCallsigns.map((cs) => {
                    const qty = callsignsRule.impact?.callsignCounts?.[cs] ?? 1;
                    return (
                      <div key={cs} className="callsign-chip-item">
                        <span className="callsign-code">{cs}</span>
                        {qty > 1 && <span className="callsign-qty">{qty}x</span>}
                      </div>
                    );
                  })
                )}
              </div>
            </div>

            <div className="modal-footer">
              <button
                type="button"
                className="btn btn-primary"
                onClick={() => setCallsignsRule(null)}
              >
                Fechar
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Modal de Aviso "Gerenciar Regras" (Em implementação) */}
      {showManageModal && (
        <div
          className="modal-backdrop"
          role="dialog"
          aria-modal="true"
          aria-labelledby="manage-rules-title"
          onClick={(e) => {
            if (e.target === e.currentTarget) setShowManageModal(false);
          }}
        >
          <div className="modal-card">
            <div className="modal-header">
              <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                <span className="manage-lock-badge">
                  <LockIcon />
                </span>
                <h3 id="manage-rules-title">Gerenciar Regras — Em Implementação</h3>
              </div>
              <button
                type="button"
                className="icon-close"
                onClick={() => setShowManageModal(false)}
                aria-label="Fechar"
              >
                ×
              </button>
            </div>
            <div className="modal-body">
              <p style={{ marginTop: 0 }}>
                A funcionalidade de <strong>criação, edição e exclusão de regras</strong> diretamente
                pela interface gráfica ainda está <strong>em implementação</strong>.
              </p>
              <p className="muted small" style={{ marginBottom: 0 }}>
                Por segurança operacional, quando disponibilizada, a área de gerenciamento exigirá{' '}
                <strong>autenticação</strong> e exibirá uma simulação prévia de impacto antes da
                publicação de qualquer regra para a FIR {firUpper}.
              </p>
            </div>
            <div className="modal-footer">
              <button
                type="button"
                className="btn btn-primary"
                onClick={() => setShowManageModal(false)}
              >
                Entendi
              </button>
            </div>
          </div>
        </div>
      )}
    </Layout>
  );
};
