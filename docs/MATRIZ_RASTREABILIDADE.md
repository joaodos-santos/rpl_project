# Matriz de Rastreabilidade — Tratador de RPL v2

- **Projeto:** Tratador de RPL v2 (`RPL`)
- **Versão do Documento:** `0.1.0` (Baseline documental preliminar — não homologada)
- **Data de Elaboração:** `2026-11-28`
- **Baseline Analisada:** Branch `v2-go-react`, commit `c78568dfd90c172417a59d30f4b9ccb45b08df45` (`c78568d`)
- **Documentos Relacionados:** [ERS (`docs/ERS.md`)](ERS.md) • [DCT (`docs/DCT.md`)](DCT.md) • [ADRs (`docs/DECISOES_ARQUITETURAIS.md`)](DECISOES_ARQUITETURAIS.md)

---

## 1. Resumo de Cobertura

| Categoria | Total | Implementado | Não implementado | Descontinuado | Cobertos por CT Manual | Cobertura por Método de Verificação |
|---|---:|---:|---:|---:|---:|---:|
| **RF** (Funcionais) | 29 | 26 | 2 | 1 | 28 | 29 (100%) |
| **RNF** (Não Funcionais) | 9 | 9 | 0 | 0 | 9 | 9 (100%) |
| **RN** (Regras de Negócio) | 10 | 10 | 0 | 0 | 10 | 10 (100%) |
| **RI** (Integrações) | 5 | 5 | 0 | 0 | 5 | 5 (100%) |
| **TOTAL** | **53** | **50** | **2** | **1** | **52** (98,1%) | **53 (100%)** |

> **Justificativa de requisito sem CT manual executável (`1` requisito):** `RPL-RF-0820` (*Histórico e comparação semanal entre ciclos*) encontra-se no estado `Não implementado` (roadmap futuro); seu método de verificação atual é **inspeção documental de contrato** (`DashboardSnapshot.SchemaVersion` e `RPLName` em `backend/internal/domain/analytics.go`), devendo receber casos de teste próprios quando entrar em implementação.  
> **Nota sobre `RPL-RF-0640`:** Embora o CRUD autenticado de regras seja `Não implementado`, o comportamento atual do botão `"Gerenciar Regras"` (modal informativo com cadeado SVG) está coberto por `RPL-CT-0720`.

---

## 2. Matriz Requisitos → Implementação → Casos de Teste

| Identificador do requisito | Título | Módulo | Dependências | Referências à implementação | Casos de teste / Verificação | Estado de implementação | Estado de validação |
|---|---|---|---|---|---|---|---|
| **RPL-RF-0100** | Exibição dos 4 CINDACTAs na tela inicial | Home / API | `RPL-RF-0240`, `RPL-RF-0500` | `frontend/src/pages/HomePage.tsx`, `backend/internal/api/handlers.go`, `backend/internal/domain/fir.go` | `RPL-CT-0100` | Implementado | Não validado |
| **RPL-RF-0110** | Consulta e classificação de vigência (UTC) do Portal CGNA | Home / CGNA | `RPL-RN-0150`, `RPL-RI-0100` | `backend/internal/cgna/client.go`, `backend/internal/api/handlers.go`, `frontend/src/pages/HomePage.tsx` | `RPL-CT-0110` | Implementado | Não validado |
| **RPL-RF-0120** | Roteamento SPA e compatibilidade com rotas legadas | Navegação / Nginx | `RPL-RI-0120` | `frontend/src/App.tsx`, `frontend/nginx.conf`, `backend/internal/domain/fir.go` | `RPL-CT-0120` | Implementado | Não validado |
| **RPL-RF-0200** | Upload e validação prévia de arquivo RPL-RVSM | Upload / Validação | `RPL-RF-0220`, `RPL-RN-0180`, `RPL-RNF-0150` | `backend/internal/api/handlers.go`, `frontend/src/pages/CindactaPage.tsx` | `RPL-CT-0200`, `RPL-CT-0210`, `RPL-CT-0220`, `RPL-CT-0230` | Implementado | Não validado |
| **RPL-RF-0210** | Identificação obrigatória do Nome do RPL | Upload / API | `RPL-RF-0200`, `RPL-RN-0140` | `frontend/src/pages/CindactaPage.tsx`, `backend/internal/api/handlers.go` | `RPL-CT-0240` | Implementado | Não validado |
| **RPL-RF-0220** | Parsing de cabeçalho e blocos de 4 linhas RPL-RVSM | Parser / Domain | `RPL-RI-0110` | `backend/internal/parser/parser.go`, `backend/internal/domain/plan.go` | `RPL-CT-0220`, `RPL-CT-0300`, `RPL-CT-0310` | Implementado | Não validado |
| **RPL-RF-0230** | Pré-tratamento comum obrigatório dos planos | Engine | `RPL-RF-0220`, `RPL-RN-0120`, `RPL-RN-0130` | `backend/internal/engine/preprocessor.go` | `RPL-CT-0320` | Implementado | Não validado |
| **RPL-RF-0240** | Motor declarativo único de exclusão e modificações | Engine / Rules | `RPL-RF-0230`, `RPL-RN-0100`, `RPL-RN-0170`, `RPL-RNF-0100`, `RPL-RNF-0120` | `backend/internal/engine/processor.go`, `backend/internal/rules/{schema,evaluator,actions,json_provider}.go`, `backend/config/cindactas/*/rules.json` | `RPL-CT-0300`, `RPL-CT-0310`, `RPL-CT-0330` | Implementado | Não validado |
| **RPL-RF-0250** | Geração padronizada dos 4 arquivos de saída e resumo | Engine / Parser | `RPL-RF-0240`, `RPL-RI-0110` | `backend/internal/engine/reports.go`, `backend/internal/parser/serializer.go` | `RPL-CT-0300`, `RPL-CT-0310` | Implementado | Não validado |
| **RPL-RF-0260** | Download dos 4 arquivos e prévia de regras no resultado | Resultado / Storage | `RPL-RF-0250`, `RPL-RF-0800` | `frontend/src/components/ResultPanel.tsx`, `backend/internal/api/handlers.go` | `RPL-CT-0300`, `RPL-CT-0900` | Implementado | Não validado |
| **RPL-RF-0270** | Envio de relatórios de erro (`error-report`) | API / Frontend | — | `backend/internal/api/router.go`, `backend/internal/api/handlers_test.go` | `RPL-CT-0340` | Descontinuado | Não validado |
| **RPL-RF-0300** | Listagem paginada de planos lidos com status visual | Planos / Analytics | `RPL-RF-0240`, `RPL-RNF-0140` | `frontend/src/components/PlansListPanel.tsx`, `backend/internal/analytics/dashboard.go` | `RPL-CT-0400` | Implementado | Não validado |
| **RPL-RF-0310** | Filtros dinâmicos por CALLSIGN, ADEP, ADES e status | Planos | `RPL-RF-0300` | `frontend/src/components/PlansListPanel.tsx` | `RPL-CT-0410` | Implementado | Não validado |
| **RPL-RF-0320** | Expansão em acordeão com regra e comparativo | Planos / Analytics | `RPL-RF-0300` | `frontend/src/components/PlansListPanel.tsx`, `backend/internal/analytics/dashboard.go` | `RPL-CT-0420` | Implementado | Não validado |
| **RPL-RF-0400** | Acesso ao Dashboard Analítico e KPIs resultantes | Dashboard / Analytics | `RPL-RF-0240`, `RPL-RN-0160` | `frontend/src/pages/DashboardPage.tsx`, `frontend/src/App.tsx`, `backend/internal/analytics/dashboard.go` | `RPL-CT-0500` | Implementado | Não validado |
| **RPL-RF-0410** | Gráfico cronológico de voos por data real do ciclo | Dashboard / Analytics | `RPL-RF-0400`, `RPL-RN-0160` | `backend/internal/analytics/dashboard.go`, `frontend/src/pages/DashboardPage.tsx` | `RPL-CT-0510` | Implementado | Não validado |
| **RPL-RF-0420** | Gráfico navegável dia a dia de EOBT (00h–23h UTC) | Dashboard / Analytics | `RPL-RF-0410`, `RPL-RN-0160` | `backend/internal/analytics/dashboard.go`, `frontend/src/pages/DashboardPage.tsx` | `RPL-CT-0510` | Implementado | Não validado |
| **RPL-RF-0430** | Rankings por Operador, ADEP, ADES, Par e Aeronave | Dashboard / Analytics | `RPL-RF-0400` | `backend/internal/analytics/dashboard.go`, `frontend/src/pages/DashboardPage.tsx` | `RPL-CT-0520` | Implementado | Não validado |
| **RPL-RF-0500** | Consulta de status e download de `aerodromos.txt` | Aeródromos (BDS) | `RPL-RN-0110` | `backend/internal/api/handlers.go`, `backend/internal/rules/aerodromes.go`, `frontend/src/pages/CindactaPage.tsx` | `RPL-CT-0600` | Implementado | Não validado |
| **RPL-RF-0510** | Upload e substituição atômica de `aerodromos.txt` (hot-reload) | Aeródromos (BDS) | `RPL-RF-0500`, `RPL-RN-0110`, `RPL-RN-0190`, `RPL-RNF-0120`, `RPL-RNF-0130` | `backend/internal/rules/aerodromes.go`, `backend/internal/api/handlers.go`, `frontend/src/pages/CindactaPage.tsx` | `RPL-CT-0610`, `RPL-CT-0620` | Implementado | Não validado |
| **RPL-RF-0600** | Tela isolada de consulta didática de regras (SE → ENTÃO) | Consulta de Regras | `RPL-RF-0240`, `RPL-RF-0500` | `backend/internal/api/handlers.go`, `backend/internal/rules/json_provider.go`, `frontend/src/pages/RulesPage.tsx`, `frontend/src/utils/ruleTranslator.ts`, `frontend/src/components/Layout.tsx` | `RPL-CT-0700` | Implementado | Não validado |
| **RPL-RF-0610** | Impacto no RPL da sessão e modal de CALLSIGNs | Consulta de Regras | `RPL-RF-0600`, `RPL-RF-0800` | `backend/internal/storage/filesystem.go`, `backend/internal/api/handlers.go`, `frontend/src/pages/RulesPage.tsx` | `RPL-CT-0710` | Implementado | Não validado |
| **RPL-RF-0620** | Busca textual e filtros rápidos na tela de regras | Consulta de Regras | `RPL-RF-0600` | `frontend/src/pages/RulesPage.tsx`, `frontend/src/utils/ruleTranslator.ts` | `RPL-CT-0720` | Implementado | Não validado |
| **RPL-RF-0630** | Simulação dry-run de regra candidata (`SimulateRule`) | Engine / Rules | `RPL-RF-0230`, `RPL-RF-0240` | `backend/internal/engine/simulator.go`, `backend/internal/domain/plan.go`, `backend/internal/engine/simulator_test.go` | `RPL-CT-0730` | Implementado | Não validado |
| **RPL-RF-0640** | Gestão de regras pela interface com autenticação | Consulta de Regras (Roadmap) | `RPL-RF-0600`, `RPL-RF-0630` | `frontend/src/pages/RulesPage.tsx` (modal placeholder) | `RPL-CT-0720` *(placeholder atual)* | Não implementado | Não validado |
| **RPL-RF-0700** | Leitura em tempo real de `wiki.md` e Markdown local | Wiki Operacional | `RPL-RF-0810`, `RPL-RNF-0110` | `backend/config/cindactas/wiki.md`, `backend/internal/api/handlers.go`, `frontend/src/pages/WikiPage.tsx`, `frontend/src/utils/markdownRenderer.tsx` | `RPL-CT-0800` | Implementado | Não validado |
| **RPL-RF-0800** | Armazenamento separado (temp >2h + persistente `_DETALHADO`) | Storage | `RPL-RF-0250`, `RPL-RI-0140` | `backend/internal/storage/filesystem.go`, `backend/cmd/server/main.go` | `RPL-CT-0900` | Implementado | Não validado |
| **RPL-RF-0810** | Seed automático não-destrutivo de configuração | Config / Boot | `RPL-RNF-0130`, `RPL-RI-0140` | `backend/internal/rules/seed.go`, `backend/cmd/server/main.go`, `backend/Dockerfile` | `RPL-CT-0910` | Implementado | Não validado |
| **RPL-RF-0820** | Histórico e comparação semanal pelo Nome do RPL | Analytics (Roadmap) | `RPL-RF-0210`, `RPL-RF-0400` | `backend/internal/domain/analytics.go` (`DashboardSnapshot`), `docs/apresentacao.html` | *Inspeção documental (sem CT até implementação)* | Não implementado | Não validado |
| **RPL-RNF-0100** | Paridade com variação zero (SHA-256 nos 4 regionais) | Engine / Rules | `RPL-RF-0240`, `RPL-RF-0250` | `backend/internal/engine/parity_test.go` | `RPL-CT-0300`, `RPL-CT-0310` | Implementado | Não validado |
| **RPL-RNF-0110** | Operação 100% offline em INTRAER (sem CDNs) | Frontend / Infra | `RPL-RI-0130` | `tratarpl.yml`, `scripts/export-prod.sh`, `scripts/atualizar-rpl.sh`, `frontend/public/` | `RPL-CT-0920`, `RPL-CT-0930` | Implementado | Não validado |
| **RPL-RNF-0120** | Concorrência segura em memória (`sync.RWMutex`) | Rules | `RPL-RF-0240`, `RPL-RF-0510` | `backend/internal/rules/json_provider.go`, `backend/internal/rules/aerodromes.go` | `RPL-CT-0730` | Implementado | Não validado |
| **RPL-RNF-0130** | Escrita atômica e criação exclusiva de configs | Rules | `RPL-RF-0510`, `RPL-RF-0810` | `backend/internal/rules/aerodromes.go`, `backend/internal/rules/seed.go` | `RPL-CT-0620`, `RPL-CT-0910` | Implementado | Não validado |
| **RPL-RNF-0140** | Responsividade para arquivos > 5.000 planos | Planos | `RPL-RF-0300`, `RPL-RF-0310` | `frontend/src/components/PlansListPanel.tsx` | `RPL-CT-0400`, `RPL-CT-0410` | Implementado | Não validado |
| **RPL-RNF-0150** | Limite de upload (`25 MiB`/`30m`) e integridade UTF-8 | API / Nginx | `RPL-RF-0200` | `backend/internal/api/handlers.go`, `frontend/nginx.conf` | `RPL-CT-0210`, `RPL-CT-0920` | Implementado | Não validado |
| **RPL-RNF-0160** | Isolamento de rede e Compose v3.3 em produção | Infra | `RPL-RI-0120`, `RPL-RI-0130` | `tratarpl.yml`, `docker-compose.yml` | `RPL-CT-0930` | Implementado | Não validado |
| **RPL-RNF-0170** | Health check e atualização segura no `gort` | API / Operação | `RPL-RNF-0110`, `RPL-RNF-0160` | `backend/internal/api/handlers.go`, `scripts/atualizar-rpl.sh` | `RPL-CT-0930` | Implementado | Não validado |
| **RPL-RNF-0180** | Identidade visual DECEA e terminologia padronizada | Frontend | `RPL-RNF-0110` | `frontend/index.html`, `frontend/public/`, `frontend/src/components/Layout.tsx`, `frontend/src/pages/HomePage.tsx` | `RPL-CT-0100`, `RPL-CT-0920` | Implementado | Não validado |
| **RPL-RN-0100** | Precedência exclusão → múltiplas modificações | Engine | `RPL-RF-0230`, `RPL-RF-0240` | `backend/internal/engine/processor.go` | `RPL-CT-0330` | Implementado | Não validado |
| **RPL-RN-0110** | Comportamento unificado de `aerodromos.txt` nos 4 CINDACTAs | Rules | `RPL-RF-0510`, `RPL-RN-0100` | `backend/internal/rules/json_provider.go`, `backend/internal/rules/registry.go` | `RPL-CT-0610` | Implementado | Não validado |
| **RPL-RN-0120** | Normalização de conflitos e duplicatas de PBN | Engine | `RPL-RF-0230` | `backend/internal/engine/preprocessor.go` | `RPL-CT-0320` | Implementado | Não validado |
| **RPL-RN-0130** | Conversão `A→F` com `REA` e remoção de `DCT` | Engine | `RPL-RF-0230` | `backend/internal/engine/preprocessor.go` | `RPL-CT-0320` | Implementado | Não validado |
| **RPL-RN-0140** | Padrão do Nome do RPL (`^[A-Za-z0-9]{1,8}$`) | API / Frontend / Wiki | `RPL-RF-0210` | `backend/internal/api/handlers.go`, `frontend/src/pages/CindactaPage.tsx`, `backend/config/cindactas/wiki.md` | `RPL-CT-0240` | Implementado | Não validado |
| **RPL-RN-0150** | Regra de vigência UTC do Portal CGNA | Home | `RPL-RF-0110` | `frontend/src/pages/HomePage.tsx` | `RPL-CT-0110` | Implementado | Não validado |
| **RPL-RN-0160** | Contabilização de voos no ciclo de 7 dias e EOBT | Analytics | `RPL-RF-0410`, `RPL-RF-0420` | `backend/internal/analytics/dashboard.go` | `RPL-CT-0510` | Implementado | Não validado |
| **RPL-RN-0170** | Catálogo declarativo de regras das 4 FIRs | Rules / Config | `RPL-RF-0240`, `RPL-RNF-0100` | `backend/config/cindactas/{sbbs,sbcw,sbre,sbaz}/rules.json` | `RPL-CT-0300`, `RPL-CT-0310`, `RPL-CT-0330`, `RPL-CT-0700` | Implementado | Não validado |
| **RPL-RN-0180** | Critérios de integridade na pré-validação RPL | API / Parser | `RPL-RF-0200` | `backend/internal/api/handlers.go` | `RPL-CT-0200`, `RPL-CT-0210`, `RPL-CT-0220`, `RPL-CT-0230` | Implementado | Não validado |
| **RPL-RN-0190** | Validação e normalização ICAO em `aerodromos.txt` | Rules | `RPL-RF-0510` | `backend/internal/rules/aerodromes.go` | `RPL-CT-0610`, `RPL-CT-0620` | Implementado | Não validado |
| **RPL-RI-0100** | Integração HTTP de leitura com o Portal CGNA | CGNA | `RPL-RF-0110` | `backend/internal/cgna/client.go` | `RPL-CT-0110` | Implementado | Não validado |
| **RPL-RI-0110** | Compatibilidade de formato CGNA e SAGITARIO (GBDS) | Parser / Engine | `RPL-RF-0220`, `RPL-RF-0250` | `backend/internal/parser/{parser,serializer}.go`, `backend/internal/engine/reports.go` | `RPL-CT-0300`, `RPL-CT-0310` | Implementado | Não validado |
| **RPL-RI-0120** | Proxy reverso interno Nginx → API Go (`/api/`) | Frontend / Infra | `RPL-RNF-0160` | `frontend/nginx.conf`, `docker-compose.yml`, `tratarpl.yml` | `RPL-CT-0120`, `RPL-CT-0930` | Implementado | Não validado |
| **RPL-RI-0130** | Proxy reverso externo de produção (`rdecntrs-gort`) | Infra | `RPL-RNF-0160`, `RPL-RNF-0170` | `tratarpl.yml`, `scripts/atualizar-rpl.sh` | `RPL-CT-0930` | Implementado | Não validado |
| **RPL-RI-0140** | Volumes persistentes do servidor `gort` | Infra / Backend | `RPL-RF-0800`, `RPL-RF-0810` | `tratarpl.yml`, `backend/cmd/server/main.go` | `RPL-CT-0800`, `RPL-CT-0900`, `RPL-CT-0910` | Implementado | Não validado |

---

## 3. Rastreabilidade Reversa (Casos de Teste → Requisitos)

| Caso de Teste | Requisitos Verificados | Estado da Execução |
|---|---|---|
| `RPL-CT-0100` | `RPL-RF-0100`, `RPL-RNF-0180` | `NÃO EXECUTADO` |
| `RPL-CT-0110` | `RPL-RF-0110`, `RPL-RN-0150`, `RPL-RI-0100` | `NÃO EXECUTADO` |
| `RPL-CT-0120` | `RPL-RF-0120`, `RPL-RI-0120` | `NÃO EXECUTADO` |
| `RPL-CT-0200` | `RPL-RF-0200`, `RPL-RN-0180` | `NÃO EXECUTADO` |
| `RPL-CT-0210` | `RPL-RF-0200`, `RPL-RN-0180`, `RPL-RNF-0150` | `NÃO EXECUTADO` |
| `RPL-CT-0220` | `RPL-RF-0200`, `RPL-RF-0220`, `RPL-RN-0180` | `NÃO EXECUTADO` |
| `RPL-CT-0230` | `RPL-RF-0200`, `RPL-RN-0180` | `NÃO EXECUTADO` |
| `RPL-CT-0240` | `RPL-RF-0210`, `RPL-RN-0140` | `NÃO EXECUTADO` |
| `RPL-CT-0300` | `RPL-RF-0220`, `RPL-RF-0240`, `RPL-RF-0250`, `RPL-RF-0260`, `RPL-RN-0170`, `RPL-RNF-0100`, `RPL-RI-0110` | `NÃO EXECUTADO` |
| `RPL-CT-0310` | `RPL-RF-0220`, `RPL-RF-0240`, `RPL-RF-0250`, `RPL-RN-0170`, `RPL-RNF-0100`, `RPL-RI-0110` | `NÃO EXECUTADO` |
| `RPL-CT-0320` | `RPL-RF-0230`, `RPL-RN-0120`, `RPL-RN-0130` | `NÃO EXECUTADO` |
| `RPL-CT-0330` | `RPL-RF-0240`, `RPL-RN-0100`, `RPL-RN-0170` | `NÃO EXECUTADO` |
| `RPL-CT-0340` | `RPL-RF-0270` | `NÃO EXECUTADO` |
| `RPL-CT-0400` | `RPL-RF-0300`, `RPL-RNF-0140` | `NÃO EXECUTADO` |
| `RPL-CT-0410` | `RPL-RF-0310`, `RPL-RNF-0140` | `NÃO EXECUTADO` |
| `RPL-CT-0420` | `RPL-RF-0320` | `NÃO EXECUTADO` |
| `RPL-CT-0500` | `RPL-RF-0400` | `NÃO EXECUTADO` |
| `RPL-CT-0510` | `RPL-RF-0410`, `RPL-RF-0420`, `RPL-RN-0160` | `NÃO EXECUTADO` |
| `RPL-CT-0520` | `RPL-RF-0430` | `NÃO EXECUTADO` |
| `RPL-CT-0600` | `RPL-RF-0500` | `NÃO EXECUTADO` |
| `RPL-CT-0610` | `RPL-RF-0510`, `RPL-RN-0110`, `RPL-RN-0190` | `NÃO EXECUTADO` |
| `RPL-CT-0620` | `RPL-RF-0510`, `RPL-RN-0190`, `RPL-RNF-0130` | `NÃO EXECUTADO` |
| `RPL-CT-0700` | `RPL-RF-0600`, `RPL-RN-0170` | `NÃO EXECUTADO` |
| `RPL-CT-0710` | `RPL-RF-0610` | `NÃO EXECUTADO` |
| `RPL-CT-0720` | `RPL-RF-0620`, `RPL-RF-0640` | `NÃO EXECUTADO` |
| `RPL-CT-0730` | `RPL-RF-0630`, `RPL-RNF-0120` | `NÃO EXECUTADO` |
| `RPL-CT-0800` | `RPL-RF-0700`, `RPL-RI-0140` | `NÃO EXECUTADO` |
| `RPL-CT-0900` | `RPL-RF-0260`, `RPL-RF-0800`, `RPL-RI-0140` | `NÃO EXECUTADO` |
| `RPL-CT-0910` | `RPL-RF-0810`, `RPL-RNF-0130`, `RPL-RI-0140` | `NÃO EXECUTADO` |
| `RPL-CT-0920` | `RPL-RNF-0110`, `RPL-RNF-0150`, `RPL-RNF-0180` | `NÃO EXECUTADO` |
| `RPL-CT-0930` | `RPL-RNF-0110`, `RPL-RNF-0160`, `RPL-RNF-0170`, `RPL-RI-0120`, `RPL-RI-0130` | `NÃO EXECUTADO` |

---

## 4. Guia Rápido de Análise de Impacto (Regressão)

| Área Alterada | Requisitos Impactados | Casos de Teste a Reexecutar |
|---|---|---|
| `backend/internal/parser/` ou `domain/plan.go` | `RPL-RF-0220`, `RPL-RF-0250`, `RPL-RI-0110` | `RPL-CT-0200`, `RPL-CT-0220`, `RPL-CT-0300`, `RPL-CT-0310`, `RPL-CT-0320` |
| `backend/internal/engine/preprocessor.go` | `RPL-RF-0230`, `RPL-RN-0120`, `RPL-RN-0130` | `RPL-CT-0300`, `RPL-CT-0310`, `RPL-CT-0320`, `RPL-CT-0730` |
| `backend/internal/rules/` ou `rules.json` | `RPL-RF-0240`, `RPL-RF-0600`, `RPL-RN-0100`, `RPL-RN-0170`, `RPL-RNF-0100` | `RPL-CT-0300`, `RPL-CT-0310`, `RPL-CT-0330`, `RPL-CT-0700`, `RPL-CT-0710`, `RPL-CT-0730` |
| `backend/internal/rules/aerodromes.go` | `RPL-RF-0500`, `RPL-RF-0510`, `RPL-RN-0110`, `RPL-RN-0190`, `RPL-RNF-0130` | `RPL-CT-0600`, `RPL-CT-0610`, `RPL-CT-0620`, `RPL-CT-0300` |
| `backend/internal/analytics/` ou `DashboardPage.tsx` | `RPL-RF-0300`..`0430`, `RPL-RN-0160` | `RPL-CT-0400`..`RPL-CT-0520` |
| `backend/internal/storage/filesystem.go` | `RPL-RF-0260`, `RPL-RF-0610`, `RPL-RF-0800` | `RPL-CT-0300`, `RPL-CT-0710`, `RPL-CT-0900` |
| `wiki.md`, `seed.go` ou `WikiPage.tsx` | `RPL-RF-0700`, `RPL-RF-0810`, `RPL-RNF-0130` | `RPL-CT-0800`, `RPL-CT-0910` |
| `tratarpl.yml`, `Dockerfile` ou `scripts/*.sh` | `RPL-RNF-0110`, `RPL-RNF-0160`, `RPL-RNF-0170`, `RPL-RI-0120`..`0140` | `RPL-CT-0910`, `RPL-CT-0920`, `RPL-CT-0930` |
