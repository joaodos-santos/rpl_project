# Registro de Decisões Arquiteturais (ADRs) — Tratador de RPL v2

- **Projeto:** Tratador de RPL v2 (`RPL`)
- **Versão do Documento:** `0.1.0` (Baseline documental preliminar — não homologada)
- **Data de Elaboração:** `2026-11-28`
- **Baseline Analisada:** Branch `v2-go-react`, commit `c78568dfd90c172417a59d30f4b9ccb45b08df45` (`c78568d`)

---

## ADR-0001 — Arquitetura unificada em Go (stdlib) + React/TypeScript em substituição aos scripts legados por regional

- **Contexto:** O sistema legado (`projeto-antigo/`) mantinha implementações Python separadas por regional, com duplicação de lógica de parsing, pré-tratamento e bugs divergentes entre FIRs.
- **Decisão adotada:** Unificar o tratamento dos 4 CINDACTAs (`SBBS`, `SBCW`, `SBRE`, `SBAZ`) em uma única aplicação web composta por backend **Go 1.22** (sem dependências externas de terceiros) e frontend **React 18 + TypeScript + Vite** servido por **Nginx**.
- **Justificativa:** Reduzir duplicação de código, garantir pré-tratamento único e seguro (PBN, REA, DCT, múltiplas modificações cumulativas), gerar binário estático leve para ambiente offline e oferecer interface moderna com auditoria de planos e dashboard analítico.
- **Alternativas consideradas:** Manutenção evolutiva das aplicações Python legadas separadas por CINDACTA (não documentada em detalhes formais além do histórico de migração).
- **Consequências técnicas:** Build backend extremamente rápido e sem resolução de módulos externos (`CGO_ENABLED=0`); todos os 4 regionais compartilham um único motor (`engine.Processor`) e um único contrato REST.
- **Estado:** Aceita e implementada.
- **Referências:** `backend/go.mod`, `backend/cmd/server/main.go`, `backend/internal/engine/processor.go`, `frontend/package.json`.

---

## ADR-0002 — Motor de regras declarativo externo em JSON (`rules.json`) com `sync.RWMutex`

- **Contexto:** Inicialmente as regras regionais estavam codificadas em arquivos Go (`sbbs.go`, `sbcw.go`, `sbre.go`, `sbaz.go`), exigindo recompilação e redeploy a cada ajuste operacional de rota ou acordo.
- **Decisão adotada:** Migrar 100% das regras de exclusão e modificação dos 4 CINDACTAs para arquivos declarativos externos `backend/config/cindactas/{fir}/rules.json`, carregados por `JSONRuleProvider` com proteção `sync.RWMutex`, suportando condições e ações genéricas sobre qualquer campo do plano e simulação *dry-run* (`engine.SimulateRule`), removendo definitivamente os arquivos Go hardcoded após validação de paridade SHA-256 com variação zero.
- **Justificativa:** Preparar a ferramenta para manutenção ágil e futura gestão de regras pela interface web (hot-reload sem reiniciar container), mantendo rastreabilidade e garantia matemática de não regressão.
- **Alternativas consideradas:** Manter `StaticRuleProvider` em Go; adotar banco de dados relacional imediatamente na Entrega 1 (postergado para entregas futuras).
- **Consequências técnicas:** Regras são validadas e compiladas (incluindo regexes) no carregamento (`fail-fast`); a tela de Consulta de Regras traduz `rules.json` diretamente em português operacional; arquivos residem no volume persistente montado em produção.
- **Estado:** Aceita e implementada.
- **Referências:** `backend/internal/rules/schema.go`, `backend/internal/rules/evaluator.go`, `backend/internal/rules/actions.go`, `backend/internal/rules/json_provider.go`, `backend/internal/engine/simulator.go`, `backend/internal/engine/parity_test.go`.

---

## ADR-0003 — Comportamento unificado de `aerodromos.txt` (BDS) com hot-reload atômico

- **Contexto:** Apenas parte dos regionais (`SBBS` e `SBRE`) possuía originalmente lista externa de aeródromos, enquanto `SBCW` e `SBAZ` não contavam com esse mecanismo.
- **Decisão adotada:** Padronizar o suporte a `aerodromos.txt` para todos os 4 CINDACTAs via `AerodromeStore`: quando o arquivo existe e não está vazio para uma FIR, a regra `<FIR>-EXC-ADEP` é injetada automaticamente como 1ª exclusão antes das regras manuais (sem suprimir nenhuma regra manual); quando não existe, é ignorada sem erro. Uploads pela UI substituem o arquivo atomicamente (`CreateTemp` + `Rename`) com hot-reload imediato em memória.
- **Justificativa:** Eliminar comportamentos assimétricos entre CINDACTAs e permitir que qualquer regional passe a filtrar ADEPs da BDS imediatamente sem redeploy.
- **Alternativas consideradas:** Manter suporte restrito a SBBS/SBRE.
- **Consequências técnicas:** Todos os CINDACTAs exibem o card vertical da BDS na interface; `AerodromeStore` usa `sync.RWMutex` para segurança concorrente.
- **Estado:** Aceita e implementada.
- **Referências:** `backend/internal/rules/aerodromes.go`, `backend/internal/rules/registry.go`, `backend/internal/rules/json_provider.go`.

---

## ADR-0004 — Separação entre validação prévia (`/validate`) e processamento (`/process`) com Nome do RPL obrigatório

- **Contexto:** Antes da reorganização do fluxo, erros de arquivo só eram descobertos durante o processamento e não havia identificação padronizada do ciclo do RPL conforme o SAGITARIO.
- **Decisão adotada:** Separar a operação em duas etapas na UI: (1) `POST /api/v1/cindactas/{fir}/validate` valida formato, cabeçalho, FIR e ausência de reprocessamento; somente após aprovação o botão verde `"Tratar RPL"` é habilitado; (2) ao clicar, um modal exige o `"Nome do RPL"` (até 8 caracteres alfanuméricos, ex.: `RPL315`), enviado a `POST /api/v1/cindactas/{fir}/process`.
- **Justificativa:** Evitar processamentos incorretos, dar feedback claro em modal de erros e preparar a chave de identificação (`rplName`) para futuro histórico/comparação entre semanas.
- **Alternativas consideradas:** Fluxo em passo único com validação e processamento simultâneos.
- **Consequências técnicas:** Melhor experiência operacional e validação duplicada (frontend + backend); ver `DIV-02` quanto à diferença de comportamento sobre arquivo já processado em `/process` direto.
- **Estado:** Aceita e implementada.
- **Referências:** `backend/internal/api/handlers.go`, `frontend/src/pages/CindactaPage.tsx`.

---

## ADR-0005 — Separação de armazenamento temporário (`TEMP_JOBS_DIR`) e persistente (`DETALHADOS_DIR`)

- **Contexto:** Anteriormente todos os uploads, arquivos originais e 4 saídas ficavam acumulados indefinidamente em um diretório único `uploads/`.
- **Decisão adotada:** Separar `FileStorage` em dois diretórios configuráveis: (1) `TEMP_JOBS_DIR` (padrão `/tmp/rpl-jobs`) armazenando os 4 arquivos gerados e `meta.json` (com impactos por regra) para download imediato, com goroutine de limpeza automática removendo jobs com mais de **2 horas**; (2) `DETALHADOS_DIR` (padrão `/opt/app/detalhados`) persistindo **exclusivamente** `*_DETALHADO.txt` em subpastas por FIR (`SBBS/`, `SBCW/`, `SBRE/`, `SBAZ/`).
- **Justificativa:** Evitar crescimento indefinido de disco no servidor de produção preservando somente o artefato de auditoria (`_DETALHADO.txt`) organizado por regional.
- **Alternativas consideradas:** Retenção indefinida de todos os arquivos em `uploads/` ou armazenamento em banco de dados.
- **Consequências técnicas:** Downloads de um job permanecem disponíveis por 2 horas após o processamento; limpeza ocorre na inicialização e a cada 15 minutos; ver `DIV-03` sobre sobrescrita de mesmo nome de arquivo em `DETALHADOS_DIR`.
- **Estado:** Aceita e implementada.
- **Referências:** `backend/internal/storage/filesystem.go`, `backend/cmd/server/main.go`, `tratarpl.yml`.

---

## ADR-0006 — Seed automático não-destrutivo de configuração e externalização de `wiki.md`

- **Contexto:** Em produção (`gort`), o volume `/tiop/dados-containers/tratarpl/config` pode iniciar vazio na primeira instalação e posteriormente receber edições diretas de `rules.json`, `aerodromos.txt` e `wiki.md`.
- **Decisão adotada:** Copiar `config/cindactas/` para `/opt/app/default-config` dentro da imagem do backend e executar `rules.SeedConfigDir` no startup do Go usando criação exclusiva (`O_CREATE|O_EXCL`), copiando somente arquivos ausentes em `CONFIG_DIR`. Adicionalmente, externalizar a Wiki Operacional para `wiki.md` nesse mesmo volume, com leitura em tempo real via `GET /api/v1/wiki` (sem cache) e renderização Markdown local no frontend.
- **Justificativa:** Garantir inicialização *zero-touch* em novos deploys sem jamais sobrescrever customizações operacionais feitas em produção, além de permitir atualização do procedimento operacional sem rebuild ou reinício do container.
- **Alternativas consideradas:** Embutir `wiki.md` no código React (comportamento anterior); exigir cópia manual dos arquivos padrão no servidor antes do primeiro `up -d`.
- **Consequências técnicas:** Atualizações de imagem preservam 100% das configurações customizadas em produção; o frontend não depende de bibliotecas/CDNs externas para renderizar Markdown.
- **Estado:** Aceita e implementada.
- **Referências:** `backend/Dockerfile`, `backend/internal/rules/seed.go`, `backend/config/cindactas/wiki.md`, `backend/internal/api/handlers.go` (`handleGetWiki`), `frontend/src/utils/markdownRenderer.tsx`.

---

## ADR-0007 — Separação de Compose local vs. produção offline (`tratarpl.yml`) com dupla tag e alias de rede

- **Contexto:** O servidor de produção INTRAER (`gort`) não possui internet, opera com Docker Compose compatível com v3.3 e utiliza proxy reverso compartilhado na rede externa `rdecntrs-gort`. Além disso, `frontend/nginx.conf` encaminha `/api/` para `http://backend:8080/api/`, enquanto o serviço em produção se chama `rpl_backend`.
- **Decisão adotada:** Manter `docker-compose.yml` exclusivo para desenvolvimento/testes locais (com `build:` e portas expostas) e criar `tratarpl.yml` (Compose `3.3`, sem `build:`) apontando para `tratador_rpl_backend:latest` e `tratador_rpl_frontend:latest`, atribuindo o alias `backend` a `rpl_backend` na rede interna `rpl-internal`. Automatizar o empacotamento com dupla tag (`:<versao>` + `:latest`) em `scripts/export-prod.sh` e a atualização no servidor (incluindo remoção de containers conflitantes pelo `VIRTUAL_HOST`) em `scripts/atualizar-rpl.sh`.
- **Justificativa:** Evitar edição manual do arquivo Compose no servidor a cada versão, manter a mesma imagem frontend imutável entre local e produção e impedir conflitos de roteamento com containers legados no proxy reverso.
- **Alternativas consideradas:** Tags fixas por versão em `tratarpl.yml` (substituídas por `:latest` + dupla tag); criar um `nginx.conf` separado para produção.
- **Consequências técnicas:** Atualizações no `gort` reduzem-se ao transporte do `.tar.gz` e execução de `./atualizar-rpl.sh <pacote>.tar.gz`; ver `DIV-10` sobre avisos de depreciação de Compose v3.3 em engines v2.
- **Estado:** Aceita e implementada.
- **Referências:** `docker-compose.yml`, `tratarpl.yml`, `frontend/nginx.conf`, `scripts/export-prod.sh`, `scripts/atualizar-rpl.sh`, `DEPLOY.md`.

---

## ADR-0008 — Zero dependências externas de CDN e visualização analítica em SVG nativo

- **Contexto:** A aplicação roda na rede INTRAER sem garantia de acesso à internet pública; dependências de fontes, ícones ou bibliotecas de gráficos hospedadas externamente falhariam em produção.
- **Decisão adotada:** Servir todos os ativos estáticos localmente em `frontend/public/` (logo DECEA, favicon SVG, carta de fundo, mapas das 4 FIRs), utilizar ícones SVG inline, renderizar gráficos do Dashboard diretamente em SVG/CSS nativos e implementar parser Markdown próprio em TypeScript, mantendo `frontend/package.json` restrito apenas a `react` e `react-dom` em runtime.
- **Justificativa:** Garantir operação 100% determinística offline, bundle leve (~64 kB gzip) e facilidade de manutenção.
- **Alternativas consideradas:** Bibliotecas de gráficos (Chart.js, Recharts) ou Markdown (react-markdown) — justificativa de exclusão inferida pela busca de leveza e zero dependências adicionais.
- **Consequências técnicas:** Menor superfície de dependências vulneráveis e build rápido; gráficos e parser Markdown precisam ser mantidos internamente quando novas funcionalidades visuais forem requeridas.
- **Estado:** Aceita e implementada.
- **Referências:** `frontend/package.json`, `frontend/src/pages/DashboardPage.tsx`, `frontend/src/utils/markdownRenderer.tsx`, `frontend/public/`.
