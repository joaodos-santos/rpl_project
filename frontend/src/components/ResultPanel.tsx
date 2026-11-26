import React, { useState } from 'react';
import { ProcessResponse } from '../api/client';
import { PlansListPanel } from './PlansListPanel';

interface ResultPanelProps {
  result: ProcessResponse;
  onReset: () => void;
  onOpenDashboard: () => void;
}

const DownloadArrowIcon: React.FC = () => (
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 20 20"
    width="17"
    height="17"
    fill="none"
    stroke="currentColor"
    strokeWidth="2.2"
    strokeLinecap="round"
    strokeLinejoin="round"
    aria-hidden="true"
  >
    <path d="M10 3v10" />
    <path d="M6 9.5 10 13.5 14 9.5" />
    <path d="M4 16.5h12" />
  </svg>
);

export const ResultPanel: React.FC<ResultPanelProps> = ({
  result,
  onReset,
  onOpenDashboard,
}) => {
  const [showRulesBreakdown, setShowRulesBreakdown] = useState(false);

  const activeExclusions = result.exclusionStats.filter((s) => s.count > 0);
  const activeModifications = result.modificationStats.filter((s) => s.count > 0);

  const outputFiles = [
    {
      key: 'corrigido',
      title: 'RPLs Corrigidos',
      subtitle: 'Arquivo principal para importação no SAGITARIO',
      filename: result.filenames.corrigido,
      href: result.files.corrigido,
      primary: true,
    },
    {
      key: 'removidos',
      title: 'RPLs Removidos',
      subtitle: 'Planos excluídos por acordos operacionais',
      filename: result.filenames.removidos,
      href: result.files.removidos,
      primary: false,
    },
    {
      key: 'estatistica',
      title: 'Estatísticas',
      subtitle: 'Resumo quantitativo por regra aplicada',
      filename: result.filenames.estatistica,
      href: result.files.estatistica,
      primary: false,
    },
    {
      key: 'detalhado',
      title: 'Relatório Detalhado',
      subtitle: 'Indicativos e quantidades por regra',
      filename: result.filenames.detalhado,
      href: result.files.detalhado,
      primary: false,
    },
  ];

  return (
    <div className="result-stack">
      <section className="card result-card">
        <div className="result-header">
          <div>
            <span className="badge badge-success">Tratamento concluído</span>
            <h2>
              {result.rplName ? `${result.rplName} • ` : ''}RPL {result.info.fir} —{' '}
              {result.info.date}
            </h2>
          </div>
          <div className="result-header-actions">
            <button type="button" className="btn btn-dashboard" onClick={onOpenDashboard}>
              Dashboard Analítico
            </button>
            <button type="button" className="btn btn-secondary" onClick={onReset}>
              Processar outro arquivo
            </button>
          </div>
        </div>

        {result.info.reprocessedWarning && (
          <div className="alert alert-warning">
            <strong>Atenção:</strong> {result.info.reprocessedWarning}
          </div>
        )}

        <div className="metrics-grid">
          <div className="metric-box">
            <span className="metric-label">Planos Lidos</span>
            <strong className="metric-value">{result.info.totalRead}</strong>
          </div>
          <div className="metric-box">
            <span className="metric-label">Removidos</span>
            <strong className="metric-value text-danger">{result.info.totalRemoved}</strong>
          </div>
          <div className="metric-box">
            <span className="metric-label">Planos Modificados</span>
            <strong className="metric-value text-warning">{result.info.totalModifiedPlans}</strong>
          </div>
          <div className="metric-box">
            <span className="metric-label">Modificações Aplicadas</span>
            <strong className="metric-value text-info">{result.info.totalModifications}</strong>
          </div>
          <div className="metric-box">
            <span className="metric-label">Planos Resultantes</span>
            <strong className="metric-value text-success">{result.info.totalResulting}</strong>
          </div>
        </div>

        <div className="downloads-section">
          <h3>Arquivos gerados (4 saídas)</h3>
          <p className="muted">
            Realize o download do arquivo <strong>RPLs Corrigidos</strong> e importe-o no SAGITARIO
            para liberação do RPL.
          </p>

          <div className="download-cards-grid">
            {outputFiles.map((file) => (
              <div
                key={file.key}
                className={`download-file-card ${file.primary ? 'download-file-card-primary' : ''}`}
              >
                <div className="download-file-meta">
                  <div className="download-file-title">{file.title}</div>
                  <div className="download-file-sub">{file.subtitle}</div>
                  <div className="download-file-name" title={file.filename}>
                    {file.filename}
                  </div>
                </div>
                <a
                  href={file.href}
                  download={file.filename}
                  className={`btn btn-full download-cta ${
                    file.primary ? 'btn-primary' : 'btn-download-secondary'
                  }`}
                >
                  <DownloadArrowIcon />
                  <span>Download</span>
                </a>
              </div>
            ))}
          </div>
        </div>

        <div className="breakdown-toggle">
          <button
            type="button"
            className="btn btn-link"
            onClick={() => setShowRulesBreakdown((prev) => !prev)}
          >
            {showRulesBreakdown ? 'Ocultar detalhamento por regra' : 'Ver prévia das regras aplicadas'}
          </button>
        </div>

        {showRulesBreakdown && (
          <div className="breakdown-grid">
            <div>
              <h4>Regras de Exclusão acionadas ({activeExclusions.length})</h4>
              {activeExclusions.length === 0 ? (
                <p className="muted">Nenhuma remoção aplicada.</p>
              ) : (
                <ul className="rule-list">
                  {activeExclusions.map((item) => (
                    <li key={item.rule.id}>
                      <span>{item.rule.description.replace(/[:\->\s]+$/, '')}</span>
                      <strong>{item.count}</strong>
                    </li>
                  ))}
                </ul>
              )}
            </div>
            <div>
              <h4>Regras de Modificação acionadas ({activeModifications.length})</h4>
              {activeModifications.length === 0 ? (
                <p className="muted">Nenhuma modificação aplicada.</p>
              ) : (
                <ul className="rule-list">
                  {activeModifications.map((item) => (
                    <li key={item.rule.id}>
                      <span>{item.rule.description.replace(/[:\->\s]+$/, '')}</span>
                      <strong>{item.count}</strong>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </div>
        )}
      </section>

      {result.plans && <PlansListPanel plans={result.plans} jobId={result.jobId} />}
    </div>
  );
};
