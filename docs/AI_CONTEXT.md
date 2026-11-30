# Contexto Técnico para Agentes de IA (`AI_CONTEXT.md`) — Tratador de RPL v2

- **Projeto:** Tratador de RPL v2 (`RPL`)
- **Versão do Documento:** `0.1.0` (Baseline documental preliminar — não homologada)
- **Baseline:** Branch `v2-go-react`, commit `c78568dfd90c172417a59d30f4b9ccb45b08df45` (`c78568d`), data `2026-11-28`

---

## 1. Objetivo e Escopo

Ferramenta web única para os 4 CINDACTAs (`SBBS`, `SBCW`, `SBRE`, `SBAZ`) do DECEA/SISCEAB que:
1. Consulta vigência do ciclo RPL no Portal CGNA (INTRAER).
2. Valida previamente e processa arquivos `RPL-RVSM` (`.txt`) usando pré-tratamento comum + `aerodromos.txt` (BDS) + regras declarativas externas (`rules.json`).
3. Gera os 4 arquivos padronizados (`_CORRIGIDO.txt`, `_REMOVIDOS.txt`, `_ESTATISTICA.txt`, `_DETALHADO.txt`) compatíveis com o SAGITARIO (PLJ/GBDS).
4. Oferece auditoria paginada de planos, Dashboard Analítico (ciclo cronológico de 7 dias + EOBT dia a dia), Consulta didática de Regras (SE → ENTÃO + CALLSIGNs afetados) e Wiki Operacional dinâmica (`wiki.md`).
5. Opera 100% offline em produção no servidor INTRAER (`gort`) via Docker.

---

## 2. Stack Tecnológica

- **Backend:** Go `1.22` (`backend/go.mod`, módulo `rpl-v2`), **zero dependências externas** (apenas stdlib Go: `net/http` mux Go 1.22+, `encoding/json`, `regexp`, `sync`).
- **Frontend:** React `18.3.1`, TypeScript `5.5.4`, Vite `5.4.2`, CSS puro (`styles.css`), gráficos em SVG nativo e parser Markdown próprio; servido em produção por `nginx:1.27-alpine`.
- **Infraestrutura:** Docker multi-stage (`golang:1.22-alpine` → `alpine:3.20`; `node:22-alpine` → `nginx:1.27-alpine`), `docker-compose.yml` (local) e `tratarpl.yml` (produção Compose `3.3` offline).
- **Persistência:** Sistema de arquivos (volumes Docker); sem banco de dados nesta fase.

---

## 3. Arquitetura Atual

```
[Navegador] ──▶ [Nginx :80 (rpl_frontend)]
                   ├── /           ──▶ SPA React (/usr/share/nginx/html)
                   └── /api/*      ──▶ proxy_pass http://backend:8080/api/
                                           │ (rede interna rpl-internal, alias: backend)
                                           ▼
                                  [Go API :8080 (rpl_backend)]
                                     ├── /opt/app/default-config  (seed somente leitura na imagem)
                                     ├── CONFIG_DIR               (rules.json, aerodromos.txt, wiki.md)
                                     ├── TEMP_JOBS_DIR            (4 saídas + meta.json; limpeza >2h)
                                     ├── DETALHADOS_DIR/{FIR}/    (persistência exclusiva *_DETALHADO.txt)
                                     └── HTTPS GET ──▶ Portal CGNA (timeout 4s)
```

---

## 4. Estrutura Relevante de Diretórios

```
rpl-v2/
├── AGENTS.md                       # Regras permanentes para agentes de IA
├── CHANGELOG.md / README.md        # Histórico e visão geral
├── DEPLOY.md                       # Guia de uso local e deploy offline no gort
├── docker-compose.yml              # Stack local (build, portas 8000/8080, APP_ENV=development)
├── tratarpl.yml                    # Stack produção gort (Compose 3.3, sem build, tags :latest)
├── scripts/
│   ├── export-prod.sh              # Build dupla tag (:<ver> + :latest) + docker save | gzip
│   └── atualizar-rpl.sh            # Load + down + remoção de conflitos VIRTUAL_HOST + up -d + cleanup
├── docs/                           # ERS.md, DCT.md, MATRIZ_RASTREABILIDADE.md, AI_CONTEXT.md, DECISOES_ARQUITETURAIS.md, apresentacao.*
├── backend/
│   ├── cmd/server/main.go          # Ponto de entrada HTTP, env vars, seed e loop de limpeza
│   ├── config/cindactas/           # Seed padrão: {sbbs,sbcw,sbre,sbaz}/rules.json, {sbbs,sbre}/aerodromos.txt, wiki.md
│   └── internal/
│       ├── domain/                 # Entidades: fir.go, plan.go, result.go, analytics.go
│       ├── parser/                 # parser.go (leitura 4 linhas) e serializer.go (FormatPlan)
│       ├── rules/                  # interfaces.go, schema.go, evaluator.go, actions.go, json_provider.go, aerodromes.go, registry.go, seed.go
│       ├── engine/                 # processor.go, preprocessor.go, reports.go, simulator.go
│       ├── analytics/              # dashboard.go (BuildPlanViews, BuildDashboardSnapshot)
│       ├── storage/                # filesystem.go (tempJobsDir + detalhadosDir + RuleImpacts + Cleanup)
│       ├── cgna/                   # client.go (scraping .text-success strong)
│       └── api/                    # router.go, handlers.go
└── frontend/
    ├── nginx.conf                  # Proxy /api/ -> http://backend:8080/api/ + fallback SPA
    ├── public/                     # DECEA.png, favicon.svg, chart-bg.jpg, firs/{sbbs,sbcw,sbre,sbaz}.png
    └── src/
        ├── App.tsx                 # Roteamento SPA e estado activeResult em memória
        ├── api/client.ts           # Contratos TypeScript e chamadas fetch /api/v1/*
        ├── components/             # Layout.tsx, ResultPanel.tsx, PlansListPanel.tsx
        ├── pages/                  # HomePage.tsx, CindactaPage.tsx, RulesPage.tsx, DashboardPage.tsx, WikiPage.tsx
        ├── utils/                  # ruleTranslator.ts (SE→ENTÃO), markdownRenderer.tsx
        └── styles.css              # Folha única de estilos
```

---

## 5. Pontos de Entrada da Aplicação

- **Backend:** `backend/cmd/server/main.go` (`main()`) → `rules.SeedConfigDir` → `rules.NewAerodromeStore` → `rules.NewJSONRuleProvider` → `engine.NewProcessor` → `storage.NewFileStorage` + `StartCleanupLoop(2h, 15m)` → `api.NewServer` → `http.ListenAndServe`.
- **Frontend:** `frontend/index.html` → `frontend/src/main.tsx` → `frontend/src/App.tsx` (`parseRoute`).

---

## 6. Responsabilidades dos Principais Módulos

| Módulo | Responsabilidade Principal |
|---|---|
| `internal/domain` | Modelos puros (`FIR`, `Plan` com helpers de mutação/clonagem/RMK/PBN/EET, `ProcessResult`, `DashboardSnapshot`, `PlanView`). |
| `internal/parser` | Valida cabeçalho `RPL RVSM <FIR> - DD/MM/AA`, extrai blocos de 4 linhas (`#`..`@`) e serializa de volta sem mutar `Plan`. |
| `internal/rules` | Carrega `rules.json` (`JSONRuleProvider`) e `aerodromos.txt` (`AerodromeStore`) com `sync.RWMutex`; compila condições/ações declarativas; executa seed não-destrutivo (`seed.go`). |
| `internal/engine` | Orquestra pré-tratamento (`preprocessor.go`), avaliação de exclusões/modificações (`processor.go`), geração dos 4 relatórios (`reports.go`) e dry-run (`simulator.go`). |
| `internal/analytics` | Gera `[]PlanView` e `DashboardSnapshot` (ciclo real de 7 dias, EOBT 00h–23h por data, rankings sobre planos resultantes). |
| `internal/storage` | Salva 4 saídas + `meta.json` (com `RuleImpacts`) em `TEMP_JOBS_DIR` (limpeza >2h) e persiste apenas `*_DETALHADO.txt` em `DETALHADOS_DIR/{FIR}/`. |
| `internal/cgna` | Consulta HTTP `GET` (timeout 4s) no Portal CGNA e extrai texto de `.text-success strong`. |
| `internal/api` | Roteamento HTTP (`router.go`), validação multipart (`25 MiB`), handlers REST (`handlers.go`) e CORS. |
| `frontend/src/utils` | `ruleTranslator.ts` traduz `RuleItemView` em etiquetas `SE → ENTÃO`; `markdownRenderer.tsx` converte `wiki.md` em elementos React. |

---

## 7. Fluxos de Processamento de Dados e Arquivos

1. **Validação Prévia:** `CindactaPage` → `POST /api/v1/cindactas/{fir}/validate` → `validateRPLContent` (não vazio, UTF-8, sem byte nulo, `parser.Parse`, rejeita `AlreadyProcessed` e `len(Plans)==0`) → libera botão verde `"Tratar RPL"`.
2. **Processamento:** Modal exige `rplName` (`^[A-Za-z0-9]{1,8}$`) → `POST /api/v1/cindactas/{fir}/process` → `Processor.Process`:
   - `parser.Parse(content, fir)` → `provider.GetRuleSet(fir)` (injeta `<FIR>-EXC-ADEP` na posição 0 se `aerodromos.txt` configurado).
   - Para cada plano: `Preprocess(plan)` → loop `Exclusions` (para na 1ª) → loop `Modifications` (avalia todas cumulativamente).
   - `GenerateReports(result)` → `storage.SaveJob` (grava 4 arquivos + `meta.json` em `TEMP_JOBS_DIR/<jobId>/` e apenas `*_DETALHADO.txt` em `DETALHADOS_DIR/<FIR>/`) → `BuildDashboardSnapshot` + `BuildPlanViews`.
3. **Consulta de Regras:** `RulesPage` → `GET /api/v1/cindactas/{fir}/rules?jobId=...` → lê `GetRuleFile(fir)` + `AerodromeStore.Info(fir)` + `LoadJobMeta(jobId)` (se mesma FIR) → `ruleTranslator.ts` renderiza `SE → ENTÃO`.
4. **Wiki Dinâmica:** `WikiPage` → `GET /api/v1/wiki` → lê `WIKI_FILE` (`<CONFIG_DIR>/wiki.md`) direto do disco sem cache → `WikiMarkdown` renderiza.

---

## 8. Modelos e Estruturas de Dados Principais

- **`domain.Plan`** (`domain/plan.go`): linhas brutas (`Line0`, `Line1Raw`, `Line2Original`, `Line2Raw`, `Line3`), campos extraídos (`ADEP`, `ADES`, `Callsign`, `Operator`, `DaysOfWeek`, `ValidFrom`, `ValidTo`, `AircraftType`, `EOBT`, `Speed`, `Level`), listas (`Route []string`, `Line2Tokens []string`, `PBN []string`, `EET []EETEntry`), flags de mutação e resultado (`Status` `A`/`M`/`R`, `ExcludedBy`, `ModifiedBy`).
- **`rules.RuleFile` / `RuleDefinition`** (`rules/schema.go`): `{version, fir, exclusions[], modifications[]}`; cada regra possui `id`, `order`, `enabled`, `description`, `conditions` (`ConditionGroup`: `all`/`any`/`not` recursivos sobre `field`+`op`) e `actions` (`ActionSpec[]` com `when` e `stopIfApplied`).
- **`domain.DashboardSnapshot`** (`domain/analytics.go`): `SchemaVersion: "1.1"`, `RPLName`, `CycleStartDate/EndDate`, `Summary`, `ByOperator`, `ByADEP`, `ByADES`, `ByRoutePair`, `ByAircraftType`, `CycleDays[7]` (cada dia com `HourlyDistribution[24]`).
- **`storage.JobMeta`** (`storage/filesystem.go`): `JobID` (24 hex), `FIR`, `BaseName`, `CreatedAt`, `Files`, `RuleImpacts` (`ruleId -> {count, callsigns[], callsignCounts}`).

---

## 9. Interfaces e Contratos (API REST `/api/v1`)

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/api/v1/health` | Saúde do backend (`{"status":"ok"}`). |
| `GET` | `/api/v1/cgna-status` | Status de vigência no Portal CGNA (`{available, info, portalUrl}`). |
| `GET` | `/api/v1/wiki` | Conteúdo em tempo real de `wiki.md` (`{content, updatedAt}`). |
| `GET` | `/api/v1/cindactas` | Lista dos 4 CINDACTAs com contagens de regras e metadados de `aerodromos.txt`. |
| `GET` | `/api/v1/cindactas/{fir}/rules?jobId=` | Definições de regras da FIR + status de `aerodromos.txt` + impactos/CALLSIGNs opcionais do `jobId`. |
| `POST` | `/api/v1/cindactas/{fir}/validate` | Multipart `file` (`.txt`); valida estrutura/FIR sem processar. |
| `POST` | `/api/v1/cindactas/{fir}/process` | Multipart `file` (`.txt`) + `rplName`; processa e retorna `jobId`, links, stats, `plans` e `dashboard`. |
| `GET` | `/api/v1/cindactas/{fir}/aerodromes` | Metadados de `aerodromos.txt` da FIR. |
| `GET` | `/api/v1/cindactas/{fir}/aerodromes/download` | Download do `aerodromos.txt` atual da FIR. |
| `POST` | `/api/v1/cindactas/{fir}/aerodromes` | Multipart `file` (`.txt`); substitui atomicamente com hot-reload. |
| `GET` | `/api/v1/jobs/{jobId}/files/{kind}` | Download de `corrigido`, `removidos`, `estatistica` ou `detalhado`. |

---

## 10. Regras de Negócio Críticas

- **Pré-tratamento universal:** `PBN` (`S2` remove `S1`, `C4` remove `C3`, `D4` remove `D3`, sem duplicatas); `REA` converte `A→F`; `len(Route) >= 3` remove todos os `DCT`.
- **Ordem de avaliação:** `<FIR>-EXC-ADEP` (se `aerodromos.txt` configurado) → exclusões manuais (1ª encerra) → todas as modificações ativas (cumulativas).
- **Paridade SHA-256 travada:** `parity_test.go` trava os hashes SHA-256 dos 4 arquivos de saída e `_INFO` nos 4 arquivos reais do CGNA (`SBBS`: 5419/1684/117/117/3735; `SBCW`: 4437/115/107/107/4322; `SBRE`: 1769/29/208/249/1740; `SBAZ`: 847/0/2/2/847).
- **Vigência CGNA em UTC:** `initialDateUTC > todayUTC` → `FUTURO` (verde); `<=` → `ATUAL` (âmbar).
- **Formato `Nome do RPL`:** `^[A-Za-z0-9]{1,8}$`, maiúsculas.

---

## 11. Convenções de Desenvolvimento

- **Backend:** Go puro (stdlib), comentários e mensagens operacionais em português do Brasil, testes em `*_test.go` usando pacotes `*_test`.
- **Frontend:** TypeScript estrito, componentes funcionais React, CSS centralizado em `frontend/src/styles.css`, ícones SVG inline locais, zero CDNs externas.
- **Terminologia de UI:** Usar `"Ferramenta única"` (evitar `"motor"` na interface do usuário).
- **Identificadores documentais:** `RPL-[RF|RNF|RN|RI|CT]-XXXX` (ver `AGENTS.md`).

---

## 12. Configurações Relevantes (Variáveis de Ambiente)

| Variável | Padrão | Uso |
|---|---|---|
| `PORT` | `8080` | Porta HTTP do backend Go. |
| `APP_ENV` | `development` (`production` no Dockerfile/tratarpl.yml) | Identificação do ambiente nos logs. |
| `CONFIG_DIR` | `/opt/app/config/cindactas` | Diretório persistente de `rules.json`, `aerodromos.txt` e `wiki.md`. |
| `DEFAULT_CONFIG_DIR` | `/opt/app/default-config` | Origem somente-leitura do seed automático não-destrutivo. |
| `WIKI_FILE` | `<CONFIG_DIR>/wiki.md` | Caminho lido em tempo real por `GET /api/v1/wiki`. |
| `TEMP_JOBS_DIR` | `/tmp/rpl-jobs` | Diretório temporário dos 4 arquivos de download (expiração 2h). |
| `DETALHADOS_DIR` | `/opt/app/detalhados` | Persistência exclusiva de `*_DETALHADO.txt` por subpasta de FIR. |
| `CGNA_PORTAL_URL` | `https://portal.cgna.intraer/sistemas/rpl` | URL consultada pelo cliente CGNA. |

---

## 13. Comandos Principais

- **Subir local:** `docker compose up -d --build` (Frontend `:8000`, Backend `:8080`).
- **Parar local:** `docker compose stop` / `docker compose down`.
- **Testes Go (com Go local):** `cd backend && go test -v ./...`
- **Testes Go (via Docker):** `docker run --rm -v "$(pwd):/workspace" -w /workspace/backend golang:1.22-alpine go test -v ./...`
- **Empacotamento offline (`gort`):** `./scripts/export-prod.sh <versao>` (gera `tratador_rpl_v<versao>.tar.gz` com tags `:<versao>` e `:latest`).
- **Atualização no `gort`:** `./atualizar-rpl.sh tratador_rpl_v<versao>.tar.gz` (usa `tratarpl.yml`).

---

## 14. Restrições Técnicas

- Servidor `gort` sem acesso à internet (imagens pré-carregadas via `docker load`, zero CDNs).
- Compatibilidade obrigatória de `tratarpl.yml` com Docker Compose `3.3` (`external: name: rdecntrs-gort`).
- `projeto-antigo/`, `backend/testdata/real/`, `*.tar.gz`, `detalhados/`, `tmp_storage/` e `uploads/` **não devem ser versionados** (ver `.gitignore`).
- Não incluir credenciais, senhas, chaves privadas ou dados operacionais reais em documentação ou testes versionados.

---

## 15. Limitações e Pendências Conhecidas

- Sem autenticação/controle de acesso (inclusive em `POST /aerodromes`, ver `DIV-04`).
- CRUD de regras (`RPL-RF-0640`) e histórico semanal (`RPL-RF-0820`) ainda não implementados; `engine.SimulateRule` (`RPL-RF-0630`) ainda sem endpoint HTTP (`DIV-09`).
- Estado de resultado e `jobId` mantidos em memória React (`DIV-06`); `DETALHADOS_DIR` sobrescreve mesmo nome de arquivo (`DIV-03`); dupla convenção de versão `v2`/`2.0.0` vs. `v4.1` (`DIV-01`); ver lista completa (`DIV-01` a `DIV-11`) em `docs/ERS.md` seção 13.

---

## 16. Mapa de Navegação Técnica

| Tipo de alteração | Arquivos e módulos relevantes | Requisitos associados | Observações |
|---|---|---|---|
| Parsing / serialização RPL-RVSM | `backend/internal/parser/{parser,serializer}.go`, `backend/internal/domain/plan.go` | `RPL-RF-0220`, `RPL-RF-0250`, `RPL-RI-0110` | Preservar compatibilidade 10 e 11+ tokens e paridade SHA-256. |
| Pré-tratamento comum (PBN/REA/DCT) | `backend/internal/engine/preprocessor.go` | `RPL-RF-0230`, `RPL-RN-0120`, `RPL-RN-0130` | Executado antes de todas as regras regionais e em `SimulateRule`. |
| Regras regionais ou motor declarativo | `backend/config/cindactas/*/rules.json`, `backend/internal/rules/{schema,evaluator,actions,json_provider}.go` | `RPL-RF-0240`, `RPL-RN-0100`, `RPL-RN-0170`, `RPL-RNF-0100`, `RPL-RNF-0120` | Validar com `parity_test.go` e `declarative_test.go`. |
| Aeródromos BDS (`aerodromos.txt`) | `backend/internal/rules/{aerodromes,registry}.go`, `backend/internal/api/handlers.go`, `frontend/src/pages/CindactaPage.tsx` | `RPL-RF-0500`, `RPL-RF-0510`, `RPL-RN-0110`, `RPL-RN-0190`, `RPL-RNF-0130` | Escrita atômica e hot-reload sob `sync.RWMutex`. |
| Validação prévia e Nome do RPL | `backend/internal/api/handlers.go`, `frontend/src/pages/CindactaPage.tsx` | `RPL-RF-0200`, `RPL-RF-0210`, `RPL-RN-0140`, `RPL-RN-0180` | Checar `DIV-02` ao mexer em `/validate` vs `/process`. |
| Lista de planos e Dashboard | `backend/internal/analytics/dashboard.go`, `backend/internal/domain/analytics.go`, `frontend/src/components/PlansListPanel.tsx`, `frontend/src/pages/DashboardPage.tsx` | `RPL-RF-0300`..`0430`, `RPL-RN-0160`, `RPL-RNF-0140` | Métricas sempre sobre planos resultantes (`Status != Removed`). |
| Tela de Consulta de Regras | `backend/internal/api/handlers.go`, `frontend/src/pages/RulesPage.tsx`, `frontend/src/utils/ruleTranslator.ts` | `RPL-RF-0600`..`0640` | Nunca exibir JSON bruto; manter ícone cadeado SVG local em "Gerenciar Regras". |
| Simulação Dry-Run (`SimulateRule`) | `backend/internal/engine/simulator.go`, `backend/internal/domain/plan.go` (`Clone`) | `RPL-RF-0630` | Nunca mutar os planos originais recebidos. |
| Wiki Operacional (`wiki.md`) | `backend/config/cindactas/wiki.md`, `backend/internal/rules/seed.go`, `backend/internal/api/handlers.go`, `frontend/src/pages/WikiPage.tsx`, `frontend/src/utils/markdownRenderer.tsx` | `RPL-RF-0700`, `RPL-RF-0810` | Leitura sem cache em disco; seed nunca sobrescreve. |
| Armazenamento e retenção | `backend/internal/storage/filesystem.go`, `backend/cmd/server/main.go` | `RPL-RF-0800`, `RPL-RI-0140` | `DETALHADOS_DIR` deve receber exclusivamente `*_DETALHADO.txt`. |
| Integração Portal CGNA / Home | `backend/internal/cgna/client.go`, `frontend/src/pages/HomePage.tsx` | `RPL-RF-0100`, `RPL-RF-0110`, `RPL-RN-0150`, `RPL-RI-0100` | Comparação de data estritamente em UTC. |
| Deploy offline / Docker / Scripts | `backend/Dockerfile`, `frontend/Dockerfile`, `frontend/nginx.conf`, `docker-compose.yml`, `tratarpl.yml`, `scripts/*.sh`, `DEPLOY.md` | `RPL-RNF-0110`, `RPL-RNF-0160`, `RPL-RNF-0170`, `RPL-RI-0120`..`0140` | Manter `tratarpl.yml` compatível com Compose 3.3 e alias `backend`. |

---

## 17. Referências aos Demais Documentos

- [Especificação de Requisitos de Software (`docs/ERS.md`)](ERS.md)
- [Documento de Casos de Teste (`docs/DCT.md`)](DCT.md)
- [Matriz de Rastreabilidade (`docs/MATRIZ_RASTREABILIDADE.md`)](MATRIZ_RASTREABILIDADE.md)
- [Decisões Arquiteturais (`docs/DECISOES_ARQUITETURAIS.md`)](DECISOES_ARQUITETURAIS.md)
- [Instruções Permanentes para Agentes (`AGENTS.md`)](../AGENTS.md)
- [Guia de Deploy Offline (`DEPLOY.md`)](../DEPLOY.md)
- [Histórico de Alterações (`CHANGELOG.md`)](../CHANGELOG.md)
