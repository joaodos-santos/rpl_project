import React, { useEffect, useState } from 'react';
import { WikiResponse, fetchWiki } from '../api/client';
import { Layout } from '../components/Layout';
import { WikiMarkdown } from '../utils/markdownRenderer';

interface WikiPageProps {
  onNavigateHome: () => void;
  onOpenNotice: () => void;
}

export const WikiPage: React.FC<WikiPageProps> = ({ onNavigateHome, onOpenNotice }) => {
  const [wiki, setWiki] = useState<WikiResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);

    fetchWiki()
      .then((res) => {
        if (!cancelled) {
          setWiki(res);
          setLoading(false);
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : 'Erro ao carregar o procedimento operacional.');
          setLoading(false);
        }
      });

    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <Layout
      title="Wiki Operacional"
      subtitle="Guia passo a passo para tratamento e liberação de RPL no SAGITARIO"
      onNavigateHome={onNavigateHome}
      onOpenNotice={onOpenNotice}
      showBackHome
    >
      <div className="wiki-page-wrap">
        {wiki?.updatedAt && (
          <div className="wiki-meta-bar">
            <span className="muted small">
              Documento operacional (<code>wiki.md</code>) • Última atualização:{' '}
              <strong>{new Date(wiki.updatedAt).toLocaleString('pt-BR')}</strong>
            </span>
          </div>
        )}

        {loading ? (
          <div className="card wiki-state-box">Carregando procedimento operacional...</div>
        ) : error ? (
          <div className="alert alert-danger">{error}</div>
        ) : wiki ? (
          <WikiMarkdown content={wiki.content} />
        ) : null}
      </div>
    </Layout>
  );
};
