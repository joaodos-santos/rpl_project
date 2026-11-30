# Especificação de Requisitos de Software (ERS) — Tratador de RPL v2

---

## 1. Identificação do Documento

| Atributo | Valor |
|---|---|
| **Projeto** | Tratador de RPL v2 |
| **Identificador Oficial** | `RPL` |
| **Documento** | Especificação de Requisitos de Software (`docs/ERS.md`) |
| **Versão do Documento** | `0.1.0` (Baseline documental preliminar — não homologada) |
| **Versão da Aplicação** | `2.0.0` (`frontend/package.json`) / `v2` (UI) / pacote offline `v4.1` (ver `DIV-01`) |
| **Data de Elaboração** | `2026-11-28` |
| **Branch Analisada** | `v2-go-react` |
| **Commit Git Analisado** | `c78568dfd90c172417a59d30f4b9ccb45b08df45` (`c78568d`) |
| **Alterações Locais Não Commitadas** | Não (árvore Git limpa na baseline analisada; apenas diretórios/artefatos ignorados no `.gitignore`) |
| **Norma de Referência** | ISO/IEC/IEEE 29148:2018 (adaptada ao porte do projeto) |

---

## 2. Controle de Versão e Histórico de Revisões

| Versão | Data | Autor / Origem | Descrição da Revisão |
|---|---|---|---|
| `0.1.0` | `2026-11-28` | Engenharia reversa assistida | Criação da baseline documental preliminar a partir do estado atual do repositório (`c78568d`) e das decisões registradas no ciclo de desenvolvimento. |

---

## 3. Objetivo

Estabelecer de forma objetiva, verificável e rastreável os requisitos funcionais, não funcionais, regras de negócio e requisitos de integração do sistema **Tratador de RPL v2** (`RPL`), refletindo fielmente seu estado atual de desenvolvimento — incluindo funcionalidades implementadas, descontinuadas, planejadas e divergências identificadas — sem pressupor homologação prévia.

---

## 4. Escopo

O **Tratador de RPL v2** é uma aplicação web unificada voltada aos 4 Centros Integrados de Defesa Aérea e Controle de Tráfego Aéreo (**CINDACTA I / SBBS**, **CINDACTA II / SBCW**, **CINDACTA III / SBRE** e **CINDACTA IV / SBAZ**) do DECEA/SISCEAB para:

- Consultar a disponibilidade do ciclo RPL publicado no Portal do CGNA (INTRAER).
- Validar previamente e processar arquivos `RPL-RVSM` (`.txt`) aplicando pré-tratamento comum, filtragem unificada por `aerodromos.txt` (BDS) e regras declarativas externas (`rules.json`) de exclusão e múltiplas modificações.
- Gerar e disponibilizar para download os 4 arquivos padronizados de saída (`_CORRIGIDO.txt`, `_REMOVIDOS.txt`, `_ESTATISTICA.txt` e `_DETALHADO.txt`) compatíveis com importação no **SAGITARIO (PLJ / GBDS)**.
- Permitir auditoria visual dos planos lidos (com filtros em tempo real e acordeão), análise operacional no **Dashboard Analítico** (ciclo real de 7 dias e distribuição horária EOBT dia a dia), consulta didática de regras ativas, atualização hot-reload de `aerodromos.txt` e consulta à **Wiki Operacional** externalizada em `wiki.md`.
- Operar integralmente offline em produção no servidor INTRAER (`gort`) via containers Docker pré-empacotados.

**Fora do escopo implementado nesta baseline:** autenticação/controle de acesso por perfil, interface gráfica de CRUD de regras (apenas botão informativo de implementação futura) e persistência histórica em banco de dados para comparação entre semanas.

---

## 5. Glossário, Siglas e Definições

| Termo / Sigla | Definição |
|---|---|
| **ACC** | Centro de Controle de Área (*Area Control Center*). |
| **ADEP / ADES** | Aeródromo de Partida (*Aerodrome of Departure*) / Aeródromo de Destino (*Aerodrome of Destination*), código ICAO de 4 caracteres. |
| **BDS** | Base de Dados do SAGITARIO (origem da lista oficial de aeródromos por FIR). |
| **CALLSIGN** | Indicativo de chamada / matrícula da aeronave no plano de voo (ex.: `AZU2491`, `TAM4789`). |
| **CGNA** | Centro de Gerenciamento da Navegação Aérea (fonte dos arquivos `RPL-RVSM`). |
| **CINDACTA** | Centro Integrado de Defesa Aérea e Controle de Tráfego Aéreo (I: SBBS, II: SBCW, III: SBRE, IV: SBAZ). |
| **DCT** | *Direct* — indicador de segmento direto na rota ATS. |
| **DECEA** | Departamento de Controle do Espaço Aéreo. |
| **Dry-Run** | Execução simulada de uma regra candidata sobre uma lista de planos sem alterar os dados originais. |
| **EET** | *Estimated Elapsed Time* — tempo estimado decorrido até fronteira de FIR/localidade (ex.: `EET/SBBS0045`). |
| **EOBT** | *Estimated Off-Block Time* — horário estimado de calço fora em UTC (`HHMM`). |
| **FIR** | Região de Informação de Voo (`SBBS`, `SBCW`, `SBRE`, `SBAZ`). |
| **GBDS / PLJ** | Gerenciador de Base de Dados / Posição de Planejamento do SAGITARIO. |
| **Hot-Reload** | Recarga em memória de arquivos de configuração (`aerodromos.txt`, `rules.json`, `wiki.md`) sem reiniciar o container. |
| **ICAO** | *International Civil Aviation Organization* (Organização da Aviação Civil Internacional). |
| **INTRAER** | Rede corporativa interna da Força Aérea Brasileira / DECEA, sem acesso à internet no servidor `gort`. |
| **PBN** | *Performance-Based Navigation* (códigos de 2 caracteres no campo `PBN/`, ex.: `A1`, `B1`, `S2`). |
| **REA** | Rota Especial de Aeronaves em Voo Visual. |
| **RMK** | *Remarks* — observações adicionais no campo `RMK/` da linha 2 do plano. |
| **RPL / RPL-RVSM** | Plano de Voo Repetitivo (*Repetitive Flight Plan*) em formato de blocos de 4 linhas (`#` até `@`). |
| **SAGITARIO** | Sistema Avançado de Gerenciamento de Informações de Tráfego Aéreo e Relatório de Interesse Operacional. |
| **Seed Automático** | Cópia inicial automática de arquivos padrão embarcados na imagem para o volume persistente sem sobrescrever arquivos existentes. |
| **UTC** | Tempo Universal Coordenado (*Coordinated Universal Time*). |

---

## 6. Visão Geral da Aplicação

O sistema adota arquitetura cliente-servidor desacoplada em dois containers Docker:

1. **Frontend (`frontend/`)**: SPA em **React 18 + TypeScript + Vite**, servida por **Nginx 1.27 Alpine**, responsável pela interface institucional DECEA, validação de formulários, visualização de planos em acordeão, gráficos SVG nativos do Dashboard, tradução didática de regras (SE → ENTÃO), renderização local de Markdown da Wiki e proxy reverso `/api/` para o backend.
2. **Backend (`backend/`)**: API HTTP REST em **Go 1.22** utilizando exclusivamente biblioteca padrão (`net/http`, `encoding/json`, `regexp`, `sync`), responsável por parsing/serialização RPL-RVSM, pré-tratamento comum, motor declarativo de regras carregado de `rules.json` + `aerodromos.txt` (com `sync.RWMutex`), geração dos 4 arquivos de saída, cálculo do snapshot analítico, armazenamento separado (temporário + persistente `_DETALHADO`), seed automático, leitura em tempo real de `wiki.md` e consulta ao Portal CGNA.

---

## 7. Atores, Perfis de Usuários e Permissões

Atualmente a aplicação **não possui autenticação ou segregação formal de perfis**. Os papéis abaixo refletem o uso operacional observado:

| Ator | Descrição | Permissões Atuais |
|---|---|---|
| **Operador Regional (CINDACTA I–IV)** | Militar/profissional responsável pelo tratamento semanal do RPL e importação no SAGITARIO. | Acesso irrestrito à interface web: validar/tratar RPL, baixar arquivos, consultar planos/dashboard/regras/wiki e substituir `aerodromos.txt`. |
| **Administrador de Infraestrutura / TIOP (`gort`)** | Responsável por empacotamento offline, deploy, manutenção dos volumes persistentes e edição direta em disco de `rules.json` e `wiki.md`. | Acesso via sistema operacional/Docker no servidor `gort` e execução de `scripts/export-prod.sh` e `scripts/atualizar-rpl.sh`. |
| **Administrador de Regras (Futuro)** | Perfil previsto para criação/edição/exclusão de regras pela interface web. | Não implementado nesta baseline (previsto exigir autenticação em versão futura). |

---

## 8. Requisitos Funcionais

> **Nota normativa:** Todos os requisitos abaixo iniciam com estado de validação **Não validado**, aguardando execução manual do [Documento de Casos de Teste](DCT.md) e homologação pelo responsável pelo projeto.

### Faixa 0100 — Seleção Regional, Navegação e Portal CGNA

#### RPL-RF-0100 — Exibição dos 4 CINDACTAs na tela inicial
- **Especificação:** O sistema deverá exibir na página inicial os 4 centros regionais (`SBBS`, `SBCW`, `SBRE`, `SBAZ`) em cartões distintos contendo mapa geográfico oficial da FIR, cor temática, sede, contagem de regras de exclusão e modificação ativas e status/quantidade do arquivo `aerodromos.txt`.
- **Módulo associado:** Frontend (`HomePage`) / Backend (`api`, `domain`, `rules`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Os 4 cartões são exibidos a partir de `GET /api/v1/cindactas`, refletindo contagens reais de regras e status de `aerodromos.txt`, com mapas locais `/firs/{fir}.png`.
- **Dependências:** `RPL-RF-0240`, `RPL-RF-0500`
- **Referências no código-fonte:** `frontend/src/pages/HomePage.tsx`, `backend/internal/api/handlers.go` (`handleListCindactas`), `backend/internal/domain/fir.go`
- **Casos de teste associados:** `RPL-CT-0100`

#### RPL-RF-0110 — Consulta e classificação de vigência (UTC) do Portal CGNA
- **Especificação:** O sistema deverá consultar o Portal do CGNA e exibir na tela inicial um bloco separado com a informação vigente e um selo colorido calculado em horário UTC (`FUTURO` em verde quando a data inicial for estritamente maior que a data UTC atual; `ATUAL` em âmbar caso contrário; `INDISPONÍVEL` em caso de falha ou indisponibilidade), sem texto explicativo abaixo da data.
- **Módulo associado:** Frontend (`HomePage`) / Backend (`cgna`, `api`)
- **Prioridade:** Média
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** `GET /api/v1/cgna-status` retorna JSON `{available, info, portalUrl}`; a comparação de datas usa exclusivamente `Date.UTC`; erro de rede no CGNA não impede o carregamento dos 4 CINDACTAs.
- **Dependências:** `RPL-RN-0150`, `RPL-RI-0100`
- **Referências no código-fonte:** `backend/internal/cgna/client.go`, `backend/internal/api/handlers.go` (`handleCGNAStatus`), `frontend/src/pages/HomePage.tsx` (`evaluateCGNAValidity`)
- **Casos de teste associados:** `RPL-CT-0110`

#### RPL-RF-0120 — Roteamento SPA e compatibilidade com rotas legadas
- **Especificação:** O sistema deverá suportar navegação client-side para `/`, `/wiki`, `/cindacta/{fir}`, `/cindacta/{fir}/rules` e `/cindacta/{fir}/dashboard`, mantendo compatibilidade com os caminhos legados `/cindacta1` a `/cindacta4` e redirecionando rotas desconhecidas para `/`.
- **Módulo associado:** Frontend (`App`) / Proxy (`nginx.conf`)
- **Prioridade:** Média
- **Origem:** Inferido
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2) / `1e2f5b2` (rota `/rules`)
- **Revisão:** 1
- **Critérios de aceitação:** Acesso direto via URL a qualquer rota SPA é servido pelo `try_files` do Nginx; `/cindacta1..4` abrem as FIRs correspondentes; `/dashboard` sem resultado ativo na sessão redireciona para `/cindacta/{fir}`.
- **Dependências:** `RPL-RI-0120`
- **Referências no código-fonte:** `frontend/src/App.tsx` (`parseRoute`), `frontend/nginx.conf`, `backend/internal/domain/fir.go` (`ParseFIR`)
- **Casos de teste associados:** `RPL-CT-0120`

---

### Faixa 0200 — Upload, Validação Prévia e Processamento de RPL

#### RPL-RF-0200 — Upload e validação prévia de arquivo RPL-RVSM
- **Especificação:** O sistema deverá disponibilizar um fluxo separado de upload e validação prévia (`POST /api/v1/cindactas/{fir}/validate`) que verifica extensão `.txt`, conteúdo não vazio, texto UTF-8 legível, presença do cabeçalho `RPL RVSM <FIR> - <DD/MM/AA>`, compatibilidade com a FIR selecionada, ausência da marcação `CORRIGIDO AUTOMATICAMENTE` e existência de ao menos um bloco válido de 4 linhas, independentemente da data do arquivo; em caso de erro, deverá exibir modal com a lista de falhas, e em caso de sucesso deverá habilitar o botão verde `"Tratar RPL"`.
- **Módulo associado:** Backend (`api`, `parser`) / Frontend (`CindactaPage`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Arquivos válidos retornam HTTP `200` (`valid: true`, `fir`, `date`, `totalPlans`, `filename`) e habilitam `"Tratar RPL"`; arquivos inválidos retornam HTTP `400`/`422` com `errors[]` exibidos em modal e mantêm `"Tratar RPL"` desabilitado.
- **Dependências:** `RPL-RF-0220`, `RPL-RN-0180`, `RPL-RNF-0150`
- **Referências no código-fonte:** `backend/internal/api/handlers.go` (`handleValidateRPL`, `validateRPLContent`), `frontend/src/pages/CindactaPage.tsx`
- **Casos de teste associados:** `RPL-CT-0200`, `RPL-CT-0210`, `RPL-CT-0220`, `RPL-CT-0230`
- **Observações:** Ver divergência `DIV-02` sobre reprocessamento direto em `/process`.

#### RPL-RF-0210 — Identificação obrigatória do Nome do RPL antes do tratamento
- **Especificação:** O sistema deverá exigir, via modal aberto ao clicar em `"Tratar RPL"`, o preenchimento obrigatório do campo `"Nome do RPL"` (1 a 8 caracteres alfanuméricos `A-Z`/`0-9`, sem espaços ou caracteres especiais, normalizado em maiúsculas) e validá-lo tanto no frontend quanto no backend (`POST /api/v1/cindactas/{fir}/process`), exibindo-o no cabeçalho do resultado e do Dashboard.
- **Módulo associado:** Frontend (`CindactaPage`, `ResultPanel`, `DashboardPage`) / Backend (`api`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Nomes vazios, com espaço, hífen ou mais de 8 caracteres são impedidos na UI e rejeitados com HTTP `400` pela API; `rpl315` é normalizado para `RPL315`.
- **Dependências:** `RPL-RF-0200`, `RPL-RN-0140`
- **Referências no código-fonte:** `frontend/src/pages/CindactaPage.tsx` (`handleRPLNameInput`, `handleConfirmProcess`), `backend/internal/api/handlers.go` (`rplNameRe`, `handleProcessRPL`)
- **Casos de teste associados:** `RPL-CT-0240`

#### RPL-RF-0220 — Parsing de cabeçalho e blocos de 4 linhas do arquivo RPL-RVSM
- **Especificação:** O sistema deverá analisar arquivos RPL-RVSM com terminadores `\r\n`, `\r` ou `\n`, extrair FIR e data do cabeçalho, preservar as 3 primeiras linhas seguidas do banner `@----!!!!!!!----CORRIGIDO AUTOMATICAMENTE----!!!!!!!----` e converter cada bloco de 4 linhas iniciado por `#` em estrutura `domain.Plan` (extraindo `Callsign`, `Operator`, `DaysOfWeek`, `ValidFrom`, `ValidTo`, `AircraftType`, `EOBT`, `ADEP`, `ADES`, `Speed`, `Level`, `Route`, `PBN` e `EET`, preservando `Line2Original` e removendo parênteses na linha 2).
- **Módulo associado:** Backend (`parser`, `domain`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Blocos de 10 tokens (validade final aberta) e 11+ tokens (validade final preenchida) extraem `AircraftType`, `ADEP` e `EOBT` sem deslocamento de colunas; `FIR` divergente gera `FIRMismatchError`.
- **Dependências:** `RPL-RI-0110`
- **Referências no código-fonte:** `backend/internal/parser/parser.go`, `backend/internal/domain/plan.go`
- **Casos de teste associados:** `RPL-CT-0220`, `RPL-CT-0300`, `RPL-CT-0310`

#### RPL-RF-0230 — Pré-tratamento comum obrigatório dos planos de voo
- **Especificação:** O sistema deverá executar, antes das regras regionais de qualquer CINDACTA, o pré-tratamento comum composto por: normalização de códigos `PBN/`, conversão de altitude `A` para nível de voo `F` em rotas contendo `REA` e remoção de tokens `DCT` quando a rota possuir 3 ou mais tokens.
- **Módulo associado:** Backend (`engine`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Planos com `PBN/A1S1S2` são normalizados para `PBN/A1S2`; rotas com `REA` convertem `A`→`F` sem falha de índice; rotas com 3+ tokens têm todos os `DCT` removidos antes das regras regionais.
- **Dependências:** `RPL-RF-0220`, `RPL-RN-0120`, `RPL-RN-0130`
- **Referências no código-fonte:** `backend/internal/engine/preprocessor.go` (`Preprocess`, `normalizePBN`, `convertAltitudeToFL`)
- **Casos de teste associados:** `RPL-CT-0320`

#### RPL-RF-0240 — Motor declarativo único de regras de exclusão e múltiplas modificações
- **Especificação:** O sistema deverá executar, a partir de arquivos externos `backend/config/cindactas/{fir}/rules.json` carregados pelo `JSONRuleProvider`, a avaliação de regras de exclusão (primeira regra atendida remove o plano) e de todas as regras de modificação ativas (permitindo múltiplas modificações cumulativas no mesmo plano), suportando condições e ações genéricas sobre qualquer campo do plano (`callsign`, `operator`, `adep`, `ades`, `aircraft`, `eobt`, `days`, `valid_from`, `valid_to`, `speed`, `level`, `rmk`, `route`, `eet`, `pbn`, `line0`–`line3`).
- **Módulo associado:** Backend (`engine`, `rules`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Nenhuma regra regional está hardcoded em Go; o motor aplica todas as regras ativas do `rules.json` da FIR na ordem definida, contabilizando `TotalRemoved`, `TotalModifiedPlans` e `TotalModifications`.
- **Dependências:** `RPL-RF-0230`, `RPL-RN-0100`, `RPL-RN-0170`, `RPL-RNF-0100`, `RPL-RNF-0120`
- **Referências no código-fonte:** `backend/internal/engine/processor.go`, `backend/internal/rules/schema.go`, `backend/internal/rules/evaluator.go`, `backend/internal/rules/actions.go`, `backend/internal/rules/json_provider.go`, `backend/config/cindactas/{sbbs,sbcw,sbre,sbaz}/rules.json`
- **Casos de teste associados:** `RPL-CT-0300`, `RPL-CT-0310`, `RPL-CT-0330`

#### RPL-RF-0250 — Geração padronizada dos 4 arquivos de saída e resumo operacional
- **Especificação:** O sistema deverá gerar ao final do processamento exatamente os 4 arquivos textuais padronizados (`<base>_CORRIGIDO.txt`, `<base>_REMOVIDOS.txt`, `<base>_ESTATISTICA.txt` e `<base>_DETALHADO.txt`) e o resumo operacional (`InfoSummary`), garantindo que a quantidade de blocos `#` em `_CORRIGIDO.txt` equivalha a `TotalResulting`, em `_REMOVIDOS.txt` equivalha a `TotalRemoved`, e que os indicativos finais do `_DETALHADO.txt` somem `TotalResulting`.
- **Módulo associado:** Backend (`engine`, `parser`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Os 4 arquivos respeitam integralmente o formato aceito pelo SAGITARIO e os invariantes de contagem; a serialização `FormatPlan` não muta o plano em memória.
- **Dependências:** `RPL-RF-0240`, `RPL-RI-0110`
- **Referências no código-fonte:** `backend/internal/engine/reports.go`, `backend/internal/parser/serializer.go`
- **Casos de teste associados:** `RPL-CT-0300`, `RPL-CT-0310`

#### RPL-RF-0260 — Download dos 4 arquivos e prévia de regras na tela de resultado
- **Especificação:** O sistema deverá apresentar na tela de resultado os 5 indicadores numéricos do tratamento, 4 cartões individuais de download (`GET /api/v1/jobs/{jobId}/files/{kind}`, destacando `_CORRIGIDO.txt` como arquivo principal), um painel expansível com a prévia das regras acionadas e botões para abrir o Dashboard Analítico ou processar outro arquivo.
- **Módulo associado:** Frontend (`ResultPanel`) / Backend (`api`, `storage`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Cada botão baixa o arquivo correspondente com `Content-Disposition: attachment` e nome original sanitizado + sufixo; job expirado ou inválido retorna HTTP `404`.
- **Dependências:** `RPL-RF-0250`, `RPL-RF-0800`
- **Referências no código-fonte:** `frontend/src/components/ResultPanel.tsx`, `backend/internal/api/handlers.go` (`handleDownloadJobFile`)
- **Casos de teste associados:** `RPL-CT-0300`, `RPL-CT-0900`

#### RPL-RF-0270 — Envio de relatórios de erro pela interface (`error-report`)
- **Especificação:** Funcionalidade legada que permitia o envio de arquivos/relatos de erro via `POST /api/v1/cindactas/{fir}/error-report` e página `ErrorReportPage`. Removida integralmente do backend e do frontend por decisão explícita do responsável pelo projeto.
- **Módulo associado:** Backend (`api`, `storage`) / Frontend
- **Prioridade:** Baixa
- **Origem:** Explícito
- **Estado de implementação:** Descontinuado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Não identificada (removida antes do commit `e7c8c81`)
- **Revisão:** 1
- **Critérios de aceitação:** Não existe botão `"Envio de ERROS"` na interface; requisições a `POST /api/v1/cindactas/{fir}/error-report` retornam HTTP `404`.
- **Dependências:** Nenhuma
- **Referências no código-fonte:** `backend/internal/api/router.go`, `backend/internal/api/handlers_test.go` (`TestAPIProcessRPLNameDownloadAndAerodromesReplace`)
- **Casos de teste associados:** `RPL-CT-0340`
- **Observações:** Mantido registrado conforme regra obrigatória de preservação de requisitos descontinuados.

---

### Faixa 0300 — Consulta Dinâmica de Planos Lidos

#### RPL-RF-0300 — Listagem paginada de planos lidos com bolinhas de status
- **Especificação:** O sistema deverá exibir abaixo dos downloads na tela de resultado a lista de todos os planos lidos do arquivo na ordem original, apresentando inicialmente uma bolinha colorida de status (verde: sem alterações; âmbar: modificado; vermelho: excluído), `CALLSIGN`, `ADEP` e `ADES`, com paginação configurável (50, 100 ou 200 itens por página) e reset automático ao processar novo arquivo.
- **Módulo associado:** Frontend (`PlansListPanel`) / Backend (`analytics`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Total listado corresponde a `TotalRead`; chips de legenda exibem contagem exata por status; paginação navega entre primeira, anterior, próxima e última página.
- **Dependências:** `RPL-RF-0240`, `RPL-RNF-0140`
- **Referências no código-fonte:** `frontend/src/components/PlansListPanel.tsx`, `backend/internal/analytics/dashboard.go` (`BuildPlanViews`)
- **Casos de teste associados:** `RPL-CT-0400`

#### RPL-RF-0310 — Filtros dinâmicos em tempo real por CALLSIGN, ADEP, ADES e status
- **Especificação:** O sistema deverá disponibilizar campos de filtro em tempo real para `CALLSIGN`, `ADEP` e `ADES` (utilizáveis isoladamente ou combinados simultaneamente, sem distinção de maiúsculas/minúsculas), além de filtro por status, atualizando a listagem e a paginação instantaneamente conforme a digitação.
- **Módulo associado:** Frontend (`PlansListPanel`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Preencher 1, 2 ou 3 campos simultaneamente aplica interseção lógica (AND); botão `"Limpar filtros"` restaura a lista completa e redefine a página para 1.
- **Dependências:** `RPL-RF-0300`
- **Referências no código-fonte:** `frontend/src/components/PlansListPanel.tsx` (`filteredPlans`, `clearFilters`)
- **Casos de teste associados:** `RPL-CT-0410`

#### RPL-RF-0320 — Expansão em acordeão com regra aplicada e comparativo de linhas
- **Especificação:** O sistema deverá expandir o plano clicado na própria tela em modo acordeão (recolhendo automaticamente o item anteriormente aberto), exibindo as 4 linhas completas do plano original e, quando modificado, a(s) regra(s) aplicada(s) com o comparativo lado a lado do plano final (`_CORRIGIDO.txt`) ou, quando excluído, a regra de exclusão responsável.
- **Módulo associado:** Frontend (`PlansListPanel`) / Backend (`analytics`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Apenas um item permanece expandido por vez; planos originais exibem `Line2Original` (antes da limpeza de parênteses); planos modificados exibem todas as regras em `modifiedBy` e bloco `correctedLines`.
- **Dependências:** `RPL-RF-0300`
- **Referências no código-fonte:** `frontend/src/components/PlansListPanel.tsx`, `backend/internal/analytics/dashboard.go` (`BuildPlanViews`)
- **Casos de teste associados:** `RPL-CT-0420`

---

### Faixa 0400 — Dashboard Analítico Operacional

#### RPL-RF-0400 — Acesso ao Dashboard Analítico e KPIs sobre planos resultantes
- **Especificação:** O sistema deverá disponibilizar uma tela dedicada de Dashboard Analítico (`/cindacta/{fir}/dashboard`), acessível somente após o tratamento de um arquivo na FIR, exibindo indicadores agregados calculados exclusivamente sobre os planos resultantes (corrigidos): planos resultantes, voos previstos no ciclo, operadores distintos, ADEPs distintos, ADESs distintos, pares ADEP/ADES e tipos de aeronave.
- **Módulo associado:** Frontend (`DashboardPage`, `App`) / Backend (`analytics`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Planos removidos não entram em nenhuma métrica do Dashboard; acesso direto sem processamento ativo na FIR redireciona para `/cindacta/{fir}`; botão `"← Voltar ao Resultado"` retorna sem perder o resultado.
- **Dependências:** `RPL-RF-0240`, `RPL-RN-0160`
- **Referências no código-fonte:** `frontend/src/pages/DashboardPage.tsx`, `frontend/src/App.tsx`, `backend/internal/analytics/dashboard.go` (`BuildDashboardSnapshot`)
- **Casos de teste associados:** `RPL-CT-0500`
- **Observações:** Ver divergência `DIV-06` (recarregamento `F5` limpa estado em memória).

#### RPL-RF-0410 — Gráfico cronológico de voos previstos por data real do ciclo
- **Especificação:** O sistema deverá identificar a data inicial de validade do RPL (priorizando a data do cabeçalho `RPL RVSM <FIR> - DD/MM/AA` e usando a menor data inicial de validade dos planos resultantes como fallback) e apresentar um gráfico de barras dos 7 dias do ciclo em ordem cronológica crescente (ex.: `Qui 26/11` a `Qua 02/12`), contabilizando os voos previstos para cada data respeitando frequência semanal (`1..7`) e janela de validade (`ValidFrom`..`ValidTo`).
- **Módulo associado:** Backend (`analytics`) / Frontend (`DashboardPage`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Eixo X exibe dia da semana + `DD/MM` em ordem crescente; soma dos 7 dias equivale exatamente a `TotalWeeklyFlights`; clicar em uma barra seleciona o dia correspondente no gráfico horário.
- **Dependências:** `RPL-RF-0400`, `RPL-RN-0160`
- **Referências no código-fonte:** `backend/internal/analytics/dashboard.go` (`resolveCycleStartDate`, `BuildDashboardSnapshot`), `frontend/src/pages/DashboardPage.tsx` (`ChronologicalDaysChart`)
- **Casos de teste associados:** `RPL-CT-0510`

#### RPL-RF-0420 — Gráfico navegável dia a dia de distribuição horária EOBT (00h–23h UTC)
- **Especificação:** O sistema deverá calcular e retornar a distribuição horária de EOBT (`00h` a `23h` UTC) separadamente para cada uma das 7 datas do ciclo e exibi-la no Dashboard um dia por vez, iniciando pelo primeiro dia do ciclo, com título contendo dia da semana e data completa (`Quinta-feira, DD/MM/AAAA`), destaque visual do horário de pico e botões de navegação `<` (dia anterior) e `>` (próximo dia).
- **Módulo associado:** Backend (`analytics`) / Frontend (`DashboardPage`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Para cada dia, a soma das 24 barras horárias equivale exatamente ao total de voos daquele dia; botões `<` e `>` respeitam limites `(1/7)` e `(7/7)`.
- **Dependências:** `RPL-RF-0410`, `RPL-RN-0160`
- **Referências no código-fonte:** `backend/internal/analytics/dashboard.go`, `frontend/src/pages/DashboardPage.tsx` (`DailyHourlyEOBTChart`)
- **Casos de teste associados:** `RPL-CT-0510`

#### RPL-RF-0430 — Rankings analíticos por Operador, ADEP, ADES, Par e Aeronave
- **Especificação:** O sistema deverá apresentar gráficos de barras horizontais ranqueados em ordem decrescente de quantidade (com percentual sobre os planos resultantes) para Operadores (com tradução de prefixos ICAO conhecidos), ADEP, ADES, Pares `ADEP → ADES` e Tipos de Aeronave, oferecendo busca local e seletor de exibição (`Top 10`, `Top 20`, `Top 50`, `Todos`) quando aplicável.
- **Módulo associado:** Backend (`analytics`) / Frontend (`DashboardPage`)
- **Prioridade:** Média
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Os 5 rankings são renderizados em SVG/HTML sem CDNs externas e refletem apenas planos resultantes.
- **Dependências:** `RPL-RF-0400`
- **Referências no código-fonte:** `backend/internal/analytics/dashboard.go` (`knownOperators`, `mapToSortedItems`), `frontend/src/pages/DashboardPage.tsx` (`RankingChartCard`)
- **Casos de teste associados:** `RPL-CT-0520`

---

### Faixa 0500 — Gestão de Aeródromos (BDS)

#### RPL-RF-0500 — Consulta de status e download do arquivo `aerodromos.txt` por FIR
- **Especificação:** O sistema deverá disponibilizar em todos os 4 CINDACTAs um card lateral vertical dedicado ao arquivo `aerodromos.txt` (BDS), consultando `GET /api/v1/cindactas/{fir}/aerodromes` para exibir status (`Configurado (N aeródromos)` ou `Não configurado`), data/hora da última atualização e botão de download do arquivo vigente (`GET /api/v1/cindactas/{fir}/aerodromes/download`).
- **Módulo associado:** Backend (`api`, `rules`) / Frontend (`CindactaPage`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** FIR sem arquivo retorna `configured: false` na consulta e HTTP `404` no download; FIR com arquivo retorna o conteúdo `.txt` como anexo `aerodromos_<fir>.txt`.
- **Dependências:** `RPL-RN-0110`
- **Referências no código-fonte:** `backend/internal/api/handlers.go` (`handleGetAerodromes`, `handleDownloadAerodromes`), `backend/internal/rules/aerodromes.go`, `frontend/src/pages/CindactaPage.tsx`
- **Casos de teste associados:** `RPL-CT-0600`

#### RPL-RF-0510 — Upload e substituição atômica de `aerodromos.txt` com hot-reload
- **Especificação:** O sistema deverá permitir o upload/substituição de `aerodromos.txt` (`POST /api/v1/cindactas/{fir}/aerodromes`) em qualquer um dos 4 CINDACTAs, validando extensão `.txt` e formato ICAO de 4 caracteres alfanuméricos por linha, gravando o arquivo normalizado de forma atômica no disco e atualizando imediatamente a lista em memória (hot-reload) sem reiniciar o container.
- **Módulo associado:** Backend (`api`, `rules`) / Frontend (`CindactaPage`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Novo arquivo passa a valer no processamento imediatamente subsequente (inclusive em FIRs que antes não tinham arquivo, como SBCW e SBAZ); códigos inválidos retornam HTTP `422` preservando o arquivo anterior intacto.
- **Dependências:** `RPL-RF-0500`, `RPL-RN-0110`, `RPL-RN-0190`, `RPL-RNF-0120`, `RPL-RNF-0130`
- **Referências no código-fonte:** `backend/internal/rules/aerodromes.go` (`Replace`, `parseAerodromes`), `backend/internal/api/handlers.go` (`handleReplaceAerodromes`), `frontend/src/pages/CindactaPage.tsx` (`handleAeroSubmit`)
- **Casos de teste associados:** `RPL-CT-0610`, `RPL-CT-0620`
- **Observações:** Ver divergência `DIV-04` quanto à ausência de autenticação neste endpoint de escrita.

---

### Faixa 0600 — Consulta de Regras e Simulação (Dry-Run)

#### RPL-RF-0600 — Tela isolada de consulta didática de regras ativas por CINDACTA
- **Especificação:** O sistema deverá disponibilizar o botão `"Regras"` (sem ícone de cadeado) na barra superior de cada CINDACTA, abrindo uma tela isolada (`/cindacta/{fir}/rules`) alimentada por `GET /api/v1/cindactas/{fir}/rules`, com botão fixo `"← Voltar ao Tratamento"` e renderização didática em português operacional (etiqueta de tipo Exclusão em vermelho / Modificação em âmbar, ordem, descrição e blocos `SE (Condições) → ENTÃO (Ação)`), sem jamais exibir JSON bruto, incluindo a regra automática de `aerodromos.txt` quando ativa.
- **Módulo associado:** Backend (`api`, `rules`) / Frontend (`Layout`, `CindactaPage`, `RulesPage`, `ruleTranslator`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `1e2f5b2` (v4.0)
- **Revisão:** 1
- **Critérios de aceitação:** Todas as regras do `rules.json` da FIR são traduzidas em português natural legível; ausência de arquivo tratado na sessão não gera erro; voltar ao tratamento preserva eventual resultado ativo na sessão.
- **Dependências:** `RPL-RF-0240`, `RPL-RF-0500`
- **Referências no código-fonte:** `backend/internal/api/handlers.go` (`handleGetRules`), `backend/internal/rules/json_provider.go` (`GetRuleFile`), `frontend/src/pages/RulesPage.tsx`, `frontend/src/utils/ruleTranslator.ts`, `frontend/src/components/Layout.tsx`
- **Casos de teste associados:** `RPL-CT-0700`

#### RPL-RF-0610 — Exibição de impacto no RPL da sessão e modal de CALLSIGNs afetados
- **Especificação:** O sistema deverá aceitar o parâmetro opcional `?jobId=...` em `GET /api/v1/cindactas/{fir}/rules`, retornando para cada regra (inclusive `<FIR>-EXC-ADEP`) a quantidade de planos afetados e a lista ordenada de `CALLSIGN`s afetados naquele processamento; na interface, deverá exibir uma pílula de impacto clicável em cada card que abre modal com rolagem e filtro rápido por `CALLSIGN`.
- **Módulo associado:** Backend (`api`, `storage`) / Frontend (`RulesPage`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `1e2f5b2` (v4.0)
- **Revisão:** 1
- **Critérios de aceitação:** `jobId` válido da mesma FIR retorna `jobMatched: true` e exibe pílula clicável nos cards com `count > 0`; `jobId` ausente, expirado ou de outra FIR retorna HTTP `200` com `jobMatched: false` sem erro.
- **Dependências:** `RPL-RF-0600`, `RPL-RF-0800`
- **Referências no código-fonte:** `backend/internal/storage/filesystem.go` (`RuleImpact`, `buildRuleImpacts`, `LoadJobMeta`), `backend/internal/api/handlers.go` (`handleGetRules`), `frontend/src/pages/RulesPage.tsx`
- **Casos de teste associados:** `RPL-CT-0710`

#### RPL-RF-0620 — Busca textual e filtros rápidos na tela de Consulta de Regras
- **Especificação:** O sistema deverá fornecer na tela de Consulta de Regras um campo de busca textual (pesquisando por fixo, aerovia, ADEP, ADES, código ou descrição traduzida) e botões de filtro rápido (`Todas`, `Exclusão`, `Modificação`, além de `Com impacto no RPL` quando houver job ativo).
- **Módulo associado:** Frontend (`RulesPage`, `ruleTranslator`)
- **Prioridade:** Média
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `1e2f5b2` (v4.0)
- **Revisão:** 1
- **Critérios de aceitação:** A digitação filtra os cards instantaneamente combinando com o filtro de tipo selecionado; contagem nos botões reflete os totais da FIR.
- **Dependências:** `RPL-RF-0600`
- **Referências no código-fonte:** `frontend/src/pages/RulesPage.tsx`, `frontend/src/utils/ruleTranslator.ts` (`searchIndex`)
- **Casos de teste associados:** `RPL-CT-0720`

#### RPL-RF-0630 — Simulação dry-run de regra candidata no motor (`SimulateRule`)
- **Especificação:** O sistema deverá fornecer no backend a função `engine.SimulateRule(plans, candidateRule)` capaz de compilar e avaliar uma regra avulsa (exclusão ou modificação) contra uma lista de planos em cópias profundas pré-processadas, retornando `TotalEvaluated`, `AffectedCount` e lista de impactos (`Before`/`After`) sem alterar os planos originais.
- **Módulo associado:** Backend (`engine`, `domain`, `rules`)
- **Prioridade:** Média
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Planos originais permanecem bit a bit inalterados após a simulação; resultados de simulação coincidem com o impacto real após `Preprocess`; regra candidata inválida retorna erro descritivo.
- **Dependências:** `RPL-RF-0230`, `RPL-RF-0240`
- **Referências no código-fonte:** `backend/internal/engine/simulator.go`, `backend/internal/domain/plan.go` (`Clone`), `backend/internal/engine/simulator_test.go`
- **Casos de teste associados:** `RPL-CT-0730`
- **Observações:** Ainda sem endpoint HTTP ou UI associada (ver `DIV-09` e `RPL-RF-0640`).

#### RPL-RF-0640 — Gestão de regras pela interface gráfica com autenticação
- **Especificação:** O sistema deverá permitir futuramente a criação, edição, ativação/desativação, simulação prévia de impacto e exclusão de regras de exclusão e modificação por FIR diretamente pela interface web, mediante autenticação; no estado atual, exibe o botão `"Gerenciar Regras"` com ícone de cadeado SVG local no canto superior direito da tela de Consulta de Regras que abre um modal informativo de funcionalidade em implementação.
- **Módulo associado:** Frontend (`RulesPage`) / Backend (planejado)
- **Prioridade:** Média
- **Origem:** Explícito
- **Estado de implementação:** Não implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Planejado (placeholder visual no commit `1e2f5b2` / v4.0)
- **Revisão:** 1
- **Critérios de aceitação:** *(Estado atual)* Botão `"Gerenciar Regras"` com ícone SVG local abre modal informando implementação futura e futura autenticação. *(Critério alvo)* CRUD completo autenticado com dry-run obrigatório e persistência segura em `rules.json`.
- **Dependências:** `RPL-RF-0600`, `RPL-RF-0630`
- **Referências no código-fonte:** `frontend/src/pages/RulesPage.tsx` (`showManageModal`, `LockIcon`)
- **Casos de teste associados:** `RPL-CT-0720`

---

### Faixa 0700 — Wiki Operacional Dinâmica

#### RPL-RF-0700 — Leitura em tempo real de `wiki.md` e renderização Markdown local
- **Especificação:** O sistema deverá externalizar o procedimento operacional em `wiki.md` (dentro do volume de configuração persistente), disponibilizá-lo em tempo real via `GET /api/v1/wiki` (`{content, updatedAt}`) sem exigir reinício do container após edição no disco, e renderizá-lo na página `/wiki` por meio de um parser Markdown local em TypeScript (suportando títulos, listas numeradas/marcadas, negrito, itálico, código inline/blocos, links e callouts), sem controles de checklist (`"A fazer"` / `"Feito!"`).
- **Módulo associado:** Backend (`api`, `rules`) / Frontend (`WikiPage`, `markdownRenderer`)
- **Prioridade:** Média
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `c78568d` (v4.1)
- **Revisão:** 1
- **Critérios de aceitação:** Conteúdo padrão contempla próximo nome da sequência SAGITARIO, download obrigatório apenas do `_CORRIGIDO.txt` e montagem automática gráfica na PLJ (sem XTerm/`/mnt`); editar `wiki.md` no disco reflete imediatamente ao recarregar `/wiki`; não há botões de checklist.
- **Dependências:** `RPL-RF-0810`, `RPL-RNF-0110`
- **Referências no código-fonte:** `backend/config/cindactas/wiki.md`, `backend/internal/api/handlers.go` (`handleGetWiki`), `frontend/src/pages/WikiPage.tsx`, `frontend/src/utils/markdownRenderer.tsx`
- **Casos de teste associados:** `RPL-CT-0800`
- **Observações:** Ver divergência `DIV-07` sobre texto residual no card da `HomePage.tsx`.

---

### Faixa 0800 — Armazenamento, Seed e Evoluções Planejadas

#### RPL-RF-0800 — Armazenamento separado (temporário com limpeza 2h + persistente `_DETALHADO`)
- **Especificação:** O sistema deverá gravar os 4 arquivos gerados e `meta.json` em diretório temporário configurável via `TEMP_JOBS_DIR` (padrão `/tmp/rpl-jobs`) com goroutine periódica de limpeza automática removendo jobs com mais de 2 horas, e persistir exclusivamente o arquivo `*_DETALHADO.txt` em diretório configurável via `DETALHADOS_DIR` (padrão `/opt/app/detalhados`), organizado automaticamente em subpastas por FIR (`SBBS/`, `SBCW/`, `SBRE/`, `SBAZ/`).
- **Módulo associado:** Backend (`storage`, `cmd/server`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `1e2f5b2` (v4.0)
- **Revisão:** 1
- **Critérios de aceitação:** Apenas `*_DETALHADO.txt` é gravado em `<DETALHADOS_DIR>/<FIR>/`; jobs com `CreatedAt` anterior a 2h são removidos do diretório temporário sem afetar os arquivos persistentes em `DETALHADOS_DIR`.
- **Dependências:** `RPL-RF-0250`, `RPL-RI-0140`
- **Referências no código-fonte:** `backend/internal/storage/filesystem.go`, `backend/cmd/server/main.go`
- **Casos de teste associados:** `RPL-CT-0900`
- **Observações:** Ver divergência `DIV-03` quanto à sobrescrita de `_DETALHADO.txt` quando o mesmo nome de arquivo é reprocessado.

#### RPL-RF-0810 — Seed automático não-destrutivo de configuração na inicialização
- **Especificação:** O sistema deverá embarcar na imagem Docker do backend os arquivos padrão de configuração (`rules.json`, `aerodromos.txt` e `wiki.md`) em `DEFAULT_CONFIG_DIR` (padrão `/opt/app/default-config`) e, na inicialização do servidor Go, copiar automaticamente para `CONFIG_DIR` (padrão `/opt/app/config/cindactas`) apenas os arquivos que ainda não existam no volume montado, sem nunca sobrescrever arquivos já existentes.
- **Módulo associado:** Backend (`rules`, `cmd/server`, `Dockerfile`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `1e2f5b2` (v4.0) / `c78568d` (inclusão de `wiki.md` na v4.1)
- **Revisão:** 1
- **Critérios de aceitação:** Volume vazio recebe todos os arquivos padrão na 1ª subida; arquivos previamente alterados no volume montado permanecem inalterados entre reinícios e atualizações de versão.
- **Dependências:** `RPL-RNF-0130`, `RPL-RI-0140`
- **Referências no código-fonte:** `backend/internal/rules/seed.go` (`SeedConfigDir`, `copyFileExclusive`), `backend/cmd/server/main.go`, `backend/Dockerfile`
- **Casos de teste associados:** `RPL-CT-0910`

#### RPL-RF-0820 — Histórico e comparação semanal entre ciclos pelo Nome do RPL
- **Especificação:** O sistema deverá permitir futuramente o armazenamento histórico dos snapshots analíticos e processamentos indexados pelo `Nome do RPL` (ex.: `RPL315` vs. `RPL314`), possibilitando comparar evolução de volume de voos, picos horários, operadores e rotas entre semanas.
- **Módulo associado:** Backend (`domain/analytics` preparado com `SchemaVersion: "1.1"` e `RPLName`) / Frontend (planejado)
- **Prioridade:** Baixa
- **Origem:** Explícito
- **Estado de implementação:** Não implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Planejado (roadmap registrado na apresentação e em `DashboardSnapshot`)
- **Revisão:** 1
- **Critérios de aceitação:** *(Critério alvo futuro)* Persistência estruturada de snapshots por FIR + `RPLName` e tela de comparação entre dois ciclos selecionados.
- **Dependências:** `RPL-RF-0210`, `RPL-RF-0400`
- **Referências no código-fonte:** `backend/internal/domain/analytics.go` (`DashboardSnapshot`), `docs/apresentacao.html` (Slide 6)
- **Casos de teste associados:** Verificação documental / roadmap (sem caso de teste executável até implementação; rastreado na matriz).

---

## 9. Requisitos Não Funcionais

#### RPL-RNF-0100 — Paridade de resultados com variação zero após migração para `rules.json`
- **Especificação:** O motor declarativo baseado em `rules.json` deverá produzir resultados com variação zero em todas as contagens (`TotalRead`, `TotalRemoved`, `TotalModifiedPlans`, `TotalModifications`, `TotalResulting`) e igualdade criptográfica (SHA-256 byte a byte) nos 4 arquivos de saída e resumo `Info` em comparação ao baseline validado dos 4 arquivos reais do CGNA.
- **Módulo associado:** Backend (`engine`, `rules`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Hashes SHA-256 dos 4 arquivos de saída e contagens batem integralmente com o baseline nos 4 regionais (`SBBS`, `SBCW`, `SBRE`, `SBAZ`).
- **Dependências:** `RPL-RF-0240`, `RPL-RF-0250`
- **Referências no código-fonte:** `backend/internal/engine/parity_test.go`
- **Casos de teste associados:** `RPL-CT-0300`, `RPL-CT-0310`

#### RPL-RNF-0110 — Operação 100% offline em ambiente INTRAER
- **Especificação:** O sistema deverá operar integralmente sem acesso à internet em produção (`gort`), sem dependências de CDNs externas (fontes, ícones, favicon ou bibliotecas JS/CSS), utilizando empacotamento offline via `scripts/export-prod.sh` (`docker save ... | gzip`) e carga local via `docker load`.
- **Módulo associado:** Frontend / Infraestrutura (`Dockerfile`, `scripts/`, `tratarpl.yml`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `1e2f5b2` (v4.0)
- **Revisão:** 1
- **Critérios de aceitação:** Nenhuma requisição externa a CDNs é disparada pelo navegador; `tratarpl.yml` não contém diretiva `build:`; pacote `.tar.gz` contém tags `:<versao>` e `:latest` de ambas as imagens.
- **Dependências:** `RPL-RI-0130`
- **Referências no código-fonte:** `tratarpl.yml`, `scripts/export-prod.sh`, `scripts/atualizar-rpl.sh`, `frontend/public/favicon.svg`, `frontend/src/utils/markdownRenderer.tsx`
- **Casos de teste associados:** `RPL-CT-0920`, `RPL-CT-0930`

#### RPL-RNF-0120 — Segurança concorrente em memória (`sync.RWMutex`)
- **Especificação:** O sistema deverá proteger leituras e recargas concorrentes em memória tanto de `JSONRuleProvider` (`rules.json`) quanto de `AerodromeStore` (`aerodromos.txt`) por meio de `sync.RWMutex`, evitando condições de corrida durante hot-reload.
- **Módulo associado:** Backend (`rules`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Leituras simultâneas e chamadas concorrentes a `Reload`/`Replace` executam sem panic ou corrupção de mapas.
- **Dependências:** `RPL-RF-0240`, `RPL-RF-0510`
- **Referências no código-fonte:** `backend/internal/rules/json_provider.go`, `backend/internal/rules/aerodromes.go`, `backend/internal/rules/declarative_test.go`
- **Casos de teste associados:** `RPL-CT-0730`

#### RPL-RNF-0130 — Escrita atômica e proteção contra corrupção de arquivos de configuração
- **Especificação:** A substituição de `aerodromos.txt` deverá ocorrer via arquivo temporário + `os.Rename` no mesmo diretório após validação completa, e o seed automático deverá utilizar abertura exclusiva (`O_CREATE|O_EXCL|O_WRONLY`) para impedir sobrescrita acidental ou leitura parcial.
- **Módulo associado:** Backend (`rules`)
- **Prioridade:** Alta
- **Origem:** Derivado
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` / `1e2f5b2`
- **Revisão:** 1
- **Critérios de aceitação:** Falha na validação de `aerodromos.txt` não altera o arquivo em disco; seed nunca trunca arquivo existente.
- **Dependências:** `RPL-RF-0510`, `RPL-RF-0810`
- **Referências no código-fonte:** `backend/internal/rules/aerodromes.go` (`Replace`), `backend/internal/rules/seed.go` (`copyFileExclusive`)
- **Casos de teste associados:** `RPL-CT-0620`, `RPL-CT-0910`

#### RPL-RNF-0140 — Usabilidade e responsividade para arquivos extensos (> 5.000 planos)
- **Especificação:** A tela de planos lidos deverá manter a interface responsiva para arquivos com mais de 5.000 planos (como `SBBS`, com 5.419 planos) mediante paginação client-side (50, 100 ou 200 itens por página) e filtragem memoizada, sem renderizar simultaneamente todos os nós DOM.
- **Módulo associado:** Frontend (`PlansListPanel`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Ao processar arquivo com 5.000+ planos, apenas o tamanho de página selecionado é renderizado no DOM e a digitação nos filtros mantém resposta fluida.
- **Dependências:** `RPL-RF-0300`, `RPL-RF-0310`
- **Referências no código-fonte:** `frontend/src/components/PlansListPanel.tsx`
- **Casos de teste associados:** `RPL-CT-0400`, `RPL-CT-0410`

#### RPL-RNF-0150 — Limite de tamanho de upload e validação de integridade de entrada
- **Especificação:** O backend deverá limitar o corpo de requisições multipart a `25 MiB` (`maxUploadBytes`), o proxy Nginx deverá aceitar até `30m` (`client_max_body_size`), e somente arquivos `.txt` com conteúdo UTF-8 válido sem bytes nulos deverão ser aceitos na validação RPL.
- **Módulo associado:** Backend (`api`) / Frontend (`nginx.conf`)
- **Prioridade:** Média
- **Origem:** Inferido
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Uploads acima de `25 MiB` são recusados pela API com HTTP `400`; arquivos binários ou não-`.txt` são rejeitados com mensagem clara.
- **Dependências:** `RPL-RF-0200`
- **Referências no código-fonte:** `backend/internal/api/handlers.go` (`maxUploadBytes`, `readUploadedTxt`, `validateRPLContent`), `frontend/nginx.conf`
- **Casos de teste associados:** `RPL-CT-0210`, `RPL-CT-0920`

#### RPL-RNF-0160 — Isolamento de rede e compatibilidade de Compose em produção
- **Especificação:** O ambiente de produção (`tratarpl.yml`) deverá ser compatível com Docker Compose v3.3, isolar o backend (`rpl_backend`) exclusivamente na rede interna `rpl-internal` (sem expor porta diretamente no host), conectar o frontend (`rpl_frontend`) à rede externa `rdecntrs-gort` com `VIRTUAL_HOST=rpl.tiop.cindacta3.intraer` e manter separação clara em relação ao `docker-compose.yml` local.
- **Módulo associado:** Infraestrutura (`tratarpl.yml`, `docker-compose.yml`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `1e2f5b2` / `4107e80` (v4.0)
- **Revisão:** 1
- **Critérios de aceitação:** `tratarpl.yml` valida sintaticamente, não contém `build:` nem portas publicadas no backend, e utiliza tags `:latest`.
- **Dependências:** `RPL-RI-0120`, `RPL-RI-0130`
- **Referências no código-fonte:** `tratarpl.yml`, `docker-compose.yml`
- **Casos de teste associados:** `RPL-CT-0930`
- **Observações:** Ver divergência `DIV-10` sobre avisos de depreciação de Compose v1 vs. v2.

#### RPL-RNF-0170 — Verificação de saúde e atualização segura sem conflito no servidor
- **Especificação:** O backend deverá expor endpoint leve de saúde (`GET /api/v1/health` retornando `{"status":"ok"}`) e o script `scripts/atualizar-rpl.sh` deverá executar com `set -euo pipefail`, detectar `docker compose` (v2) ou `docker-compose` (v1), remover containers conflitantes (incluindo legados) com `VIRTUAL_HOST=rpl.tiop.cindacta3.intraer` antes de subir a nova versão e excluir o pacote `.tar.gz` somente após sucesso integral.
- **Módulo associado:** Backend (`api`) / Operação (`scripts/atualizar-rpl.sh`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `1e2f5b2` / `4107e80` (v4.0)
- **Revisão:** 1
- **Critérios de aceitação:** `/api/v1/health` responde HTTP `200`; falha em qualquer etapa de `atualizar-rpl.sh` interrompe a execução sem apagar o `.tar.gz`.
- **Dependências:** `RPL-RNF-0110`, `RPL-RNF-0160`
- **Referências no código-fonte:** `backend/internal/api/handlers.go` (`handleHealth`), `scripts/atualizar-rpl.sh`
- **Casos de teste associados:** `RPL-CT-0930`

#### RPL-RNF-0180 — Identidade visual institucional DECEA e terminologia padronizada
- **Especificação:** A interface deverá exibir a logo oficial local `/DECEA.png` na barra superior, favicon SVG local de avião preto (`/favicon.svg`), plano de fundo de carta aeronáutica (`/chart-bg.jpg`), mapas oficiais das 4 FIRs consistentes entre tela inicial e páginas individuais (`/firs/{fir}.png`) e utilizar a terminologia `"Ferramenta única"` (evitando o termo `"motor"` na interface voltada ao usuário).
- **Módulo associado:** Frontend (`Layout`, `HomePage`, `CindactaPage`, `index.html`, `public/`)
- **Prioridade:** Baixa
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Todos os ativos visuais carregam de `/public` sem erro 404 e sem CDN externa; páginas exibem mapas compatíveis por FIR.
- **Dependências:** `RPL-RNF-0110`
- **Referências no código-fonte:** `frontend/index.html`, `frontend/public/`, `frontend/src/components/Layout.tsx`, `frontend/src/pages/HomePage.tsx`, `frontend/src/pages/CindactaPage.tsx`
- **Casos de teste associados:** `RPL-CT-0100`, `RPL-CT-0920`

---

## 10. Regras de Negócio

#### RPL-RN-0100 — Ordem de precedência e cumulatividade das regras
- **Especificação:** Para cada plano lido, o sistema deverá executar sempre na ordem: (1) pré-tratamento comum; (2) regras de exclusão em ordem sequencial, interrompendo imediatamente na primeira regra atendida (status `R`); (3) para planos não excluídos, todas as regras de modificação ativas em ordem sequencial, permitindo múltiplas modificações cumulativas no mesmo plano (status `M` quando ao menos uma efetivamente alterar o plano).
- **Módulo associado:** Backend (`engine`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Planos excluídos não passam por regras de modificação; um plano que aciona 3 modificações contabiliza `TotalModifiedPlans += 1` e `TotalModifications += 3`.
- **Dependências:** `RPL-RF-0230`, `RPL-RF-0240`
- **Referências no código-fonte:** `backend/internal/engine/processor.go` (`Process`)
- **Casos de teste associados:** `RPL-CT-0330`

#### RPL-RN-0110 — Avaliação unificada de `aerodromos.txt` para todos os 4 CINDACTAs
- **Especificação:** Quando existir arquivo `aerodromos.txt` configurado e não vazio para a FIR, o sistema deverá avaliar primeiro a regra automática `<FIR>-EXC-ADEP` (excluindo qualquer plano cujo `ADEP` não conste na lista); caso o `ADEP` conste na lista, todas as demais regras manuais de exclusão e modificação da FIR continuam sendo avaliadas normalmente. Se não existir `aerodromos.txt` para a FIR, essa etapa é ignorada sem erro.
- **Módulo associado:** Backend (`rules`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Cadastrar `aerodromos.txt` para SBCW ou SBAZ ativa imediatamente `<FIR>-EXC-ADEP` como primeira exclusão sem suprimir regras manuais existentes.
- **Dependências:** `RPL-RF-0510`, `RPL-RN-0100`
- **Referências no código-fonte:** `backend/internal/rules/json_provider.go` (`GetRuleSet`), `backend/internal/rules/registry.go` (`newAerodromeExclusionRule`), `backend/internal/engine/rules_bugs_test.go`
- **Casos de teste associados:** `RPL-CT-0610`

#### RPL-RN-0120 — Normalização de conflitos e duplicatas de PBN
- **Especificação:** No pré-tratamento, para planos com campo `PBN/`, o sistema deverá remover `S1` quando `S2` estiver presente, `C3` quando `C4` estiver presente, `D3` quando `D4` estiver presente, além de eliminar códigos duplicados preservando a ordem original, sem marcar o plano como modificado por regra regional.
- **Módulo associado:** Backend (`engine`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** `PBN/A1B1C3C4D3D4S1S2S2` resulta em `PBN/A1B1C4D4S2` e não altera contagem de modificações regionais nem omite o plano do `_DETALHADO.txt`.
- **Dependências:** `RPL-RF-0230`
- **Referências no código-fonte:** `backend/internal/engine/preprocessor.go` (`normalizePBN`)
- **Casos de teste associados:** `RPL-CT-0320`

#### RPL-RN-0130 — Conversão altitude `A` → `F` com `REA` e remoção de `DCT`
- **Especificação:** No pré-tratamento, caso a rota contenha o token `REA`, o sistema deverá converter indicadores de altitude `A` em nível `F` nos tokens de velocidade/nível (`/.....A...`) e coordenadas (`2................A...`) com checagem segura de limites; em seguida, caso a rota tenha 3 ou mais tokens, deverá remover todas as ocorrências do token `DCT`.
- **Módulo associado:** Backend (`engine`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Rotas com 2 tokens preservam `DCT`; rotas com 3+ tokens removem `DCT` antes das regras regionais; rotas com `REA` não sofrem panic em tokens curtos.
- **Dependências:** `RPL-RF-0230`
- **Referências no código-fonte:** `backend/internal/engine/preprocessor.go` (`Preprocess`, `convertAltitudeToFL`)
- **Casos de teste associados:** `RPL-CT-0320`

#### RPL-RN-0140 — Padrão do Nome do RPL (SAGITARIO)
- **Especificação:** O `Nome do RPL` informado para processamento deverá obedecer à expressão regular `^[A-Za-z0-9]{1,8}$` (obrigatório, sem espaços ou símbolos, máximo de 8 caracteres), sendo normalizado para letras maiúsculas e devendo corresponder operacionalmente ao próximo nome da sequência de RPLs no SAGITARIO.
- **Módulo associado:** Backend (`api`) / Frontend (`CindactaPage`) / Wiki (`wiki.md`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** `rpl315` é aceito e retornado como `RPL315`; entradas com 0 caracteres, 9+ caracteres, espaço ou pontuação são rejeitadas.
- **Dependências:** `RPL-RF-0210`
- **Referências no código-fonte:** `backend/internal/api/handlers.go` (`rplNameRe`), `frontend/src/pages/CindactaPage.tsx` (`rplNamePattern`), `backend/config/cindactas/wiki.md`
- **Casos de teste associados:** `RPL-CT-0240`

#### RPL-RN-0150 — Regra de vigência UTC do Portal CGNA
- **Especificação:** A classificação de vigência da data inicial extraída do Portal CGNA (`DD/MM/AA` ou `DD/MM/AAAA`) deverá comparar a data inicial em UTC (`00:00Z`) contra a data atual em UTC (`00:00Z`): estritamente superior classifica como `FUTURO` (verde); igual ou anterior classifica como `ATUAL` (âmbar).
- **Módulo associado:** Frontend (`HomePage`)
- **Prioridade:** Média
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Às `02:44 UTC` do dia `26/11`, um RPL com data inicial `26/11` é classificado como `ATUAL` (âmbar), e um com data inicial `27/11` como `FUTURO` (verde).
- **Dependências:** `RPL-RF-0110`
- **Referências no código-fonte:** `frontend/src/pages/HomePage.tsx` (`evaluateCGNAValidity`)
- **Casos de teste associados:** `RPL-CT-0110`

#### RPL-RN-0160 — Regra de contabilização de voos no ciclo de 7 dias do Dashboard
- **Especificação:** Um plano resultante (não excluído) deverá ser contabilizado na data `D` do ciclo de 7 dias se, e somente se: o dia da semana ISO de `D` (`1`=Segunda..`7`=Domingo) constar em `DaysOfWeek`, `D >= ValidFrom` (quando informado) e `D <= ValidTo` (quando informado; linhas de 10 tokens possuem validade final aberta). A faixa horária do dia usa os dois primeiros dígitos de `EOBT` (`00`..`23` UTC).
- **Módulo associado:** Backend (`analytics`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Planos com janela restrita dentro da semana só entram nos dias válidos; soma horária diária sempre iguala o total do dia; soma dos 7 dias iguala `TotalWeeklyFlights`.
- **Dependências:** `RPL-RF-0410`, `RPL-RF-0420`
- **Referências no código-fonte:** `backend/internal/analytics/dashboard.go`, `backend/internal/analytics/dashboard_test.go`
- **Casos de teste associados:** `RPL-CT-0510`

#### RPL-RN-0170 — Catálogo declarativo de regras regionais por CINDACTA
- **Especificação:** O sistema deverá aplicar integralmente o catálogo declarativo vigente nos arquivos `rules.json` de cada FIR: **SBBS** (`10` exclusões manuais + `17` modificações), **SBCW** (`16` exclusões + `28` modificações), **SBRE** (`4` exclusões manuais + `28` modificações) e **SBAZ** (`0` exclusões manuais + `4` modificações), preservando descrições, ordem, idempotência (`avoidDuplicate`) e condições compostas (`when` / `stopIfApplied`).
- **Módulo associado:** Backend (`config/cindactas/*/rules.json`, `rules`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Cada arquivo `rules.json` compila sem erro no boot; as contagens individuais por regra nos 4 arquivos reais coincidem com o baseline.
- **Dependências:** `RPL-RF-0240`, `RPL-RNF-0100`
- **Referências no código-fonte:** `backend/config/cindactas/sbbs/rules.json`, `backend/config/cindactas/sbcw/rules.json`, `backend/config/cindactas/sbre/rules.json`, `backend/config/cindactas/sbaz/rules.json`
- **Casos de teste associados:** `RPL-CT-0300`, `RPL-CT-0310`, `RPL-CT-0330`, `RPL-CT-0700`

#### RPL-RN-0180 — Critérios de integridade na pré-validação de arquivos RPL
- **Especificação:** Na pré-validação (`validateRPLContent`), o arquivo deverá ser recusado caso esteja vazio, contenha byte nulo ou UTF-8 inválido, não possua cabeçalho `RPL RVSM <FIR> - <DD/MM/AA>`, pertença a FIR distinta da selecionada, contenha a marcação `CORRIGIDO AUTOMATICAMENTE` ou não contenha blocos válidos de 4 linhas iniciados por `#`, não impondo restrição sobre a data informada no cabeçalho.
- **Módulo associado:** Backend (`api`, `parser`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Arquivos com datas antigas ou futuras são aceitos desde que válidos estruturalmente e da FIR correta; arquivos já tratados ou corrompidos são recusados com HTTP `422`.
- **Dependências:** `RPL-RF-0200`
- **Referências no código-fonte:** `backend/internal/api/handlers.go` (`validateRPLContent`), `backend/internal/api/handlers_test.go` (`TestValidateEndpointAllCases`)
- **Casos de teste associados:** `RPL-CT-0200`, `RPL-CT-0210`, `RPL-CT-0220`, `RPL-CT-0230`

#### RPL-RN-0190 — Validação e normalização de códigos ICAO em `aerodromos.txt`
- **Especificação:** Cada linha não vazia de `aerodromos.txt` deverá conter exatamente 4 caracteres alfanuméricos (`A-Z`, `0-9`); o arquivo deverá possuir ao menos 1 código válido e, ao ser salvo via `Replace`, será normalizado em maiúsculas, deduplicado e ordenado alfabeticamente (um código por linha).
- **Módulo associado:** Backend (`rules`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Entradas como `sbbr\nsbgo\n\n` são gravadas como `SBBR\nSBGO\n`; arquivos vazios ou com linha de comprimento diferente de 4 são rejeitados com mensagem indicando o número da linha.
- **Dependências:** `RPL-RF-0510`
- **Referências no código-fonte:** `backend/internal/rules/aerodromes.go` (`parseAerodromes`, `isValidICAO`, `Replace`)
- **Casos de teste associados:** `RPL-CT-0610`, `RPL-CT-0620`

---

## 11. Requisitos de Integração

#### RPL-RI-0100 — Integração de leitura com o Portal do CGNA (INTRAER)
- **Especificação:** O backend deverá realizar requisição HTTP `GET` com timeout de 4 segundos e limite de leitura de `2 MiB` à URL configurada em `CGNA_PORTAL_URL` (padrão `https://portal.cgna.intraer/sistemas/rpl`), extraindo o texto do primeiro elemento `.text-success strong` e retornando degradação graciosa (`available: false`) em caso de erro.
- **Módulo associado:** Backend (`cgna`, `api`)
- **Prioridade:** Média
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Indisponibilidade do portal não bloqueia a API por mais de 4 segundos nem impede o uso da aplicação.
- **Dependências:** `RPL-RF-0110`
- **Referências no código-fonte:** `backend/internal/cgna/client.go`
- **Casos de teste associados:** `RPL-CT-0110`
- **Observações:** Ver divergência `DIV-05` sobre `InsecureSkipVerify: true`.

#### RPL-RI-0110 — Compatibilidade de formato com arquivos RPL-RVSM (CGNA) e SAGITARIO (GBDS)
- **Especificação:** O sistema deverá consumir arquivos textuais `RPL-RVSM` extraídos do Portal CGNA e gerar `_CORRIGIDO.txt` e `_REMOVIDOS.txt` no formato de cabeçalho + blocos de 4 linhas (`#` até `@`) compatível com importação no SAGITARIO (posição PLJ / GBDS), preservando também o layout textual de `_ESTATISTICA.txt` e `_DETALHADO.txt`.
- **Módulo associado:** Backend (`parser`, `engine`)
- **Prioridade:** Crítica
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` (v2)
- **Revisão:** 1
- **Critérios de aceitação:** Arquivos gerados preservam estrutura de 4 linhas por plano, banner de correção automática e formatação válida de `PBN/` e `EET/` sem corromper `ADES`.
- **Dependências:** `RPL-RF-0220`, `RPL-RF-0250`
- **Referências no código-fonte:** `backend/internal/parser/parser.go`, `backend/internal/parser/serializer.go`, `backend/internal/engine/reports.go`
- **Casos de teste associados:** `RPL-CT-0300`, `RPL-CT-0310`

#### RPL-RI-0120 — Integração interna Frontend (Nginx) ↔ Backend (API Go)
- **Especificação:** O servidor Nginx do container frontend deverá encaminhar todas as requisições `/api/*` para `http://backend:8080/api/` (resolvido diretamente no Compose local e via alias `backend` do serviço `rpl_backend` na rede `rpl-internal` em `tratarpl.yml`), servindo os demais caminhos como SPA via `/index.html`.
- **Módulo associado:** Frontend (`nginx.conf`) / Infraestrutura (`docker-compose.yml`, `tratarpl.yml`)
- **Prioridade:** Crítica
- **Origem:** Derivado
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `e7c8c81` / `1e2f5b2`
- **Revisão:** 1
- **Critérios de aceitação:** A mesma imagem imutável de frontend funciona em local e produção sem alteração de `nginx.conf`.
- **Dependências:** `RPL-RNF-0160`
- **Referências no código-fonte:** `frontend/nginx.conf`, `docker-compose.yml`, `tratarpl.yml`
- **Casos de teste associados:** `RPL-CT-0120`, `RPL-CT-0930`

#### RPL-RI-0130 — Integração com o proxy reverso de produção (`rdecntrs-gort`)
- **Especificação:** O container `rpl_frontend` em produção deverá conectar-se à rede Docker externa `rdecntrs-gort` (`proxy-network`) declarando `VIRTUAL_HOST=rpl.tiop.cindacta3.intraer` e `VIRTUAL_PORT=80` para descoberta automática pelo proxy reverso corporativo.
- **Módulo associado:** Infraestrutura (`tratarpl.yml`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `1e2f5b2` (v4.0)
- **Revisão:** 1
- **Critérios de aceitação:** Definição de rede externa e variáveis `VIRTUAL_HOST` / `VIRTUAL_PORT` presentes em `tratarpl.yml`.
- **Dependências:** `RPL-RNF-0160`, `RPL-RNF-0170`
- **Referências no código-fonte:** `tratarpl.yml`, `scripts/atualizar-rpl.sh`
- **Casos de teste associados:** `RPL-CT-0930`

#### RPL-RI-0140 — Integração com volumes persistentes do servidor `gort`
- **Especificação:** O container `rpl_backend` em produção deverá montar os volumes do host `/tiop/dados-containers/tratarpl/config:/opt/app/config/cindactas` (para `rules.json`, `aerodromos.txt` e `wiki.md`) e `/tiop/dados-containers/tratarpl/detalhados:/opt/app/detalhados` (para persistência exclusiva de `*_DETALHADO.txt` por FIR).
- **Módulo associado:** Infraestrutura (`tratarpl.yml`) / Backend (`cmd/server`, `rules`, `storage`)
- **Prioridade:** Alta
- **Origem:** Explícito
- **Estado de implementação:** Implementado
- **Estado de validação:** Não validado
- **Versão/Build de introdução:** Commit `1e2f5b2` (v4.0) / `c78568d` (v4.1)
- **Revisão:** 1
- **Critérios de aceitação:** Arquivos persistidos sobrevivem à recriação do container; edições em disco de `wiki.md` refletem imediatamente em `GET /api/v1/wiki`.
- **Dependências:** `RPL-RF-0800`, `RPL-RF-0810`
- **Referências no código-fonte:** `tratarpl.yml`, `backend/cmd/server/main.go`
- **Casos de teste associados:** `RPL-CT-0800`, `RPL-CT-0900`, `RPL-CT-0910`

---

## 12. Restrições e Dependências

- **Backend:** Go `1.22` (`backend/go.mod`), zero dependências externas de terceiros (somente biblioteca padrão Go).
- **Frontend:** Node `22-alpine` (build), React `^18.3.1`, React DOM `^18.3.1`, TypeScript `^5.5.4`, Vite `^5.4.2`, Nginx `1.27-alpine` (runtime). Zero CDNs externas.
- **Servidor de produção (`gort`):** Ambiente INTRAER **sem acesso à internet**, utilizando Docker + `docker-compose` (compatível com Compose v3.3) e proxy reverso externo na rede `rdecntrs-gort`.
- **Massas de teste reais:** Arquivos reais do CGNA mantidos localmente em `projeto-antigo/EXEMPLOS/` (diretório excluído do versionamento via `.gitignore` para não expor dados operacionais no GitHub).
- **Ausência de banco de dados:** Persistência atual baseada integralmente em sistema de arquivos (volumes Docker).

---

## 13. Divergências e Pendências de Esclarecimento

> As divergências abaixo foram identificadas durante a engenharia reversa e **não foram alteradas no código**, devendo ser avaliadas pelo responsável pelo projeto antes de eventuais correções.

| ID | Classificação | Descrição | Referência | Ação Pendente |
|---|---|---|---|---|
| **DIV-01** | Inconsistência de versionamento | Coexistem duas convenções de versão: `2.0.0` (`frontend/package.json`), `v2` (`Layout.tsx`, `go.mod`) e `4.0`/`4.1` (tags de deploy offline e commits). | `frontend/package.json`, `frontend/src/components/Layout.tsx`, `scripts/export-prod.sh` | Definir política única de versionamento entre aplicação e pacote de produção. |
| **DIV-02** | Divergência entre endpoints `/validate` e `/process` | `handleValidateRPL` bloqueia arquivos com `CORRIGIDO AUTOMATICAMENTE` (HTTP `422`), enquanto `handleProcessRPL` ainda aceita reprocessamento direto via API retornando `reprocessedWarning`. | `backend/internal/api/handlers.go`, `backend/internal/engine/processor.go` | Confirmar se `/process` deve manter reprocessamento via API ou bloquear igualmente com HTTP `422`. |
| **DIV-03** | Risco de sobrescrita em `DETALHADOS_DIR` | `FileStorage.SaveJob` grava `<DETALHADOS_DIR>/<FIR>/<baseName>_DETALHADO.txt`; reprocessar arquivo com mesmo nome sobrescreve o detalhado anterior sem `rplName` ou timestamp. | `backend/internal/storage/filesystem.go` | Definir se o nome persistido deve incluir `rplName` ou timestamp, ou se a sobrescrita é desejada. |
| **DIV-04** | Segurança em endpoint de escrita e CORS | `POST /api/v1/cindactas/{fir}/aerodromes` permite substituir `aerodromos.txt` sem autenticação e `router.go` define `Access-Control-Allow-Origin: *`. | `backend/internal/api/router.go`, `backend/internal/api/handlers.go` | Confirmar se a restrição de rede INTRAER é suficiente nesta fase ou se requer controle de acesso/CORS restrito. |
| **DIV-05** | Verificação TLS desabilitada no cliente CGNA | `cgna.NewClient` usa `InsecureSkipVerify: true` para certificado interno INTRAER. | `backend/internal/cgna/client.go` | Avaliar inclusão da cadeia de CA raiz INTRAER na imagem Alpine em vez de desabilitar verificação TLS. |
| **DIV-06** | Perda de contexto de sessão no `F5` (SPA) | `activeResult` reside apenas em estado React (`App.tsx`); recarregar a página em `/dashboard` redireciona para `/cindacta/{fir}` e em `/rules` remove o vínculo com `jobId`. | `frontend/src/App.tsx` | Confirmar se o comportamento é aceitável ou se `jobId` deve ser preservado via `sessionStorage`/query string. |
| **DIV-07** | Texto residual de "checklist" na Home | O card inferior da página inicial ainda cita `"Consulte o checklist completo..."`, apesar de os botões/estados de checklist terem sido removidos da `WikiPage.tsx` na `v4.1`. | `frontend/src/pages/HomePage.tsx` (linha 207) | Confirmar ajuste do texto da `HomePage.tsx` para refletir o formato atual da Wiki. |
| **DIV-08** | Contato hardcoded do CINDACTA III | Mensagem de download expirado (`handlers.go:251`) e rodapé (`Layout.tsx:60`) mencionam especificamente o CINDACTA III para todas as 4 FIRs. | `backend/internal/api/handlers.go`, `frontend/src/components/Layout.tsx` | Confirmar se o suporte unificado é centralizado na TIOP — CINDACTA III ou se deve variar por FIR. |
| **DIV-09** | `SimulateRule` sem exposição HTTP/UI | `engine.SimulateRule` está implementado e testado no backend, mas sem rota REST nem interface gráfica (pendente fase de gestão de regras). | `backend/internal/engine/simulator.go` | Aguardar definição de escopo e autenticação da Entrega 2 (CRUD de regras). |
| **DIV-10** | Avisos de depreciação em `tratarpl.yml` no Compose v2 | `version: "3.3"` e `external: name: rdecntrs-gort` são mantidos para compatibilidade com Docker Compose v1 no `gort`, gerando avisos em Compose v2. | `tratarpl.yml` | Manter enquanto o servidor `gort` utilizar Compose v1; migrar sintaxe se o servidor atualizar para v2. |
| **DIV-11** | Lacuna histórica de commits anteriores | O histórico Git disponível inicia no commit `e7c8c81` (2026-11-26), consolidando a migração inicial da arquitetura Go + React sem commits granulares anteriores. | Histórico Git (`git log`) | Lacuna registrada; decisões anteriores reconstituídas a partir do código e histórico de solicitações acessível. |

---

## 14. Referências à Matriz de Rastreabilidade

A rastreabilidade bidirecional completa entre todos os requisitos desta ERS, componentes de implementação e casos de teste manuais encontra-se em:
- [Matriz de Rastreabilidade (`docs/MATRIZ_RASTREABILIDADE.md`)](MATRIZ_RASTREABILIDADE.md)
- [Documento de Casos de Teste (`docs/DCT.md`)](DCT.md)
- [Decisões Arquiteturais (`docs/DECISOES_ARQUITETURAIS.md`)](DECISOES_ARQUITETURAIS.md)
- [Contexto Técnico para IA (`docs/AI_CONTEXT.md`)](AI_CONTEXT.md)
