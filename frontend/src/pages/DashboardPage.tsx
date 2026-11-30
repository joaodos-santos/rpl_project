import React, { useEffect, useMemo, useState } from 'react';
import { CountItem, CycleDayStats, DashboardSnapshot, HourBucket } from '../api/client';
import { Layout } from '../components/Layout';

interface DashboardPageProps {
  fir: string;
  dashboard: DashboardSnapshot;
  onBackToResult: () => void;
  onProcessAnother: () => void;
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

interface RankingChartCardProps {
  title: string;
  subtitle: string;
  items: CountItem[];
  totalBase: number;
  accentColor: string;
  searchable?: boolean;
}

const RankingChartCard: React.FC<RankingChartCardProps> = ({
  title,
  subtitle,
  items,
  totalBase,
  accentColor,
  searchable = true,
}) => {
  const [query, setQuery] = useState('');
  const [limit, setLimit] = useState<number>(10);

  const filtered = useMemo(() => {
    const q = query.trim().toUpperCase();
    if (!q) return items;
    return items.filter(
      (item) =>
        item.code.toUpperCase().includes(q) || item.label.toUpperCase().includes(q)
    );
  }, [items, query]);

  const maxCount = items.length > 0 ? items[0].count : 1;
  const shown = limit === 0 ? filtered : filtered.slice(0, limit);

  return (
    <section className="card chart-card">
      <div className="chart-card-header">
        <div>
          <h3>{title}</h3>
          <p className="muted small">
            {subtitle} • <strong>{items.length}</strong> distintos
          </p>
        </div>

        <div className="chart-controls">
          {searchable && items.length > 8 && (
            <input
              type="text"
              className="chart-search"
              placeholder="Filtrar..."
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          )}
          {items.length > 10 && (
            <select
              className="chart-limit"
              value={limit}
              onChange={(e) => setLimit(Number(e.target.value))}
              aria-label={`Limite de itens em ${title}`}
            >
              <option value={10}>Top 10</option>
              <option value={20}>Top 20</option>
              <option value={50}>Top 50</option>
              <option value={0}>Todos ({filtered.length})</option>
            </select>
          )}
        </div>
      </div>

      {shown.length === 0 ? (
        <div className="empty-plans-box">Nenhum dado encontrado.</div>
      ) : (
        <div className="hbar-list">
          {shown.map((item) => {
            const pctWidth = maxCount > 0 ? Math.max(2, (item.count / maxCount) * 100) : 0;
            const pctTotal = totalBase > 0 ? ((item.count / totalBase) * 100).toFixed(1) : '0.0';
            return (
              <div key={item.code} className="hbar-row">
                <div className="hbar-label-row">
                  <span className="hbar-label" title={item.label}>
                    {item.label}
                  </span>
                  <span className="hbar-val">
                    <strong>{item.count.toLocaleString('pt-BR')}</strong>
                    <span className="muted small"> ({pctTotal}%)</span>
                  </span>
                </div>
                <div className="hbar-track">
                  <div
                    className="hbar-fill"
                    style={{ width: `${pctWidth}%`, backgroundColor: accentColor }}
                  />
                </div>
              </div>
            );
          })}
        </div>
      )}
    </section>
  );
};

interface DailyHourlyEOBTChartProps {
  days: CycleDayStats[];
  selectedIndex: number;
  onSelectIndex: (idx: number) => void;
}

const DailyHourlyEOBTChart: React.FC<DailyHourlyEOBTChartProps> = ({
  days,
  selectedIndex,
  onSelectIndex,
}) => {
  const [hovered, setHovered] = useState<HourBucket | null>(null);

  if (days.length === 0) {
    return null;
  }

  const safeIdx = Math.min(Math.max(0, selectedIndex), days.length - 1);
  const currentDay = days[safeIdx];
  const buckets = currentDay.hourlyDistribution;
  const maxVal = Math.max(1, ...buckets.map((b) => b.count));
  const peak = buckets.reduce((best, cur) => (cur.count > best.count ? cur : best), buckets[0]);

  const width = 960;
  const height = 250;
  const padLeft = 44;
  const padRight = 14;
  const padTop = 26;
  const padBottom = 38;
  const plotW = width - padLeft - padRight;
  const plotH = height - padTop - padBottom;
  const step = plotW / buckets.length;
  const barW = Math.max(12, step * 0.68);
  const gridTicks = [0, 0.25, 0.5, 0.75, 1];

  return (
    <section className="card chart-card">
      <div className="chart-card-header">
        <div>
          <h3>Distribuição de Voos por Horário (EOBT — UTC)</h3>
          <p className="muted small">
            <strong>{currentDay.fullLabel}</strong> •{' '}
            <strong>{currentDay.count.toLocaleString('pt-BR')}</strong> voos previstos no dia
            {peak && peak.count > 0
              ? ` • Pico: ${peak.label} (${peak.count.toLocaleString('pt-BR')} voos)`
              : ''}
          </p>
        </div>

        <div className="day-nav-controls">
          {hovered && (
            <span className="chart-hover-pill">
              {hovered.label} UTC: <strong>{hovered.count.toLocaleString('pt-BR')}</strong> voos
            </span>
          )}
          <div className="day-stepper" role="group" aria-label="Navegar entre os dias do ciclo">
            <button
              type="button"
              className="btn btn-secondary btn-sm day-step-btn"
              disabled={safeIdx <= 0}
              onClick={() => {
                setHovered(null);
                onSelectIndex(safeIdx - 1);
              }}
              aria-label="Dia anterior"
              title="Dia anterior"
            >
              ‹
            </button>
            <span className="day-stepper-label">
              {currentDay.fullLabel} ({safeIdx + 1}/{days.length})
            </span>
            <button
              type="button"
              className="btn btn-secondary btn-sm day-step-btn"
              disabled={safeIdx >= days.length - 1}
              onClick={() => {
                setHovered(null);
                onSelectIndex(safeIdx + 1);
              }}
              aria-label="Próximo dia"
              title="Próximo dia"
            >
              ›
            </button>
          </div>
        </div>
      </div>

      <div className="svg-chart-wrap">
        <svg viewBox={`0 0 ${width} ${height}`} className="svg-chart" role="img">
          {gridTicks.map((t, idx) => {
            const y = padTop + plotH * (1 - t);
            const labelVal = Math.round(maxVal * t);
            return (
              <g key={idx}>
                <line
                  x1={padLeft}
                  x2={width - padRight}
                  y1={y}
                  y2={y}
                  stroke="rgba(63, 137, 166, 0.28)"
                  strokeDasharray={t === 0 ? undefined : '4 4'}
                />
                <text x={padLeft - 8} y={y + 4} textAnchor="end" fontSize="11" fill="#BCCCDC">
                  {labelVal}
                </text>
              </g>
            );
          })}

          {buckets.map((b, i) => {
            const barH = (b.count / maxVal) * plotH;
            const x = padLeft + i * step + (step - barW) / 2;
            const y = padTop + plotH - barH;
            const isPeak = peak && b.hour === peak.hour && b.count > 0;
            const isActive = hovered?.hour === b.hour;
            return (
              <g
                key={b.hour}
                onMouseEnter={() => setHovered(b)}
                onMouseLeave={() => setHovered(null)}
                style={{ cursor: 'pointer' }}
              >
                <rect
                  x={x}
                  y={y}
                  width={barW}
                  height={Math.max(1, barH)}
                  rx={4}
                  fill={isPeak ? '#FB923C' : isActive ? '#A4E6FF' : '#65D5FF'}
                  opacity={isActive ? 1 : 0.88}
                />
                {b.count > 0 && (
                  <text
                    x={x + barW / 2}
                    y={Math.max(14, y - 6)}
                    textAnchor="middle"
                    fontSize="10.5"
                    fontWeight="700"
                    fill={isPeak ? '#FDBA74' : '#F5FBFF'}
                  >
                    {b.count}
                  </text>
                )}
                <text
                  x={x + barW / 2}
                  y={height - 14}
                  textAnchor="middle"
                  fontSize="11"
                  fill="#BCCCDC"
                >
                  {b.label}
                </text>
              </g>
            );
          })}
        </svg>
      </div>
    </section>
  );
};

interface ChronologicalDaysChartProps {
  days: CycleDayStats[];
  totalWeekly: number;
  selectedIndex: number;
  onSelectIndex: (idx: number) => void;
}

const ChronologicalDaysChart: React.FC<ChronologicalDaysChartProps> = ({
  days,
  totalWeekly,
  selectedIndex,
  onSelectIndex,
}) => {
  const maxVal = Math.max(1, ...days.map((d) => d.count));
  const width = 580;
  const height = 258;
  const padLeft = 48;
  const padRight = 16;
  const padTop = 28;
  const padBottom = 46;
  const plotW = width - padLeft - padRight;
  const plotH = height - padTop - padBottom;
  const step = plotW / Math.max(1, days.length);
  const barW = Math.min(48, step * 0.62);

  return (
    <section className="card chart-card">
      <div className="chart-card-header">
        <div>
          <h3>Voos Previstos por Dia do Ciclo (Ordem Cronológica)</h3>
          <p className="muted small">
            Ciclo de 7 dias ({days[0]?.displayDate} a {days[days.length - 1]?.displayDate}) •{' '}
            <strong>{totalWeekly.toLocaleString('pt-BR')}</strong> voos/semana • Clique em um dia
            para ver seu gráfico horário
          </p>
        </div>
      </div>

      <div className="svg-chart-wrap">
        <svg viewBox={`0 0 ${width} ${height}`} className="svg-chart" role="img">
          {[0, 0.25, 0.5, 0.75, 1].map((t, idx) => {
            const y = padTop + plotH * (1 - t);
            return (
              <g key={idx}>
                <line
                  x1={padLeft}
                  x2={width - padRight}
                  y1={y}
                  y2={y}
                  stroke="rgba(63, 137, 166, 0.28)"
                  strokeDasharray={t === 0 ? undefined : '4 4'}
                />
                <text x={padLeft - 8} y={y + 4} textAnchor="end" fontSize="11" fill="#BCCCDC">
                  {Math.round(maxVal * t)}
                </text>
              </g>
            );
          })}

          {days.map((d, i) => {
            const barH = (d.count / maxVal) * plotH;
            const x = padLeft + i * step + (step - barW) / 2;
            const y = padTop + plotH - barH;
            const isWeekend = d.dayOfWeek === 6 || d.dayOfWeek === 7;
            const isSelected = i === selectedIndex;
            return (
              <g
                key={d.date}
                onClick={() => onSelectIndex(i)}
                style={{ cursor: 'pointer' }}
              >
                <rect
                  x={x}
                  y={y}
                  width={barW}
                  height={Math.max(1, barH)}
                  rx={6}
                  fill={isSelected ? '#65D5FF' : isWeekend ? '#A78BFA' : '#34D399'}
                  opacity={isSelected ? 1 : 0.85}
                  stroke={isSelected ? '#F5FBFF' : 'none'}
                  strokeWidth={isSelected ? 2 : 0}
                />
                <text
                  x={x + barW / 2}
                  y={Math.max(14, y - 7)}
                  textAnchor="middle"
                  fontSize="11.5"
                  fontWeight="700"
                  fill="#F5FBFF"
                >
                  {d.count.toLocaleString('pt-BR')}
                </text>
                <text
                  x={x + barW / 2}
                  y={height - 23}
                  textAnchor="middle"
                  fontSize="11.5"
                  fontWeight={isSelected ? '800' : '700'}
                  fill={isSelected ? '#65D5FF' : '#F5FBFF'}
                >
                  {d.shortLabel}
                </text>
                <text
                  x={x + barW / 2}
                  y={height - 8}
                  textAnchor="middle"
                  fontSize="10.5"
                  fontWeight={isSelected ? '700' : '500'}
                  fill={isSelected ? '#A4E6FF' : '#BCCCDC'}
                >
                  {d.shortDate}
                </text>
              </g>
            );
          })}
        </svg>
      </div>
    </section>
  );
};

export const DashboardPage: React.FC<DashboardPageProps> = ({
  fir,
  dashboard,
  onBackToResult,
  onProcessAnother,
  onNavigateHome,
  onOpenWiki,
  onOpenNotice,
}) => {
  const [selectedDayIndex, setSelectedDayIndex] = useState(0);

  useEffect(() => {
    setSelectedDayIndex(0);
  }, [dashboard.generatedAt, dashboard.cycleStartDate]);

  const firUpper = fir.toUpperCase();
  const themeClass = firThemeClass[firUpper] || 'theme-sbbs';
  const { summary } = dashboard;

  return (
    <Layout
      title={`Dashboard Analítico — ${firUpper}`}
      subtitle={`Estatísticas calculadas sobre os planos resultantes (RPL ${dashboard.rplDate})`}
      onNavigateHome={onNavigateHome}
      onOpenWiki={onOpenWiki}
      onOpenNotice={onOpenNotice}
      showBackHome
    >
      <div className={`dashboard-shell ${themeClass}`}>
        <section className="card dashboard-banner">
          <div className="cindacta-title-with-map">
            <img
              src={`/firs/${firUpper.toLowerCase()}.png?v=2`}
              alt={`Área da FIR ${firUpper}`}
              className="fir-mini-map"
            />
            <div>
              <span className="fir-tag">{firUpper}</span>
              <h2>
                Dashboard Analítico —{' '}
                {dashboard.rplName ? `${dashboard.rplName} • ` : ''}RPL {dashboard.rplDate}
              </h2>
              <p className="muted small">
                Base: <strong>{summary.totalResulting.toLocaleString('pt-BR')}</strong> planos
                corrigidos (resultantes) • Ciclo:{' '}
                <strong>
                  {dashboard.cycleDays[0]?.displayDate} a{' '}
                  {dashboard.cycleDays[dashboard.cycleDays.length - 1]?.displayDate}
                </strong>
              </p>
            </div>
          </div>

          <div className="dashboard-banner-actions">
            <button type="button" className="btn btn-fir" onClick={onBackToResult}>
              ← Voltar ao Resultado
            </button>
            <button type="button" className="btn btn-secondary" onClick={onProcessAnother}>
              Tratar novo arquivo
            </button>
          </div>
        </section>

        <section className="kpi-grid">
          <div className="card kpi-card">
            <span className="metric-label">Planos Resultantes</span>
            <strong className="kpi-value text-success">
              {summary.totalResulting.toLocaleString('pt-BR')}
            </strong>
          </div>
          <div className="card kpi-card">
            <span className="metric-label">Voos Previstos / Ciclo</span>
            <strong className="kpi-value text-info">
              {summary.totalWeeklyFlights.toLocaleString('pt-BR')}
            </strong>
          </div>
          <div className="card kpi-card">
            <span className="metric-label">Operadores</span>
            <strong className="kpi-value">{summary.uniqueOperators}</strong>
          </div>
          <div className="card kpi-card">
            <span className="metric-label">ADEPs Distintos</span>
            <strong className="kpi-value">{summary.uniqueADEPs}</strong>
          </div>
          <div className="card kpi-card">
            <span className="metric-label">ADESs Distintos</span>
            <strong className="kpi-value">{summary.uniqueADESs}</strong>
          </div>
          <div className="card kpi-card">
            <span className="metric-label">Pares ADEP / ADES</span>
            <strong className="kpi-value">{summary.uniqueRoutePairs}</strong>
          </div>
          <div className="card kpi-card">
            <span className="metric-label">Tipos de Aeronave</span>
            <strong className="kpi-value">{summary.uniqueAircraftTypes}</strong>
          </div>
        </section>

        <DailyHourlyEOBTChart
          days={dashboard.cycleDays}
          selectedIndex={selectedDayIndex}
          onSelectIndex={setSelectedDayIndex}
        />

        <div className="dashboard-two-col">
          <ChronologicalDaysChart
            days={dashboard.cycleDays}
            totalWeekly={summary.totalWeeklyFlights}
            selectedIndex={selectedDayIndex}
            onSelectIndex={setSelectedDayIndex}
          />
          <RankingChartCard
            title="Planos por Operador"
            subtitle="Agrupado por prefixo ICAO / empresa"
            items={dashboard.byOperator}
            totalBase={summary.totalResulting}
            accentColor="#65D5FF"
            searchable={false}
          />
        </div>

        <div className="dashboard-two-col">
          <RankingChartCard
            title="Planos por ADEP (Origem)"
            subtitle="Aeródromos de partida nos planos corrigidos"
            items={dashboard.byADEP}
            totalBase={summary.totalResulting}
            accentColor="#34D399"
          />
          <RankingChartCard
            title="Planos por ADES (Destino)"
            subtitle="Aeródromos de destino nos planos corrigidos"
            items={dashboard.byADES}
            totalBase={summary.totalResulting}
            accentColor="#A78BFA"
          />
        </div>

        <div className="dashboard-two-col">
          <RankingChartCard
            title="Planos por Par ADEP / ADES"
            subtitle="Trechos origem → destino mais frequentes"
            items={dashboard.byRoutePair}
            totalBase={summary.totalResulting}
            accentColor="#FB923C"
          />
          <RankingChartCard
            title="Planos por Tipo de Aeronave"
            subtitle="Designador ICAO da aeronave"
            items={dashboard.byAircraftType}
            totalBase={summary.totalResulting}
            accentColor="#38BDF8"
          />
        </div>
      </div>
    </Layout>
  );
};
