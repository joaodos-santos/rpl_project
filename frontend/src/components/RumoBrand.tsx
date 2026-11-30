import React from 'react';

interface RumoWordmarkProps {
  className?: string;
}

/**
 * Tipografia oficial da marca RUMO (ecossistema AXIS):
 * primeira letra "R" em negrito e "UMO" em peso leve com espaçamento amplo.
 */
export const RumoWordmark: React.FC<RumoWordmarkProps> = ({ className = '' }) => (
  <span className={`rumo-wordmark ${className}`.trim()} aria-label="RUMO">
    <b>R</b>UMO
  </span>
);
