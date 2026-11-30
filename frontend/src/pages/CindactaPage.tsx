import React, { useEffect, useState } from 'react';
import {
  AerodromeFileInfo,
  CindactaSummary,
  ProcessResponse,
  ValidateResponse,
  ValidationApiError,
  fetchAerodromesInfo,
  fetchCindactas,
  processRPLFile,
  replaceAerodromesFile,
  validateRPLFile,
} from '../api/client';
import { Layout } from '../components/Layout';
import { ResultPanel } from '../components/ResultPanel';

interface CindactaPageProps {
  fir: string;
  result: ProcessResponse | null;
  onResultChange: (res: ProcessResponse | null) => void;
  onOpenDashboard: (fir: string) => void;
  onOpenRules: (fir: string) => void;
  onNavigateHome: () => void;
  onOpenWiki: () => void;
  onOpenNotice: () => void;
}

const firThemeClass: Record<string, string> = {
  SBBS: 'theme-sbbs',
  SBCW: 'theme-sbcw',
  SBRE: 'theme-sbre',
  SBAZ: 'theme-sbaz',
};

const rplNamePattern = /^[A-Za-z0-9]{1,8}$/;

export const CindactaPage: React.FC<CindactaPageProps> = ({
  fir,
  result,
  onResultChange,
  onOpenDashboard,
  onOpenRules,
  onNavigateHome,
  onOpenWiki,
  onOpenNotice,
}) => {
  const [info, setInfo] = useState<CindactaSummary | null>(null);
  const [aeroInfo, setAeroInfo] = useState<AerodromeFileInfo | null>(null);

  const [rplFile, setRplFile] = useState<File | null>(null);
  const [validating, setValidating] = useState(false);
  const [validatedInfo, setValidatedInfo] = useState<ValidateResponse | null>(null);
  const [validationErrors, setValidationErrors] = useState<string[] | null>(null);

  const [showNameModal, setShowNameModal] = useState(false);
  const [rplName, setRplName] = useState('');
  const [rplNameError, setRplNameError] = useState<string | null>(null);
  const [processing, setProcessing] = useState(false);

  const [aeroFile, setAeroFile] = useState<File | null>(null);
  const [uploadingAero, setUploadingAero] = useState(false);
  const [aeroFeedback, setAeroFeedback] = useState<{ type: 'success' | 'error'; text: string } | null>(
    null
  );

  const loadMeta = () => {
    fetchCindactas()
      .then((list) => {
        const found = list.find((item) => item.fir === fir.toUpperCase());
        setInfo(found || null);
        if (found) setAeroInfo(found.aerodromes);
      })
      .catch(() => {});

    fetchAerodromesInfo(fir)
      .then(setAeroInfo)
      .catch(() => {});
  };

  useEffect(() => {
    setRplFile(null);
    setValidatedInfo(null);
    setValidationErrors(null);
    setShowNameModal(false);
    setRplName('');
    setRplNameError(null);
    setAeroFile(null);
    setAeroFeedback(null);
    loadMeta();
  }, [fir]);

  const handleFileSelected = (selected: File | null) => {
    setRplFile(selected);
    setValidatedInfo(null);
    setValidationErrors(null);
  };

  const handleValidateSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setValidationErrors(null);
    setValidatedInfo(null);

    if (!rplFile) {
      setValidationErrors(['Nenhum arquivo RPL foi selecionado.']);
      return;
    }
    if (!rplFile.name.toLowerCase().endsWith('.txt')) {
      setValidationErrors(['O arquivo deverá ser no formato .txt.']);
      return;
    }

    setValidating(true);
    try {
      const res = await validateRPLFile(fir, rplFile);
      setValidatedInfo(res);
    } catch (err) {
      if (err instanceof ValidationApiError) {
        setValidationErrors(err.errors);
      } else {
        setValidationErrors([
          err instanceof Error ? err.message : 'Erro ao validar o arquivo RPL.',
        ]);
      }
    } finally {
      setValidating(false);
    }
  };

  const handleOpenNameModal = () => {
    if (!rplFile || !validatedInfo?.valid) return;
    setRplName('');
    setRplNameError(null);
    setShowNameModal(true);
  };

  const handleRPLNameInput = (raw: string) => {
    // Bloqueia caracteres especiais e espaços, mantendo apenas A-Z, a-z e 0-9 (máx. 8 chars).
    const sanitized = raw.replace(/[^A-Za-z0-9]/g, '').slice(0, 8);
    setRplName(sanitized);
    if (rplNameError) setRplNameError(null);
  };

  const handleConfirmProcess = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!rplFile || !validatedInfo?.valid) return;

    const cleanName = rplName.trim();
    if (!rplNamePattern.test(cleanName)) {
      setRplNameError(
        'O Nome do RPL é obrigatório, deve conter apenas letras e números (sem espaços ou caracteres especiais) e ter no máximo 8 caracteres.'
      );
      return;
    }

    setProcessing(true);
    setRplNameError(null);
    try {
      const res = await processRPLFile(fir, rplFile, cleanName);
      setShowNameModal(false);
      setRplName('');
      onResultChange(res);
    } catch (err) {
      setRplNameError(err instanceof Error ? err.message : 'Erro ao processar arquivo RPL.');
    } finally {
      setProcessing(false);
    }
  };

  const handleAeroSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setAeroFeedback(null);
    if (!aeroFile) {
      setAeroFeedback({ type: 'error', text: 'Selecione um arquivo aerodromos.txt primeiro.' });
      return;
    }
    if (!aeroFile.name.toLowerCase().endsWith('.txt')) {
      setAeroFeedback({ type: 'error', text: 'O arquivo de aeródromos deve ter extensão .txt.' });
      return;
    }

    setUploadingAero(true);
    try {
      const res = await replaceAerodromesFile(fir, aeroFile);
      setAeroInfo(res.aerodromes);
      setAeroFile(null);
      setAeroFeedback({ type: 'success', text: res.message });
      loadMeta();
    } catch (err) {
      setAeroFeedback({
        type: 'error',
        text: err instanceof Error ? err.message : 'Erro ao atualizar aerodromos.txt.',
      });
    } finally {
      setUploadingAero(false);
    }
  };

  const firUpper = fir.toUpperCase();
  const themeClass = firThemeClass[firUpper] || 'theme-sbbs';
  const titleLabel = info ? `${info.cindacta} — ${info.fir}` : `FIR ${firUpper}`;
  const subtitleLabel = info ? info.region : 'RPL Unificado para Modernização Operacional';
  const isValidated = Boolean(validatedInfo?.valid && rplFile);

  return (
    <Layout
      title={titleLabel}
      subtitle={subtitleLabel}
      onNavigateHome={onNavigateHome}
      onOpenRules={() => onOpenRules(firUpper)}
      onOpenWiki={onOpenWiki}
      onOpenNotice={onOpenNotice}
      showBackHome
    >
      {result ? (
        <ResultPanel
          result={result}
          onReset={() => {
            onResultChange(null);
            setRplFile(null);
            setValidatedInfo(null);
            setValidationErrors(null);
          }}
          onOpenDashboard={() => onOpenDashboard(firUpper)}
        />
      ) : (
        <div className={`two-col-grid ${themeClass}`}>
          <section className="card cindacta-main-card">
            <div className="card-header-row">
              <div className="cindacta-title-with-map">
                <img
                  src={`/firs/${firUpper.toLowerCase()}.png?v=2`}
                  alt={`Área da FIR ${firUpper}`}
                  className="fir-mini-map"
                />
                <div>
                  <span className="fir-tag">{firUpper}</span>
                  <h2>Carregamento e Validação de Arquivo RPL-RVSM</h2>
                  <p className="muted small">
                    {info
                      ? `${info.exclusionRuleCount} regras de exclusão e ${info.modificationRuleCount} regras de modificação ativas`
                      : 'Ferramenta única de tratamento'}
                  </p>
                </div>
              </div>
            </div>

            <form onSubmit={handleValidateSubmit} className="upload-form">
              <label className="file-dropzone">
                <input
                  type="file"
                  accept=".txt"
                  onChange={(e) => handleFileSelected(e.target.files?.[0] || null)}
                />
                <span className="dropzone-title">
                  {rplFile ? rplFile.name : 'Clique para selecionar o arquivo RPL (.txt)'}
                </span>
                <span className="dropzone-sub">
                  Formato esperado: arquivo .txt extraído do Portal CGNA para a FIR {firUpper}
                </span>
              </label>

              <button
                type="submit"
                className="btn btn-primary btn-full"
                disabled={validating || !rplFile}
              >
                {validating ? 'Validando arquivo...' : 'Fazer Upload'}
              </button>
            </form>

            {isValidated && validatedInfo && (
              <div className="alert alert-success validation-ok-box">
                <strong>Arquivo validado com sucesso!</strong>
                <div className="validation-ok-meta">
                  <span>
                    Arquivo: <strong>{validatedInfo.filename}</strong>
                  </span>
                  <span>
                    FIR: <strong>{validatedInfo.fir}</strong>
                  </span>
                  <span>
                    Data: <strong>{validatedInfo.date}</strong>
                  </span>
                  <span>
                    Planos identificados:{' '}
                    <strong>{validatedInfo.totalPlans?.toLocaleString('pt-BR')}</strong>
                  </span>
                </div>
              </div>
            )}

            <div className={`treat-action-panel ${isValidated ? 'is-ready' : 'is-locked'}`}>
              <div className="treat-action-copy">
                <strong>Iniciar Tratamento do RPL</strong>
                <span className="muted small">
                  {isValidated
                    ? 'Arquivo pronto! Clique no botão verde ao lado para informar o Nome do RPL e processar.'
                    : 'Faça o upload e aguarde a validação bem-sucedida do arquivo acima para liberar o tratamento.'}
                </span>
              </div>
              <button
                type="button"
                className="btn btn-treat-green"
                disabled={!isValidated}
                onClick={handleOpenNameModal}
              >
                Tratar RPL
              </button>
            </div>

            <div className="instructions-box">
              <h4>Passo a passo</h4>
              <ol>
                <li>
                  Faça o download do arquivo RPL referente à sua FIR no{' '}
                  <a href="https://portal.cgna.intraer/sistemas/rpl" target="_blank" rel="noreferrer">
                    Portal do CGNA
                  </a>
                </li>
                <li>
                  Extraia o arquivo compactado <code>.txt</code>
                </li>
                <li>
                  Selecione o arquivo acima e clique em <strong>Fazer Upload</strong> para validar
                </li>
                <li>
                  Com o arquivo validado, clique no botão verde <strong>Tratar RPL</strong> e
                  informe o Nome do RPL
                </li>
              </ol>
            </div>
          </section>

          <aside className="card aero-vertical-card">
            <div className="aero-vertical-top">
              <span className="aero-kicker">Base de Dados (BDS)</span>
              <h3>
                Arquivo de Aeródromos (<code>aerodromos.txt</code>)
              </h3>
              <p className="muted small">
                Este arquivo deve refletir a <strong>lista de aeródromos atualizados da BDS</strong>{' '}
                sob jurisdição da FIR {firUpper}. Quando configurado, planos cujo ADEP não conste na
                lista são excluídos primeiro, mantendo todas as demais regras da FIR ativas.
              </p>

              <div className="aero-status-vertical">
                <div>
                  <span className="metric-label">Status atual</span>
                  <strong>
                    {aeroInfo?.configured
                      ? `Configurado (${aeroInfo.count} aeródromos)`
                      : 'Não configurado'}
                  </strong>
                </div>
                <div>
                  <span className="metric-label">Última atualização</span>
                  <span className="small">
                    {aeroInfo?.updatedAt
                      ? new Date(aeroInfo.updatedAt).toLocaleString('pt-BR')
                      : 'Nenhum arquivo carregado'}
                  </span>
                </div>
                {aeroInfo?.configured && (
                  <a
                    href={`/api/v1/cindactas/${encodeURIComponent(firUpper)}/aerodromes/download`}
                    className="btn btn-outline btn-sm btn-full"
                  >
                    ⬇ Baixar arquivo atual
                  </a>
                )}
              </div>
            </div>

            <form onSubmit={handleAeroSubmit} className="upload-form aero-vertical-form">
              <label className="file-dropzone file-dropzone-compact">
                <input
                  type="file"
                  accept=".txt"
                  onChange={(e) => {
                    setAeroFeedback(null);
                    setAeroFile(e.target.files?.[0] || null);
                  }}
                />
                <span className="dropzone-title">
                  {aeroFile ? aeroFile.name : 'Selecionar novo aerodromos.txt'}
                </span>
                <span className="dropzone-sub">Um código ICAO (4 letras) por linha</span>
              </label>

              {aeroFeedback && (
                <div
                  className={`alert ${
                    aeroFeedback.type === 'success' ? 'alert-success' : 'alert-danger'
                  }`}
                >
                  {aeroFeedback.text}
                </div>
              )}

              <button
                type="submit"
                className="btn btn-secondary btn-full"
                disabled={uploadingAero || !aeroFile}
              >
                {uploadingAero ? 'Substituindo...' : 'Substituir aerodromos.txt'}
              </button>
            </form>
          </aside>
        </div>
      )}

      {/* Popup / Modal de Erros de Validação */}
      {validationErrors && validationErrors.length > 0 && (
        <div
          className="modal-backdrop"
          role="dialog"
          aria-modal="true"
          aria-labelledby="validation-error-title"
        >
          <div className="modal-card">
            <div className="modal-header">
              <h3 id="validation-error-title" className="text-danger">
                Falha na Validação do Arquivo RPL
              </h3>
              <button
                type="button"
                className="icon-close"
                onClick={() => setValidationErrors(null)}
                aria-label="Fechar"
              >
                ×
              </button>
            </div>
            <div className="modal-body">
              <p className="muted small">
                O arquivo não pôde ser validado. Corrija os pontos abaixo e realize o upload
                novamente para habilitar o tratamento:
              </p>
              <ul className="validation-error-list">
                {validationErrors.map((msg, idx) => (
                  <li key={idx}>{msg}</li>
                ))}
              </ul>
            </div>
            <div className="modal-footer">
              <button
                type="button"
                className="btn btn-danger"
                onClick={() => setValidationErrors(null)}
              >
                Entendi
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Modal de Nome do RPL antes de processar */}
      {showNameModal && (
        <div
          className="modal-backdrop"
          role="dialog"
          aria-modal="true"
          aria-labelledby="rpl-name-title"
        >
          <div className="modal-card">
            <div className="modal-header">
              <h3 id="rpl-name-title">Identificação do RPL</h3>
              <button
                type="button"
                className="icon-close"
                onClick={() => !processing && setShowNameModal(false)}
                aria-label="Fechar"
                disabled={processing}
              >
                ×
              </button>
            </div>
            <form onSubmit={handleConfirmProcess}>
              <div className="modal-body">
                <p className="muted small">
                  Informe o <strong>Nome do RPL</strong> para liberar o tratamento e a geração dos
                  arquivos de saída.
                </p>
                <div className="rpl-name-field">
                  <label htmlFor="rpl-name-input">Nome do RPL</label>
                  <input
                    id="rpl-name-input"
                    type="text"
                    value={rplName}
                    onChange={(e) => handleRPLNameInput(e.target.value)}
                    placeholder="Ex: RPL315"
                    maxLength={8}
                    autoFocus
                    required
                  />
                  <span className="muted small">
                    Apenas letras e números (A-Z, 0-9), sem espaços • Máximo de 8 caracteres (
                    {rplName.length}/8)
                  </span>
                </div>

                {rplNameError && <div className="alert alert-danger">{rplNameError}</div>}
              </div>
              <div className="modal-footer modal-footer-gap">
                <button
                  type="button"
                  className="btn btn-secondary"
                  disabled={processing}
                  onClick={() => setShowNameModal(false)}
                >
                  Cancelar
                </button>
                <button
                  type="submit"
                  className="btn btn-treat-green"
                  disabled={processing || !rplNamePattern.test(rplName.trim())}
                >
                  {processing ? 'Tratando RPL...' : 'Confirmar e Tratar RPL'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </Layout>
  );
};
