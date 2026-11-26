import React, { useEffect, useMemo, useState } from 'react';
import { PlanView, PlanViewStatus } from '../api/client';

interface PlansListPanelProps {
  plans: PlanView[];
  jobId: string;
}

const statusMeta: Record<PlanViewStatus, { label: string; dotClass: string; badgeClass: string }> = {
  unchanged: {
    label: 'Sem alterações',
    dotClass: 'status-dot-unchanged',
    badgeClass: 'plan-badge-unchanged',
  },
  modified: {
    label: 'Modificado',
    dotClass: 'status-dot-modified',
    badgeClass: 'plan-badge-modified',
  },
  removed: {
    label: 'Excluído',
    dotClass: 'status-dot-removed',
    badgeClass: 'plan-badge-removed',
  },
};

export const PlansListPanel: React.FC<PlansListPanelProps> = ({ plans, jobId }) => {
  const [callsignQuery, setCallsignQuery] = useState('');
  const [adepQuery, setAdepQuery] = useState('');
  const [adesQuery, setAdesQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<'all' | PlanViewStatus>('all');
  const [expandedIndex, setExpandedIndex] = useState<number | null>(null);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(50);

  // Reinicia filtros, página e item expandido sempre que um novo arquivo for tratado.
  useEffect(() => {
    setCallsignQuery('');
    setAdepQuery('');
    setAdesQuery('');
    setStatusFilter('all');
    setExpandedIndex(null);
    setPage(1);
  }, [jobId]);

  const countsByStatus = useMemo(() => {
    let unchanged = 0;
    let modified = 0;
    let removed = 0;
    for (const p of plans) {
      if (p.status === 'unchanged') unchanged++;
      else if (p.status === 'modified') modified++;
      else removed++;
    }
    return { unchanged, modified, removed };
  }, [plans]);

  const filteredPlans = useMemo(() => {
    const cs = callsignQuery.trim().toUpperCase();
    const dep = adepQuery.trim().toUpperCase();
    const des = adesQuery.trim().toUpperCase();

    return plans.filter((p) => {
      if (statusFilter !== 'all' && p.status !== statusFilter) return false;
      if (cs && !p.callsign.toUpperCase().includes(cs)) return false;
      if (dep && !p.adep.toUpperCase().includes(dep)) return false;
      if (des && !p.ades.toUpperCase().includes(des)) return false;
      return true;
    });
  }, [plans, callsignQuery, adepQuery, adesQuery, statusFilter]);

  const totalPages = Math.max(1, Math.ceil(filteredPlans.length / pageSize));
  const safePage = Math.min(page, totalPages);

  useEffect(() => {
    setPage(1);
    setExpandedIndex(null);
  }, [callsignQuery, adepQuery, adesQuery, statusFilter, pageSize]);

  const visiblePlans = useMemo(() => {
    const start = (safePage - 1) * pageSize;
    return filteredPlans.slice(start, start + pageSize);
  }, [filteredPlans, safePage, pageSize]);

  const hasFilters = Boolean(callsignQuery || adepQuery || adesQuery || statusFilter !== 'all');

  const clearFilters = () => {
    setCallsignQuery('');
    setAdepQuery('');
    setAdesQuery('');
    setStatusFilter('all');
  };

  return (
    <section className="card plans-card">
      <div className="plans-header">
        <div>
          <h3>Planos Lidos do Arquivo ({plans.length.toLocaleString('pt-BR')})</h3>
          <p className="muted small">
            Clique em qualquer plano para expandir as linhas originais e os detalhes das regras
            aplicadas.
          </p>
        </div>

        <div className="plans-legend">
          <button
            type="button"
            className={`legend-chip ${statusFilter === 'all' ? 'active' : ''}`}
            onClick={() => setStatusFilter('all')}
          >
            Todos ({plans.length})
          </button>
          <button
            type="button"
            className={`legend-chip ${statusFilter === 'unchanged' ? 'active' : ''}`}
            onClick={() => setStatusFilter('unchanged')}
          >
            <span className="status-dot status-dot-unchanged" />
            Sem alterações ({countsByStatus.unchanged})
          </button>
          <button
            type="button"
            className={`legend-chip ${statusFilter === 'modified' ? 'active' : ''}`}
            onClick={() => setStatusFilter('modified')}
          >
            <span className="status-dot status-dot-modified" />
            Modificados ({countsByStatus.modified})
          </button>
          <button
            type="button"
            className={`legend-chip ${statusFilter === 'removed' ? 'active' : ''}`}
            onClick={() => setStatusFilter('removed')}
          >
            <span className="status-dot status-dot-removed" />
            Excluídos ({countsByStatus.removed})
          </button>
        </div>
      </div>

      <div className="plans-filters">
        <div className="filter-field">
          <label htmlFor="filter-callsign">CALLSIGN</label>
          <input
            id="filter-callsign"
            type="text"
            placeholder="Ex.: TAM4789, AZU..."
            value={callsignQuery}
            onChange={(e) => setCallsignQuery(e.target.value)}
          />
        </div>
        <div className="filter-field">
          <label htmlFor="filter-adep">ADEP</label>
          <input
            id="filter-adep"
            type="text"
            placeholder="Ex.: SBGR, SBRF..."
            value={adepQuery}
            onChange={(e) => setAdepQuery(e.target.value)}
          />
        </div>
        <div className="filter-field">
          <label htmlFor="filter-ades">ADES</label>
          <input
            id="filter-ades"
            type="text"
            placeholder="Ex.: SBSP, SBSV..."
            value={adesQuery}
            onChange={(e) => setAdesQuery(e.target.value)}
          />
        </div>
        <div className="filter-actions">
          {hasFilters && (
            <button type="button" className="btn btn-secondary btn-sm" onClick={clearFilters}>
              Limpar filtros
            </button>
          )}
        </div>
      </div>

      <div className="plans-toolbar">
        <span className="muted small">
          Exibindo <strong>{visiblePlans.length}</strong> de{' '}
          <strong>{filteredPlans.length.toLocaleString('pt-BR')}</strong> planos filtrados
          {filteredPlans.length !== plans.length &&
            ` (total original: ${plans.length.toLocaleString('pt-BR')})`}
        </span>

        <div className="pagination-size">
          <label htmlFor="page-size-select" className="muted small">
            Por página:
          </label>
          <select
            id="page-size-select"
            value={pageSize}
            onChange={(e) => setPageSize(Number(e.target.value))}
          >
            <option value={50}>50</option>
            <option value={100}>100</option>
            <option value={200}>200</option>
          </select>
        </div>
      </div>

      {visiblePlans.length === 0 ? (
        <div className="empty-plans-box">
          Nenhum plano encontrado com os filtros informados.
        </div>
      ) : (
        <div className="plans-accordion">
          {visiblePlans.map((plan) => {
            const isOpen = expandedIndex === plan.index;
            const meta = statusMeta[plan.status];
            return (
              <div
                key={plan.index}
                className={`plan-row ${isOpen ? 'is-open' : ''} plan-row-${plan.status}`}
              >
                <button
                  type="button"
                  className="plan-summary-btn"
                  aria-expanded={isOpen}
                  onClick={() => setExpandedIndex(isOpen ? null : plan.index)}
                >
                  <span className="plan-summary-left">
                    <span
                      className={`status-dot ${meta.dotClass}`}
                      title={meta.label}
                      aria-label={meta.label}
                    />
                    <span className="plan-callsign">{plan.callsign}</span>
                    <span className="plan-route-pair">
                      <span>{plan.adep}</span>
                      <span className="plan-arrow">→</span>
                      <span>{plan.ades}</span>
                    </span>
                  </span>
                  <span className="plan-chevron">{isOpen ? '▲' : '▼'}</span>
                </button>

                {isOpen && (
                  <div className="plan-details">
                    <div className="plan-details-meta">
                      <span className={`plan-badge ${meta.badgeClass}`}>{meta.label}</span>
                      <span className="muted small">Plano #{plan.index} no arquivo original</span>
                    </div>

                    {plan.status === 'removed' && plan.excludedBy && (
                      <div className="plan-rule-callout callout-removed">
                        <strong>Regra de exclusão aplicada ({plan.excludedBy.id}):</strong>{' '}
                        {plan.excludedBy.description.replace(/[:\->\s]+$/, '')}
                      </div>
                    )}

                    {plan.status === 'modified' && plan.modifiedBy && plan.modifiedBy.length > 0 && (
                      <div className="plan-rule-callout callout-modified">
                        <strong>
                          {plan.modifiedBy.length === 1
                            ? 'Regra de modificação aplicada:'
                            : `Regras de modificação aplicadas (${plan.modifiedBy.length}):`}
                        </strong>
                        <ul>
                          {plan.modifiedBy.map((rule) => (
                            <li key={rule.id}>
                              <code>{rule.id}</code> —{' '}
                              {rule.description.replace(/[:\->\s]+$/, '')}
                            </li>
                          ))}
                        </ul>
                      </div>
                    )}

                    <div
                      className={`plan-lines-grid ${
                        plan.status === 'modified' ? 'plan-lines-compare' : ''
                      }`}
                    >
                      <div className="plan-code-box">
                        <h5>Plano Original</h5>
                        <pre>{plan.originalLines.join('\n')}</pre>
                      </div>

                      {plan.status === 'modified' && plan.correctedLines && (
                        <div className="plan-code-box plan-code-box-corrected">
                          <h5>Plano Final (_CORRIGIDO.txt)</h5>
                          <pre>{plan.correctedLines.join('\n')}</pre>
                        </div>
                      )}
                    </div>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}

      {totalPages > 1 && (
        <div className="pagination-bar">
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            disabled={safePage <= 1}
            onClick={() => {
              setPage(1);
              setExpandedIndex(null);
            }}
          >
            « Primeira
          </button>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            disabled={safePage <= 1}
            onClick={() => {
              setPage((p) => Math.max(1, p - 1));
              setExpandedIndex(null);
            }}
          >
            ‹ Anterior
          </button>
          <span className="pagination-info">
            Página <strong>{safePage}</strong> de <strong>{totalPages}</strong>
          </span>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            disabled={safePage >= totalPages}
            onClick={() => {
              setPage((p) => Math.min(totalPages, p + 1));
              setExpandedIndex(null);
            }}
          >
            Próxima ›
          </button>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            disabled={safePage >= totalPages}
            onClick={() => {
              setPage(totalPages);
              setExpandedIndex(null);
            }}
          >
            Última »
          </button>
        </div>
      )}
    </section>
  );
};
