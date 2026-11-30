# Changelog — Tratador de RPL v2

Todas as alterações relevantes registradas no repositório são documentadas neste arquivo.

> **Nota sobre histórico:** O histórico Git disponível inicia no commit `e7c8c81` (`2026-11-26`), consolidando a primeira versão funcional da arquitetura Go + React. Commits granulares anteriores não estão presentes neste repositório.

---

## [Não lançado] — Baseline Documental Preliminar (`docs v0.1.0`) — 2026-11-28

### Documentação
- Estabelecida a baseline documental preliminar (não homologada) sobre o commit `c78568d` (branch `v2-go-react`):
  - Criados `AGENTS.md`, `README.md`, `CHANGELOG.md`, `docs/ERS.md`, `docs/DCT.md`, `docs/MATRIZ_RASTREABILIDADE.md`, `docs/AI_CONTEXT.md` e `docs/DECISOES_ARQUITETURAIS.md`.
  - Registrados 53 requisitos (`29 RF`, `9 RNF`, `10 RN`, `5 RI`), 31 casos de teste manuais (`NÃO EXECUTADO`), 8 ADRs e 11 divergências/pendências para avaliação.

---

## [v4.1 / commit `c78568d`] — 2026-11-26

### Adicionado / Alterado
- Externalização da Wiki Operacional para arquivo editável em disco (`backend/config/cindactas/wiki.md`), incluído no seed automático não-destrutivo (`rules.SeedConfigDir`).
- Novo endpoint `GET /api/v1/wiki` lendo `wiki.md` em tempo real sem necessidade de reiniciar o container.
- Atualização do procedimento operacional (próximo nome da sequência no SAGITARIO, download operacional apenas do `_CORRIGIDO.txt`, montagem automática gráfica do pendrive na PLJ).
- Renderizador Markdown leve local em TypeScript (`frontend/src/utils/markdownRenderer.tsx`) e simplificação da `WikiPage.tsx` com remoção dos controles de checklist (`"A fazer"` / `"Feito!"`).
- Testes unitários para leitura ao vivo de `/api/v1/wiki` e seed não-destrutivo de `wiki.md`.

---

## [commit `4107e80`] — 2026-11-26

### Alterado
- Atualização do script de implantação no servidor (`scripts/atualizar-rpl.sh`) e ajustes finais de empacotamento/referência a `tratarpl.yml`.

---

## [v4.0 / commit `1e2f5b2`] — 2026-11-26

### Adicionado / Alterado
- Endpoint `GET /api/v1/cindactas/{fir}/rules?jobId=...` e tela isolada de Consulta de Regras (`RulesPage.tsx`) com tradução didática `SE → ENTÃO` (`ruleTranslator.ts`), filtros rápidos, pílula de impacto, modal pesquisável de CALLSIGNs afetados e botão `"Gerenciar Regras"` (modal informativo com cadeado SVG local).
- Separação de armazenamento em `FileStorage`: diretório temporário `TEMP_JOBS_DIR` (limpeza automática > 2h) e diretório persistente `DETALHADOS_DIR` (armazenando exclusivamente `*_DETALHADO.txt` por FIR).
- Seed automático não-destrutivo de `CONFIG_DIR` a partir de `/opt/app/default-config` na imagem Docker do backend.
- Separação entre ambiente local (`docker-compose.yml`) e produção offline (`tratarpl.yml`, Compose `3.3`), scripts `scripts/export-prod.sh` (dupla tag `:<versao>` + `:latest`), `scripts/atualizar-rpl.sh` e guia `DEPLOY.md`.
- Atualização do `.gitignore` para versionamento seguro no GitHub.

---

## [v2 / commit `e7c8c81`] — 2026-11-26

### Adicionado
- Nova arquitetura unificada em **Go 1.22** (stdlib) + **React 18 / TypeScript / Vite / Nginx** cobrindo os 4 CINDACTAs (`SBBS`, `SBCW`, `SBRE`, `SBAZ`).
- Motor declarativo de regras carregado 100% de arquivos externos `rules.json` (`JSONRuleProvider` com `sync.RWMutex`), validação de paridade SHA-256 com variação zero nos 4 arquivos reais do CGNA e função de simulação *dry-run* (`engine.SimulateRule`).
- Comportamento unificado de `aerodromos.txt` (BDS) nos 4 CINDACTAs com substituição atômica e hot-reload.
- Fluxo em duas etapas de upload/pré-validação (`/validate`) e tratamento (`/process`) com `Nome do RPL` obrigatório; remoção da funcionalidade legada de envio de erros (`error-report`).
- Lista dinâmica paginada de planos lidos com acordeão e comparativo Original vs. `_CORRIGIDO.txt`.
- Dashboard Analítico Operacional com ciclo cronológico real de 7 dias, gráfico de distribuição horária EOBT dia a dia e rankings.
- Integração com Portal CGNA com classificação de vigência em horário UTC, identidade visual DECEA (logo, mapas das FIRs, carta de fundo, favicon SVG local) e apresentação em `docs/apresentacao.html` / `docs/Apresentacao_RPL_v2.pdf`.
