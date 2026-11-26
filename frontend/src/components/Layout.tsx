import React from 'react';

interface LayoutProps {
  title?: string;
  subtitle?: string;
  onNavigateHome?: () => void;
  onOpenWiki?: () => void;
  onOpenRules?: () => void;
  showBackHome?: boolean;
  children: React.ReactNode;
}

export const Layout: React.FC<LayoutProps> = ({
  title = 'Tratamento Automatizado de RPL',
  subtitle = 'Sistema Unificado de Tratamento de Planos de Voo Repetitivos — DECEA',
  onNavigateHome,
  onOpenWiki,
  onOpenRules,
  showBackHome = false,
  children,
}) => {
  return (
    <div className="app-shell">
      <header className="topbar">
        <div className="topbar-inner">
          <div className="brand" onClick={onNavigateHome} role="button" tabIndex={0}>
            <img src="/DECEA.png" alt="Logo DECEA" className="decea-logo" />
            <div className="brand-badge">RPL</div>
            <div className="brand-text">
              <div className="brand-title">{title}</div>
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
          <span>Ferramenta Única de Tratamento RPL • v2</span>
        </div>
      </footer>
    </div>
  );
};
