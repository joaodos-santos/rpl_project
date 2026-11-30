import React, { useEffect, useState } from 'react';
import { CGNAStatus, CindactaSummary, fetchCGNAStatus, fetchCindactas } from '../api/client';
import { Layout } from '../components/Layout';
import { RumoWordmark } from '../components/RumoBrand';

interface HomePageProps {
  onSelectCindacta: (fir: string) => void;
  onOpenWiki: () => void;
  onOpenNotice: () => void;
}

type CGNAValidity = 'future' | 'current' | 'unavailable';

interface ParsedCGNAState {
  validity: CGNAValidity;
  badgeLabel: string;
}

function evaluateCGNAValidity(cgna: CGNAStatus | null): ParsedCGNAState {
  if (!cgna) {
    return {
      validity: 'unavailable',
      badgeLabel: 'CONSULTANDO',
    };
  }

  if (!cgna.available || !cgna.info) {
    return {
      validity: 'unavailable',
      badgeLabel: 'INDISPONÍVEL',
    };
  }

  const match = cgna.info.match(/(\d{2})\/(\d{2})\/(\d{2,4})/);
  if (!match) {
    return {
      validity: 'current',
      badgeLabel: 'ATUAL',
    };
  }

  const day = parseInt(match[1], 10);
  const month = parseInt(match[2], 10) - 1;
  let year = parseInt(match[3], 10);
  if (year < 100) {
    year += 2000;
  }

  const initialDateUTC = Date.UTC(year, month, day);
  const now = new Date();
  const todayUTC = Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate());

  if (initialDateUTC > todayUTC) {
    return {
      validity: 'future',
      badgeLabel: 'FUTURO',
    };
  }

  return {
    validity: 'current',
    badgeLabel: 'ATUAL',
  };
}

const firThemeMap: Record<string, { className: string; mapSrc: string; hq: string }> = {
  SBBS: { className: 'theme-sbbs', mapSrc: '/firs/sbbs.png?v=2', hq: 'Sede: Brasília - DF' },
  SBCW: { className: 'theme-sbcw', mapSrc: '/firs/sbcw.png?v=2', hq: 'Sede: Curitiba - PR' },
  SBRE: { className: 'theme-sbre', mapSrc: '/firs/sbre.png?v=2', hq: 'Sede: Recife - PE' },
  SBAZ: { className: 'theme-sbaz', mapSrc: '/firs/sbaz.png?v=2', hq: 'Sede: Manaus - AM' },
};

export const HomePage: React.FC<HomePageProps> = ({
  onSelectCindacta,
  onOpenWiki,
  onOpenNotice,
}) => {
  const [cindactas, setCindactas] = useState<CindactaSummary[]>([]);
  const [cgna, setCgna] = useState<CGNAStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    Promise.all([
      fetchCindactas(),
      fetchCGNAStatus().catch(() => ({
        available: false,
        info: 'Erro ao obter informação do Portal',
        portalUrl: 'https://portal.cgna.intraer/sistemas/rpl',
      })),
    ])
      .then(([list, cgnaStatus]) => {
        if (!active) return;
        setCindactas(list);
        setCgna(cgnaStatus);
      })
      .catch((err) => {
        if (!active) return;
        setError(err instanceof Error ? err.message : 'Erro ao conectar à API');
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, []);

  const cgnaState = evaluateCGNAValidity(cgna);

  return (
    <Layout onOpenWiki={onOpenWiki} onOpenNotice={onOpenNotice}>
      <section className="home-top-grid">
        <div className="card hero-card">
          <div className="hero-split">
            <div className="hero-copy">
              <span className="eyebrow">Ecossistema AXIS • DECEA</span>
              <h1>
                <RumoWordmark className="rumo-wordmark-hero" />
                <span className="hero-subtitle-line">
                  RPL Unificado para Modernização Operacional
                </span>
              </h1>
              <p className="muted">
                Ferramenta única para os 4 CINDACTAs com validação automática da FIR, múltiplas
                modificações por plano e geração padronizada dos 4 arquivos de saída para o
                SAGITARIO.
              </p>
            </div>
            <div className="hero-media" aria-hidden="true">
              <div className="hero-gif-frame">
                <img
                  src="/apresentacao.gif"
                  alt="Apresentação visual do RUMO"
                  className="hero-gif"
                />
              </div>
            </div>
          </div>
        </div>

        <div className={`card cgna-card cgna-${cgnaState.validity}`}>
          <div className="cgna-card-header">
            <span className="cgna-label">Portal do CGNA</span>
            <span className={`status-pill status-${cgnaState.validity}`}>
              {cgnaState.badgeLabel}
            </span>
          </div>
          <div className="cgna-value">
            {cgna ? cgna.info || 'Informação indisponível' : 'Consultando portal...'}
          </div>
          <a
            href={cgna?.portalUrl || 'https://portal.cgna.intraer/sistemas/rpl'}
            target="_blank"
            rel="noreferrer"
            className="btn btn-outline btn-sm cgna-link"
          >
            Acessar Portal CGNA ↗
          </a>
        </div>
      </section>

      {error && <div className="alert alert-danger">{error}</div>}

      {loading ? (
        <div className="card loading-box">Carregando centros regionais...</div>
      ) : (
        <section className="cindacta-grid">
          {cindactas.map((c) => {
            const theme = firThemeMap[c.fir] || {
              className: 'theme-sbbs',
              mapSrc: '/firs/sbbs.png?v=2',
              hq: '',
            };
            return (
              <article
                key={c.fir}
                className={`card cindacta-card ${theme.className}`}
                onClick={() => onSelectCindacta(c.fir)}
              >
                <div className="cindacta-card-top">
                  <span className="fir-tag">{c.fir}</span>
                  {c.aerodromes.configured ? (
                    <span className="pill">{c.aerodromes.count} aeródromos</span>
                  ) : (
                    <span className="pill pill-neutral">Sem aerodromos.txt</span>
                  )}
                </div>

                <div className="fir-map-frame">
                  <img
                    src={theme.mapSrc}
                    alt={`Área da FIR ${c.fir} — ${c.cindacta}`}
                    className="fir-map-img"
                  />
                </div>

                <div className="cindacta-card-body">
                  <h2>{c.cindacta}</h2>
                  <p className="cindacta-region">{c.region}</p>
                  <p className="cindacta-hq">{theme.hq}</p>

                  <div className="rule-counts">
                    <span>{c.exclusionRuleCount} regras de exclusão</span>
                    <span>•</span>
                    <span>{c.modificationRuleCount} regras de modificação</span>
                  </div>
                </div>

                <button
                  type="button"
                  className="btn btn-fir btn-full"
                  onClick={(e) => {
                    e.stopPropagation();
                    onSelectCindacta(c.fir);
                  }}
                >
                  Acessar {c.cindacta} →
                </button>
              </article>
            );
          })}
        </section>
      )}

      <section className="card bottom-strip">
        <div className="bottom-strip-content">
          <div>
            <strong>Precisa de apoio no procedimento operacional?</strong>
            <p className="muted small">
              Consulte o guia passo a passo de download no CGNA, tratamento do arquivo e importação
              na posição PLJ / GBDS do SAGITARIO.
            </p>
          </div>
          <button type="button" className="btn btn-secondary" onClick={onOpenWiki}>
            Abrir Wiki de Procedimentos
          </button>
        </div>
      </section>
    </Layout>
  );
};
