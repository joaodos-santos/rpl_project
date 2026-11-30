import React from 'react';
import { RumoWordmark } from './RumoBrand';

interface LayoutProps {
  title?: string;
  subtitle?: string;
  onNavigateHome?: () => void;
  onOpenWiki?: () => void;
  onOpenRules?: () => void;
  onOpenNotice?: () => void;
  showBackHome?: boolean;
  children: React.ReactNode;
}

export const Layout: React.FC<LayoutProps> = ({
  title,
  subtitle = 'RPL Unificado para Modernização Operacional',
  onNavigateHome,
  onOpenWiki,
  onOpenRules,
  onOpenNotice,
  showBackHome = false,
  children,
}) => {
  return (
    <div className="app-shell">
      <header className="topbar">
        <div className="topbar-inner">
          <div
            className="brand"
            onClick={onNavigateHome}
            onKeyDown={(e) => {
              if ((e.key === 'Enter' || e.key === ' ') && onNavigateHome) {
                e.preventDefault();
                onNavigateHome();
              }
            }}
            role="button"
            tabIndex={0}
          >
            <img src="/DECEA.png" alt="Logo DECEA" className="decea-logo" />
            <span className="brand-divider" aria-hidden="true" />
            <img src="/RUMO_logo.png" alt="Logo RUMO" className="rumo-topbar-logo" />
            <div className="brand-text">
              <div className="brand-title">
                <RumoWordmark className="rumo-wordmark-topbar" />
                {title && (
                  <>
                    <span className="brand-title-sep" aria-hidden="true">
                      •
                    </span>
                    <span className="brand-page-title">{title}</span>
                  </>
                )}
              </div>
              <div className="brand-subtitle">{subtitle}</div>
            </div>
          </div>

          <nav className="topbar-actions">
            {onOpenRules && (
              <button type="button" className="btn btn-topbar" onClick={onOpenRules}>
                Regras
              </button>
            )}
            {onOpenWiki && (
              <button type="button" className="btn btn-topbar" onClick={onOpenWiki}>
                Wiki Operacional
              </button>
            )}
            <a
              href="https://portal.cgna.intraer/sistemas/rpl"
              target="_blank"
              rel="noreferrer"
              className="btn btn-topbar"
            >
              Portal CGNA ↗
            </a>
            {showBackHome && onNavigateHome && (
              <button type="button" className="btn btn-topbar-primary" onClick={onNavigateHome}>
                ← Voltar ao Início
              </button>
            )}
          </nav>
        </div>
      </header>

      <main className="main-container">{children}</main>

      <footer className="footer">
        <div className="footer-inner">
          <span>TIOP — CINDACTA III • Contato: (81) 2129-8293 • dossantosjbssj@fab.mil.br</span>
          <span className="footer-axis-block">
            <span>
              <RumoWordmark className="rumo-wordmark-footer" /> — Um produto do ecossistema{' '}
              <strong className="axis-label">AXIS</strong>
            </span>
            {onOpenNotice && (
              <>
                <span className="footer-dot" aria-hidden="true">
                  •
                </span>
                <button
                  type="button"
                  className="footer-notice-trigger"
                  onClick={onOpenNotice}
                >
                  Sobre o RUMO
                </button>
              </>
            )}
          </span>
        </div>
      </footer>
    </div>
  );
};
