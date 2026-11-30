import React, { useEffect, useState } from 'react';
import { RumoWordmark } from './RumoBrand';

export const RUMO_NOTICE_STORAGE_KEY = 'rumo_rebrand_notice_dismissed_v1';

interface WelcomeNoticeModalProps {
  isOpen: boolean;
  onClose: (dontShowAgain: boolean) => void;
}

export const WelcomeNoticeModal: React.FC<WelcomeNoticeModalProps> = ({ isOpen, onClose }) => {
  const [dontShowAgain, setDontShowAgain] = useState(false);

  useEffect(() => {
    if (!isOpen) return;
    try {
      setDontShowAgain(window.localStorage.getItem(RUMO_NOTICE_STORAGE_KEY) === '1');
    } catch {
      setDontShowAgain(false);
    }
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen) return;
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        onClose(dontShowAgain);
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isOpen, dontShowAgain, onClose]);

  if (!isOpen) return null;

  return (
    <div
      className="modal-backdrop rumo-notice-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="rumo-notice-title"
      onClick={(e) => {
        if (e.target === e.currentTarget) {
          onClose(dontShowAgain);
        }
      }}
    >
      <div className="modal-card rumo-notice-card">
        <div className="rumo-notice-topbar">
          <div className="rumo-notice-eyebrow">
            <span className="rumo-notice-dot" aria-hidden="true" />
            <span>Comunicado de Identidade Visual</span>
          </div>
          <button
            type="button"
            className="icon-close"
            onClick={() => onClose(dontShowAgain)}
            aria-label="Fechar aviso"
          >
            ×
          </button>
        </div>

        <div className="rumo-notice-banner-wrap">
          <img
            src="/aviso.png"
            alt="O Tratador de RPL agora é RUMO — RPL Unificado para Modernização Operacional, um produto do ecossistema AXIS."
            className="rumo-notice-banner"
          />
        </div>

        <div className="rumo-notice-body">
          <h3 id="rumo-notice-title" className="rumo-notice-heading">
            Bem-vindo ao <RumoWordmark className="rumo-wordmark-inline" />
          </h3>
          <p className="rumo-notice-text">
            O antigo <strong>Tratador de RPL</strong> passou a se chamar{' '}
            <strong>RUMO — RPL Unificado para Modernização Operacional</strong>, adotando a
            identidade visual do ecossistema <strong>AXIS</strong>.
          </p>
          <p className="rumo-notice-text rumo-notice-reassurance">
            Todas as funcionalidades, regras de exclusão e modificação por CINDACTA, validação da
            FIR e os 4 arquivos de saída para importação no SAGITARIO permanecem{' '}
            <strong>exatamente iguais</strong>.
          </p>
        </div>

        <div className="rumo-notice-footer">
          <label className="rumo-notice-checkbox">
            <input
              type="checkbox"
              checked={dontShowAgain}
              onChange={(e) => setDontShowAgain(e.target.checked)}
            />
            <span>Não exibir novamente neste navegador</span>
          </label>

          <button
            type="button"
            className="btn btn-primary rumo-notice-cta"
            onClick={() => onClose(dontShowAgain)}
          >
            Continuar para o RUMO
          </button>
        </div>
      </div>
    </div>
  );
};
