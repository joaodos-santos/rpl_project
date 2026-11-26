import React, { useState } from 'react';
import { Layout } from '../components/Layout';

interface WikiPageProps {
  onNavigateHome: () => void;
}

interface StepSection {
  id: string;
  title: string;
  items: string[];
}

const sections: StepSection[] = [
  {
    id: 'p1',
    title: '1 — Download do Arquivo de RPL no Portal CGNA (INTRAER)',
    items: [
      'Acessar o Portal do CGNA (https://portal.cgna.intraer/sistemas/rpl).',
      'Identificar o RPL FUTURO na cor verde e conferir a data de validade no título.',
      'Clicar em "BDR" e selecionar o CPD do ACC correspondente à sua FIR.',
      'Efetuar o download do arquivo .zip e descompactar o arquivo .txt.',
    ],
  },
  {
    id: 'p2',
    title: '2 — Upload, Validação e Tratamento do Arquivo RPL',
    items: [
      'Renomear o arquivo extraído no padrão RPL_FIR_DATA.txt (data de ativação do RPL).',
      'Selecionar o CINDACTA correspondente na página inicial da aplicação.',
      'Selecionar o arquivo .txt e clicar em "Fazer Upload" para validar cabeçalho, FIR e integridade.',
      'Após a validação, clicar no botão verde "Tratar RPL", informar o Nome do RPL (ex: RPL315) e confirmar.',
      'Baixar os 4 arquivos gerados (Corrigidos, Removidos, Estatísticas e Detalhado) e salvar o _CORRIGIDO.txt no pendrive.',
    ],
  },
  {
    id: 'p3',
    title: '3 — Inserção no SAGITARIO (Posição PLJ / GBDS)',
    items: [
      'Inserir o pendrive na posição PLJ (versão igual à cadeia operacional) e montar em /mnt via XTerm.',
      'Abrir o GBDS com credenciais cadastradas no SAGITARIO e selecionar a Base de Dados em vigor.',
      'No menu lateral esquerdo, acessar "Tratamento de RPL" → "Novo", informar o nome da sequência e salvar.',
      'Selecionar o RPL criado → "Alterar" → Importar Dados ("Substituir") → apontar para /mnt e selecionar o arquivo _CORRIGIDO.txt.',
    ],
  },
];

export const WikiPage: React.FC<WikiPageProps> = ({ onNavigateHome }) => {
  const [checked, setChecked] = useState<Record<string, boolean>>({});

  const toggle = (key: string) => {
    setChecked((prev) => ({ ...prev, [key]: !prev[key] }));
  };

  return (
    <Layout
      title="Wiki — Procedimento Operacional RPL"
      subtitle="Checklist de apoio para tratamento e liberação de RPL no SAGITARIO"
      onNavigateHome={onNavigateHome}
      showBackHome
    >
      <div className="wiki-stack">
        {sections.map((section) => (
          <section key={section.id} className="card">
            <h2>{section.title}</h2>
            <ul className="checklist">
              {section.items.map((text, idx) => {
                const key = `${section.id}-${idx}`;
                const done = !!checked[key];
                return (
                  <li key={key} className={done ? 'done' : ''}>
                    <span>{text}</span>
                    <button
                      type="button"
                      className={`btn btn-sm ${done ? 'btn-success' : 'btn-outline'}`}
                      onClick={() => toggle(key)}
                    >
                      {done ? 'Feito!' : 'A fazer'}
                    </button>
                  </li>
                );
              })}
            </ul>
          </section>
        ))}
      </div>
    </Layout>
  );
};
