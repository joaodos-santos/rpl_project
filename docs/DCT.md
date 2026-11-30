# Documento de Casos de Teste (DCT) — Tratador de RPL v2

---

## 1. Identificação do Documento

| Atributo | Valor |
|---|---|
| **Projeto** | Tratador de RPL v2 (`RPL`) |
| **Documento** | Documento de Casos de Teste Manuais (`docs/DCT.md`) |
| **Versão do Documento** | `0.1.0` (Baseline documental preliminar — não homologada) |
| **Versão da Aplicação** | `2.0.0` (`frontend/package.json`) / `v2` (UI) / pacote offline `v4.1` |
| **Data de Elaboração** | `2026-11-28` |
| **Branch Analisada** | `v2-go-react` |
| **Commit Git Analisado** | `c78568dfd90c172417a59d30f4b9ccb45b08df45` (`c78568d`) |
| **Norma de Referência** | ISO/IEC/IEEE 29119-3:2021 (adaptada ao porte do projeto) |

---

## 2. Diretrizes de Execução e Homologação

- Este documento especifica os **casos de teste manuais** para validação e homologação do Tratador de RPL v2.
- A execução manual, o preenchimento dos campos de resultado e a decisão de homologação são de responsabilidade exclusiva do responsável pelo projeto.
- Todos os casos de teste desta baseline inicial encontram-se no estado **`NÃO EXECUTADO`**, com campos de execução em branco.
- **Estados permitidos:** `NÃO EXECUTADO`, `APROVADO`, `REPROVADO`, `BLOQUEADO`, `NÃO APLICÁVEL`.
- Em revisões futuras, resultados previamente registrados pelo executor devem ser preservados integralmente; quando uma mudança exigir nova validação, deve-se registrar a pendência de reexecução sem apagar o histórico anterior.
- **Massas de entrada:**
  - *Arquivos reais locais (não versionados no Git):* `projeto-antigo/EXEMPLOS/RPL_RVSM_{SBBS,SBCW,SBRE,SBAZ}_*.txt`.
  - *Dados sintéticos:* fornecidos diretamente nos casos de teste aplicáveis, sem dados sensíveis.

---

## 3. Casos de Teste — Faixa 0100 (Tela Inicial, Navegação e Portal CGNA)

### RPL-CT-0100 — Exibição dos 4 CINDACTAs, mapas de FIR e identidade visual na tela inicial
- **Objetivo:** Verificar o carregamento dos 4 centros regionais na página inicial com mapas oficiais, contadores de regras, status de `aerodromos.txt` e ativos institucionais locais.
- **Requisitos associados:** `RPL-RF-0100`, `RPL-RNF-0180`
- **Prioridade:** Alta
- **Pré-condições:** Aplicação em execução (`http://localhost:8000` em ambiente local ou URL de produção).
- **Dados necessários:** Nenhum arquivo de entrada; configuração padrão carregada.
- **Procedimento:**
  1. Abrir a URL raiz `/` em um navegador com DevTools (aba Network) aberta.
  2. Observar a barra superior (logo DECEA, título e botão `Wiki Operacional`) e o favicon da aba.
  3. Inspecionar os 4 cartões de centros regionais exibidos (`CINDACTA I / SBBS`, `CINDACTA II / SBCW`, `CINDACTA III / SBRE`, `CINDACTA IV / SBAZ`).
  4. Clicar em cada CINDACTA e comparar o mini-mapa exibido na página interna com o mapa exibido na tela inicial.
- **Resultado esperado:**
  - Os 4 cartões são exibidos com suas cores temáticas e mapas distintos de cada FIR; os mini-mapas das páginas internas correspondem exatamente aos da tela inicial.
  - Os contadores refletem a configuração padrão: SBBS (11 exclusões com `aerodromos.txt` ativo, 17 modificações), SBCW (16 exclusões, 28 modificações), SBRE (5 exclusões com `aerodromos.txt` ativo, 28 modificações) e SBAZ (0 exclusões, 4 modificações).
  - Logo `/DECEA.png`, plano de fundo `/chart-bg.jpg` e favicon `/favicon.svg` carregam localmente com status HTTP `200` e sem texto contendo `"motor"`.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0110 — Consulta ao Portal CGNA e classificação de vigência em horário UTC
- **Objetivo:** Verificar a exibição do card separado do Portal CGNA e a classificação correta (`FUTURO`, `ATUAL` ou `INDISPONÍVEL`) baseada na data UTC.
- **Requisitos associados:** `RPL-RF-0110`, `RPL-RN-0150`, `RPL-RI-0100`
- **Prioridade:** Média
- **Pré-condições:** Aplicação em execução; testar em ambiente com acesso à INTRAER (ou simulando resposta do portal) e também sem acesso ao portal.
- **Dados necessários:** Data atual em UTC; resposta do endpoint `/api/v1/cgna-status`.
- **Procedimento:**
  1. Acessar a tela inicial `/` com acesso ao Portal CGNA (ou endpoint configurado em `CGNA_PORTAL_URL`).
  2. Conferir a data inicial informada no card `Portal do CGNA` e compará-la com a data atual em UTC.
  3. Verificar ausência de texto explicativo redundante abaixo da data no card.
  4. Repetir o acesso quando o Portal CGNA estiver inacessível (ex.: fora da INTRAER).
- **Resultado esperado:**
  - Quando a data inicial do RPL no portal for estritamente maior que a data UTC atual, o card exibe o selo verde `FUTURO`.
  - Quando a data inicial for igual ou anterior à data UTC atual, o card exibe o selo âmbar `ATUAL`.
  - Quando o portal estiver inacessível, o card exibe `INDISPONÍVEL` após no máximo ~4 segundos sem travar ou impedir o uso dos 4 CINDACTAs.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0120 — Navegação SPA e compatibilidade com rotas legadas
- **Objetivo:** Verificar o roteamento direto via barra de endereços para rotas atuais, legadas e inexistentes.
- **Requisitos associados:** `RPL-RF-0120`, `RPL-RI-0120`
- **Prioridade:** Média
- **Pré-condições:** Aplicação em execução via Nginx (`:8000` local ou produção).
- **Dados necessários:** URLs: `/cindacta/sbre`, `/cindacta3`, `/cindacta1`, `/wiki`, `/cindacta/sbre/rules`, `/rota-inexistente`.
- **Procedimento:**
  1. Digitar `/cindacta3` diretamente na barra de endereços e pressionar Enter.
  2. Digitar `/cindacta/sbbs/rules` diretamente na barra de endereços.
  3. Digitar `/cindacta/sbre/dashboard` diretamente sem ter processado nenhum arquivo na sessão.
  4. Digitar `/rota-inexistente` na barra de endereços.
- **Resultado esperado:**
  - `/cindacta3` carrega a página do CINDACTA III (`SBRE`) sem erro HTTP 404.
  - `/cindacta/sbbs/rules` abre diretamente a tela de Consulta de Regras de `SBBS`.
  - `/cindacta/sbre/dashboard` redireciona automaticamente para `/cindacta/sbre`.
  - `/rota-inexistente` redireciona/renderiza a tela inicial (`/`).
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

---

## 4. Casos de Teste — Faixa 0200 (Upload, Validação Prévia e Nome do RPL)

### RPL-CT-0200 — Upload e validação bem-sucedida de arquivo RPL-RVSM (independente da data)
- **Objetivo:** Confirmar que a pré-validação aprova arquivo válido da FIR (inclusive com data antiga) e habilita o botão verde `"Tratar RPL"`.
- **Requisitos associados:** `RPL-RF-0200`, `RPL-RN-0180`
- **Prioridade:** Crítica
- **Pré-condições:** Usuário na tela de `CINDACTA III — SBRE`.
- **Dados necessários:** Arquivo real `RPL_RVSM_SBRE_20261123_181422UTC.txt` (ou arquivo sintético válido com data antiga, ex.: `15/01/20`).
- **Procedimento:**
  1. Confirmar que inicialmente o botão `"Tratar RPL"` está desabilitado.
  2. Selecionar o arquivo `.txt` válido de `SBRE` na área de upload.
  3. Clicar em `"Fazer Upload"`.
  4. Observar o painel de confirmação e o estado do botão `"Tratar RPL"`.
- **Resultado esperado:**
  - É exibida caixa verde `"Arquivo validado com sucesso!"` contendo nome do arquivo, `FIR: SBRE`, data do cabeçalho e quantidade de planos identificados (ex.: `1.769` no arquivo real).
  - O botão verde `"Tratar RPL"` torna-se habilitado.
  - Ao trocar o arquivo selecionado sem revalidar, o botão `"Tratar RPL"` volta a ficar desabilitado.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0210 — Rejeição na validação prévia de arquivos com formato ou estrutura inválidos
- **Objetivo:** Verificar exibição do popup/modal de erro e manutenção do bloqueio do botão `"Tratar RPL"` para arquivos inválidos.
- **Requisitos associados:** `RPL-RF-0200`, `RPL-RN-0180`, `RPL-RNF-0150`
- **Prioridade:** Crítica
- **Pré-condições:** Usuário na tela de `CINDACTA III — SBRE`.
- **Dados necessários:** Arquivos sintéticos: (a) extensão `.csv`; (b) `.txt` vazio; (c) `.txt` com conteúdo binário/nulo; (d) `.txt` sem linha `RPL RVSM`; (e) `.txt` com cabeçalho `RPL RVSM SBRE - 26/11/26` mas sem blocos `#`.
- **Procedimento:**
  1. Para cada arquivo (a) a (e), selecionar o arquivo e clicar em `"Fazer Upload"`.
  2. Observar o modal de erro exibido e verificar o estado do botão `"Tratar RPL"`.
  3. Fechar o modal clicando em `"Entendi"`.
- **Resultado esperado:**
  - Em todos os 5 casos, abre o modal `"Falha na Validação do Arquivo RPL"` com mensagem específica e clara para o erro correspondente.
  - Em nenhum caso o botão `"Tratar RPL"` é habilitado.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0220 — Rejeição de arquivo pertencente a outra FIR (`FIRMismatchError`)
- **Objetivo:** Garantir que um arquivo de outra FIR seja bloqueado na validação prévia.
- **Requisitos associados:** `RPL-RF-0200`, `RPL-RF-0220`, `RPL-RN-0180`
- **Prioridade:** Crítica
- **Pré-condições:** Usuário na tela de `CINDACTA III — SBRE`.
- **Dados necessários:** Arquivo válido da FIR `SBBS` (ex.: `RPL_RVSM_SBBS_20261123_175148UTC.txt`).
- **Procedimento:**
  1. Selecionar o arquivo de `SBBS` na página de `SBRE`.
  2. Clicar em `"Fazer Upload"`.
- **Resultado esperado:**
  - Abre o modal de erro informando que o arquivo refere-se à FIR `SBBS` e orientando acessar o Regional correspondente ou utilizar um arquivo da FIR `SBRE`.
  - O botão `"Tratar RPL"` permanece desabilitado.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0230 — Rejeição na validação prévia de arquivo já tratado (`CORRIGIDO AUTOMATICAMENTE`)
- **Objetivo:** Confirmar que a pré-validação impede o reenvio acidental de um arquivo `_CORRIGIDO.txt` já processado.
- **Requisitos associados:** `RPL-RF-0200`, `RPL-RN-0180`
- **Prioridade:** Alta
- **Pré-condições:** Usuário na tela de `CINDACTA III — SBRE`.
- **Dados necessários:** Um arquivo `_CORRIGIDO.txt` previamente gerado contendo a linha `@----!!!!!!!----CORRIGIDO AUTOMATICAMENTE----!!!!!!!----`.
- **Procedimento:**
  1. Selecionar o arquivo `_CORRIGIDO.txt` na área de upload.
  2. Clicar em `"Fazer Upload"`.
- **Resultado esperado:**
  - Abre o modal de erro informando que o arquivo já passou por tratamento anteriormente e orientando utilizar o arquivo original extraído do Portal do CGNA.
  - O botão `"Tratar RPL"` permanece desabilitado.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0240 — Validação de valores-limite do campo obrigatório "Nome do RPL"
- **Objetivo:** Verificar as regras de obrigatoriedade, tamanho máximo (8 caracteres), bloqueio de caracteres especiais/espaços e normalização em maiúsculas do Nome do RPL.
- **Requisitos associados:** `RPL-RF-0210`, `RPL-RN-0140`
- **Prioridade:** Alta
- **Pré-condições:** Arquivo RPL de `SBRE` validado com botão `"Tratar RPL"` habilitado.
- **Dados necessários:** Entradas: vazio `""`, `"RPL 315"`, `"RPL-315!"`, `"RPL123456789"`, `"rpl315"`.
- **Procedimento:**
  1. Clicar no botão verde `"Tratar RPL"` para abrir o modal `"Identificação do RPL"`.
  2. Verificar que com o campo vazio o botão `"Confirmar e Tratar RPL"` está desabilitado.
  3. Tentar digitar espaços, hífens e caracteres especiais (`"RPL- 315!"`) e observar o valor aceito no campo.
  4. Tentar digitar mais de 8 caracteres (`"RPL123456789"`) e conferir o contador `(X/8)`.
  5. Digitar `"rpl315"` em minúsculas e clicar em `"Confirmar e Tratar RPL"`.
  6. Opcionalmente, enviar requisição direta `POST /api/v1/cindactas/SBRE/process` com `rplName="RPL-315"` ou `rplName="123456789"` via `curl`.
- **Resultado esperado:**
  - Espaços e caracteres especiais são bloqueados no input; o campo limita-se a 8 caracteres (`8/8`).
  - Ao confirmar `"rpl315"`, o processamento conclui e o título do resultado exibe `"RPL315"` em maiúsculas.
  - A API rejeita nomes inválidos com HTTP `400`.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

---

## 5. Casos de Teste — Faixa 0300 (Processamento, Regras e Arquivos de Saída)

### RPL-CT-0300 — Tratamento completo de arquivo real `SBRE`, downloads e conferência dos 4 arquivos
- **Objetivo:** Validar o fluxo fim a fim de tratamento em `SBRE`, métricas exibidas, prévia de regras e integridade dos 4 arquivos baixados.
- **Requisitos associados:** `RPL-RF-0220`, `RPL-RF-0240`, `RPL-RF-0250`, `RPL-RF-0260`, `RPL-RN-0170`, `RPL-RNF-0100`, `RPL-RI-0110`
- **Prioridade:** Crítica
- **Pré-condições:** `CINDACTA III — SBRE` com `aerodromos.txt` padrão (696 códigos) e `rules.json` padrão.
- **Dados necessários:** Arquivo real `projeto-antigo/EXEMPLOS/RPL_RVSM_SBRE_20261123_181422UTC.txt`; Nome do RPL: `RPL315`.
- **Procedimento:**
  1. Validar o arquivo e iniciar o tratamento informando `RPL315`.
  2. Conferir os 5 cartões de resumo exibidos na tela de resultado.
  3. Clicar em `"Ver prévia das regras aplicadas"` e conferir exclusões e modificações listadas.
  4. Clicar em `"Download"` nos 4 cartões (`RPLs Corrigidos`, `RPLs Removidos`, `Estatísticas`, `Relatório Detalhado`).
  5. Conferir o conteúdo dos arquivos baixados (cabeçalho com banner `CORRIGIDO AUTOMATICAMENTE`, número de blocos `#` em `_CORRIGIDO.txt` e `_REMOVIDOS.txt`, e totais em `_ESTATISTICA.txt` e `_DETALHADO.txt`).
- **Resultado esperado:**
  - Resumo exibe: `Planos Lidos: 1769`, `Removidos: 29`, `Planos Modificados: 208`, `Modificações Aplicadas: 249`, `Planos Resultantes: 1740`.
  - Os 4 downloads concluem com nomes `<base>_CORRIGIDO.txt`, `<base>_REMOVIDOS.txt`, `<base>_ESTATISTICA.txt` e `<base>_DETALHADO.txt`.
  - `_CORRIGIDO.txt` possui exatamente `1740` blocos `#` (incluindo `1724S04158W DCT OPTEB`) e `_REMOVIDOS.txt` possui `29` blocos `#`.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0310 — Tratamento completo nos regionais `SBBS`, `SBCW` e `SBAZ` e conferência de paridade
- **Objetivo:** Confirmar processamento correto e paridade de contagens nos outros 3 CINDACTAs utilizando os arquivos reais do CGNA.
- **Requisitos associados:** `RPL-RF-0220`, `RPL-RF-0240`, `RPL-RF-0250`, `RPL-RN-0170`, `RPL-RNF-0100`, `RPL-RI-0110`
- **Prioridade:** Crítica
- **Pré-condições:** Configuração padrão carregada (`SBBS` com 733 aeródromos; `SBCW` e `SBAZ` sem `aerodromos.txt`).
- **Dados necessários:** Arquivos reais em `projeto-antigo/EXEMPLOS/`: `RPL_RVSM_SBBS_20261123_175148UTC.txt`, `RPL_RVSM_SBCW_20261123_175439UTC.txt` e `RPL_RVSM_SBAZ_20261123_175421UTC.txt`.
- **Procedimento:**
  1. Em `CINDACTA I (SBBS)`, validar e tratar o arquivo de SBBS informando `RPL315` e conferir os indicadores.
  2. Em `CINDACTA II (SBCW)`, validar e tratar o arquivo de SBCW informando `RPL315` e conferir os indicadores.
  3. Em `CINDACTA IV (SBAZ)`, validar e tratar o arquivo de SBAZ informando `RPL315` e conferir os indicadores e a inserção `PAPEL 0441S04243W GILMU` no `_CORRIGIDO.txt`.
- **Resultado esperado:**
  - `SBBS`: Lidos `5419`, Removidos `1684`, Planos Modificados `117`, Modificações `117`, Resultantes `3735`.
  - `SBCW`: Lidos `4437`, Removidos `115`, Planos Modificados `107`, Modificações `107`, Resultantes `4322`.
  - `SBAZ`: Lidos `847`, Removidos `0`, Planos Modificados `2`, Modificações `2`, Resultantes `847`.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0320 — Verificação do pré-tratamento comum (PBN, REA `A→F` e remoção de `DCT`)
- **Objetivo:** Validar que todos os planos passam pela normalização de PBN, conversão `A→F` com `REA` e remoção de `DCT` (quando `len(Route) >= 3`).
- **Requisitos associados:** `RPL-RF-0230`, `RPL-RN-0120`, `RPL-RN-0130`
- **Prioridade:** Alta
- **Pré-condições:** Usuário na tela de `CINDACTA IV — SBAZ`.
- **Dados necessários:** Arquivo `.txt` sintético da FIR `SBAZ` contendo 2 planos: (1) rota `/N0450F360 DCT REC DCT BEL` e `PBN/A1B1C3C4D3D4S1S2S2`; (2) rota `/N0155A055 REA` (2 tokens, mantendo estrutura com `REA`).
- **Procedimento:**
  1. Validar e processar o arquivo sintético em `SBAZ` com Nome `RPLTEST1`.
  2. Baixar `_CORRIGIDO.txt` e inspecionar as linhas 1 e 2 de ambos os planos.
- **Resultado esperado:**
  - Plano 1 apresenta rota `/N0450F360 REC BEL` (todos os `DCT` removidos) e `PBN/A1B1C4D4S2` (conflitos `C3`, `D3`, `S1` e duplicata `S2` removidos).
  - Plano 2 apresenta conversão segura de `A` para `F` no token de nível quando acompanhado de `REA`, sem erro ou panic.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0330 — Verificação de múltiplas modificações cumulativas e precedência de exclusão
- **Objetivo:** Confirmar que um plano excluído não sofre modificações e que um plano ativo recebe todas as regras de modificação aplicáveis acumuladamente.
- **Requisitos associados:** `RPL-RF-0240`, `RPL-RN-0100`, `RPL-RN-0170`
- **Prioridade:** Alta
- **Pré-condições:** Usuário na tela de `CINDACTA II — SBCW` (sem `aerodromos.txt`).
- **Dados necessários:** Arquivo `.txt` sintético de `SBCW` contendo: (1) `AZU1111`, ADEP `SBCG`, ADES `SBSP`, rota `/N0440F370 UZ65 ANSOK UZ42 ZARES UTLOT`, `EET/SBCW0010 SBBS0040`; (2) `GOL3333`, ADEP `SBFL`, ADES `SBGR`, rota `/N0440F350 UKBEV1A UZ10`.
- **Procedimento:**
  1. Validar e processar o arquivo sintético em `SBCW` com Nome `RPLTEST2`.
  2. Conferir o resumo (`Planos Modificados` vs. `Modificações Aplicadas`) e expandir `AZU1111` na lista de planos.
- **Resultado esperado:**
  - `GOL3333` é removido pela regra `SBCW-EXC-02` (contém `UKBEV`).
  - `AZU1111` permanece ativo e recebe **3 modificações no mesmo plano** (`SBCW-MOD-01`, `SBCW-MOD-03` e `SBCW-MOD-26`), resultando em `/N0440F370 UZ65 ESILO ANSOK UZ42 NEVKU PAKAT` e `EET/SBBS0040` (sem `SBCW0010`).
  - Resumo exibe `Planos Modificados: 1` e `Modificações Aplicadas: 3`.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0340 — Verificação da descontinuação da funcionalidade "Envio de ERROS"
- **Objetivo:** Confirmar que não existe interface nem endpoint ativo para envio de erros.
- **Requisitos associados:** `RPL-RF-0270`
- **Prioridade:** Baixa
- **Pré-condições:** Aplicação em execução.
- **Dados necessários:** Nenhum.
- **Procedimento:**
  1. Acessar as páginas dos 4 CINDACTAs e verificar que não há botão `"Envio de ERROS"` nem modal relacionado.
  2. Enviar requisição `POST http://localhost:8080/api/v1/cindactas/SBRE/error-report` (ex.: via `curl -X POST`).
- **Resultado esperado:**
  - Nenhum elemento de UI referencia envio de erros.
  - A API responde com status HTTP `404 Not Found`.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

---

## 6. Casos de Teste — Faixa 0400 (Consulta Dinâmica de Planos Lidos)

### RPL-CT-0400 — Listagem paginada de planos lidos com bolinhas de status (arquivo > 5.000 planos)
- **Objetivo:** Verificar desempenho visual, paginação e marcação por cores na lista de planos lidos.
- **Requisitos associados:** `RPL-RF-0300`, `RPL-RNF-0140`
- **Prioridade:** Alta
- **Pré-condições:** Arquivo real de `SBBS` (`5.419` planos) processado na tela de resultado.
- **Dados necessários:** `RPL_RVSM_SBBS_20261123_175148UTC.txt`.
- **Procedimento:**
  1. Rolar até a seção `"Planos Lidos do Arquivo (5.419)"`.
  2. Verificar que inicialmente cada linha exibe apenas bolinha colorida (verde/âmbar/vermelho), `CALLSIGN`, `ADEP` e `ADES`.
  3. Alterar o seletor `"Por página"` entre `50`, `100` e `200` e navegar pelas páginas (`Próxima`, `Última`, `Anterior`, `Primeira`).
- **Resultado esperado:**
  - Contadores nos chips (`Todos`, `Sem alterações`, `Modificados`, `Excluídos`) somam exatamente `5.419`.
  - Interface permanece fluida ao paginar sem travamento do navegador.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0410 — Filtros dinâmicos combinados (`CALLSIGN`, `ADEP`, `ADES` e status)
- **Objetivo:** Validar filtragem instantânea em tempo real utilizando 1, 2 ou 3 campos simultaneamente.
- **Requisitos associados:** `RPL-RF-0310`, `RPL-RNF-0140`
- **Prioridade:** Alta
- **Pré-condições:** Arquivo real de `SBRE` processado na tela de resultado.
- **Dados necessários:** Termos de busca como `AZU`, `SBVC`, `SBSV`.
- **Procedimento:**
  1. Digitar `ACN` no campo `CALLSIGN` e observar a atualização instantânea da lista.
  2. Sem limpar `CALLSIGN`, preencher `ADEP` com `SBVC` e `ADES` com `SBSV`.
  3. Selecionar o chip de status `Modificados`.
  4. Clicar em `"Limpar filtros"`.
- **Resultado esperado:**
  - A lista exibe apenas planos que atendem simultaneamente a todos os critérios preenchidos, atualizando o contador `"Exibindo X de Y planos filtrados"`.
  - Clicar em `"Limpar filtros"` restaura os `1.769` planos na página 1.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0420 — Expansão em acordeão de plano modificado e plano excluído
- **Objetivo:** Confirmar comportamento exclusivo de acordeão e exibição correta de regra aplicada e comparativo de linhas.
- **Requisitos associados:** `RPL-RF-0320`
- **Prioridade:** Alta
- **Pré-condições:** Arquivo real de `SBRE` processado na tela de resultado.
- **Dados necessários:** Um plano modificado (âmbar, ex.: `ACN5128` `SBVC → SBSV`) e um plano excluído (vermelho).
- **Procedimento:**
  1. Filtrar por `Modificados` e clicar no primeiro plano âmbar para expandir.
  2. Verificar a regra exibida e os blocos lado a lado `Plano Original` e `Plano Final (_CORRIGIDO.txt)`.
  3. Clicar em um segundo plano na lista e observar se o primeiro recolhe automaticamente.
  4. Filtrar por `Excluídos`, clicar em um plano vermelho e conferir a regra de exclusão exibida.
- **Resultado esperado:**
  - Apenas um plano permanece expandido por vez.
  - Plano modificado exibe ID e descrição da(s) regra(s) aplicada(s) e o comparativo das 4 linhas originais vs. corrigidas.
  - Plano excluído exibe a regra de exclusão aplicada e as 4 linhas originais (sem bloco corrigido).
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

---

## 7. Casos de Teste — Faixa 0500 (Dashboard Analítico Operacional)

### RPL-CT-0500 — Acesso controlado ao Dashboard Analítico e conferência dos KPIs
- **Objetivo:** Verificar abertura do Dashboard após processamento, retorno ao resultado e aderência dos KPIs à base de planos resultantes.
- **Requisitos associados:** `RPL-RF-0400`
- **Prioridade:** Alta
- **Pré-condições:** Arquivo real de `SBRE` processado com Nome `RPL315`.
- **Dados necessários:** Resultado ativo de `SBRE` (`1740` resultantes).
- **Procedimento:**
  1. Na tela de resultado, clicar no botão `"Dashboard Analítico"`.
  2. Conferir o banner superior (FIR, `RPL315`, data do RPL, base de planos resultantes e intervalo de 7 dias do ciclo).
  3. Conferir os 7 cards KPI exibidos.
  4. Clicar em `"← Voltar ao Resultado"` e confirmar que os downloads e lista de planos permanecem carregados.
- **Resultado esperado:**
  - O Dashboard exibe `Planos Resultantes: 1.740` (excluindo os 29 removidos) e `RPL315` no cabeçalho.
  - Retornar ao resultado preserva o processamento sem necessidade de reenvio.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0510 — Ordem cronológica dos 7 dias reais do ciclo e distribuição horária dia a dia
- **Objetivo:** Validar a ordenação cronológica das datas reais do ciclo e a navegação individualizada (dia a dia) do gráfico de EOBT (`00h`–`23h` UTC).
- **Requisitos associados:** `RPL-RF-0410`, `RPL-RF-0420`, `RPL-RN-0160`
- **Prioridade:** Alta
- **Pré-condições:** Dashboard Analítico aberto após processamento do arquivo real de `SBRE` (data `26/11/26`).
- **Dados necessários:** Ciclo `26/11/2026` a `02/12/2026`.
- **Procedimento:**
  1. Verificar no gráfico `"Voos Previstos por Dia do Ciclo (Ordem Cronológica)"` os 7 rótulos do eixo X.
  2. Verificar no gráfico `"Distribuição de Voos por Horário (EOBT — UTC)"` que inicia em `Quinta-feira, 26/11/2026 (1/7)` com botão `<` desabilitado.
  3. Clicar no botão `>` até alcançar o dia `(7/7)` (`Quarta-feira, 02/12/2026`), observando a atualização da data, total do dia, barra de pico em destaque e bloqueio de `>` no 7º dia.
  4. Clicar diretamente em uma barra do gráfico cronológico (ex.: `Dom 29/11`) e confirmar a sincronização do gráfico horário.
- **Resultado esperado:**
  - Eixo X exibe exatamente `Qui 26/11`, `Sex 27/11`, `Sáb 28/11`, `Dom 29/11`, `Seg 30/11`, `Ter 01/12`, `Qua 02/12`.
  - A soma das 24 barras horárias de cada dia iguala o total daquele dia; a soma dos 7 dias iguala `Voos Previstos / Ciclo`.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0520 — Rankings analíticos (Operador, ADEP, ADES, Par e Tipo de Aeronave)
- **Objetivo:** Verificar os 5 cartões de ranking, filtro local e seletor de quantidade (`Top 10`, `Top 20`, `Top 50`, `Todos`).
- **Requisitos associados:** `RPL-RF-0430`
- **Prioridade:** Média
- **Pré-condições:** Dashboard Analítico aberto sobre arquivo real (`SBBS` ou `SBRE`).
- **Dados necessários:** Nenhum adicional.
- **Procedimento:**
  1. Verificar o cartão `"Planos por Operador"` (nomes conhecidos como `TAM (LATAM Brasil)`, `GLO (GOL Linhas Aéreas)`, `AZU (Azul Linhas Aéreas)`).
  2. Nos cartões de ADEP, ADES, Par ADEP/ADES e Tipo de Aeronave, testar o campo `"Filtrar..."` e o seletor `Top 10` / `Todos`.
  3. Verificar em `Tipo de Aeronave` que nenhum código de equipamento (ex.: `SW`, `S`) aparece no lugar do tipo ICAO da aeronave.
- **Resultado esperado:**
  - Todos os 5 rankings exibem ordenação decrescente, percentuais coerentes e ausência de códigos de equipamento em `Tipo de Aeronave`.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

---

## 8. Casos de Teste — Faixa 0600 (Gestão de Aeródromos — BDS)

### RPL-CT-0600 — Consulta de status e download do `aerodromos.txt` vigente
- **Objetivo:** Verificar a exibição do card vertical de aeródromos nos 4 CINDACTAs e o download do arquivo atual quando configurado.
- **Requisitos associados:** `RPL-RF-0500`
- **Prioridade:** Alta
- **Pré-condições:** Aplicação em execução com configuração padrão (`SBBS` e `SBRE` configurados; `SBCW` e `SBAZ` sem arquivo).
- **Dados necessários:** Nenhum.
- **Procedimento:**
  1. Acessar `SBRE` e conferir o card lateral `Arquivo de Aeródromos (aerodromos.txt)`.
  2. Clicar em `"⬇ Baixar arquivo atual"` e abrir o arquivo baixado.
  3. Acessar `SBAZ` e conferir o card lateral quando não há arquivo configurado.
- **Resultado esperado:**
  - Em `SBRE`, exibe `Configurado (696 aeródromos)`, data da última atualização e baixa `aerodromos_sbre.txt` válido.
  - Em `SBAZ`, exibe `Não configurado` e não apresenta erro nem botão de download quebrado.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0610 — Substituição de `aerodromos.txt` com hot-reload imediato e comportamento unificado
- **Objetivo:** Validar que o envio de um novo `aerodromos.txt` aplica a regra `<FIR>-EXC-ADEP` imediatamente em memória sem reiniciar o container, inclusive em FIR que antes não tinha arquivo, sem suprimir regras manuais.
- **Requisitos associados:** `RPL-RF-0510`, `RPL-RN-0110`, `RPL-RN-0190`
- **Prioridade:** Crítica
- **Pré-condições:** Ambiente local de testes (fazer backup antes se alterar `backend/config/cindactas/sbaz/` ou testar em ambiente isolado).
- **Dados necessários:** Arquivo `aerodromos_teste.txt` contendo `sbeg\nsbrb\n\n`; arquivo RPL sintético de `SBAZ` com 1 plano ADEP `SBEG` (rota `VURUP`) e 1 plano ADEP `SBGR`.
- **Procedimento:**
  1. Processar o arquivo sintético em `SBAZ` antes de cadastrar `aerodromos.txt` e anotar que 0 planos são removidos.
  2. No card vertical de `SBAZ`, selecionar `aerodromos_teste.txt` e clicar em `"Substituir aerodromos.txt"`.
  3. Sem reiniciar o container, processar novamente o mesmo arquivo sintético em `SBAZ`.
  4. Baixar o arquivo atual em `SBAZ` e conferir a normalização.
- **Resultado esperado:**
  - Mensagem verde confirma atualização com `2 aeródromos`; arquivo salvo está normalizado (`SBEG\nSBRB\n`).
  - No segundo processamento, o plano `SBGR` é removido imediatamente por `SBAZ-EXC-ADEP`, enquanto `SBEG` permanece ativo e continua recebendo a modificação manual `SBAZ-MOD-01`.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0620 — Rejeição de `aerodromos.txt` inválido preservando arquivo anterior
- **Objetivo:** Garantir que arquivos inválidos de aeródromos sejam rejeitados sem corromper o arquivo anteriormente vigente.
- **Requisitos associados:** `RPL-RF-0510`, `RPL-RN-0190`, `RPL-RNF-0130`
- **Prioridade:** Alta
- **Pré-condições:** Usuário na tela de `SBRE` (com 696 aeródromos configurados).
- **Dados necessários:** Arquivos sintéticos: (a) extensão `.csv`; (b) `.txt` vazio; (c) `.txt` com linha inválida `SB123` (5 caracteres) ou `SB-1`.
- **Procedimento:**
  1. Tentar enviar cada arquivo inválido no card vertical de aeródromos de `SBRE`.
  2. Verificar a mensagem de erro exibida e confirmar se a contagem de `696 aeródromos` permanece inalterada.
- **Resultado esperado:**
  - Todos os envios são rejeitados com alerta vermelho indicando o motivo (e número da linha para código ICAO inválido).
  - O arquivo anterior em disco e em memória (`696 aeródromos`) permanece intacto.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

---

## 9. Casos de Teste — Faixa 0700 (Consulta de Regras e Simulação)

### RPL-CT-0700 — Consulta isolada de regras sem arquivo tratado na sessão (leitura didática SE → ENTÃO)
- **Objetivo:** Verificar navegação pelo botão `"Regras"`, tradução didática em português operacional sem JSON bruto e retorno ao tratamento.
- **Requisitos associados:** `RPL-RF-0600`, `RPL-RN-0170`
- **Prioridade:** Alta
- **Pré-condições:** Usuário na tela de `CINDACTA III — SBRE` sem arquivo tratado na sessão.
- **Dados necessários:** Nenhum.
- **Procedimento:**
  1. Verificar que o botão `"Regras"` na barra superior **não** possui ícone de cadeado e clicar nele.
  2. Inspecionar o cabeçalho fixo (`← Voltar ao Tratamento`, status de `aerodromos.txt` e total de regras).
  3. Inspecionar os cards de exclusão (incluindo `SBRE-EXC-ADEP` automática na 1ª posição) e de modificação (ex.: `SBRE-MOD-08`, `SBRE-MOD-19`).
  4. Rolar a página para confirmar visibilidade do cabeçalho e clicar em `"← Voltar ao Tratamento"`.
- **Resultado esperado:**
  - Nenhum JSON bruto é exibido; cada regra mostra etiqueta colorida (`Exclusão` em vermelho / `Modificação` em âmbar), ordem, descrição e blocos `SE (Condições) → ENTÃO (Ação)` em português claro.
  - A página carrega sem erros mesmo sem arquivo tratado na sessão; `"← Voltar ao Tratamento"` retorna a `/cindacta/sbre`.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0710 — Consulta de Regras com arquivo tratado na sessão e modal de CALLSIGNs afetados
- **Objetivo:** Validar a exibição de contagem de planos afetados por regra e a consulta pesquisável/rolável de CALLSIGNs afetados.
- **Requisitos associados:** `RPL-RF-0610`
- **Prioridade:** Alta
- **Pré-condições:** Arquivo real `RPL_RVSM_SBRE_20261123_181422UTC.txt` tratado na sessão atual (`RPL315`).
- **Dados necessários:** Resultado ativo da sessão de `SBRE`.
- **Procedimento:**
  1. Na tela de resultado de `SBRE`, clicar em `"Regras"` na barra superior.
  2. Conferir o selo `Impacto ativo: RPL315` no cabeçalho e as pílulas de impacto nos cards (ex.: `SBRE-EXC-ADEP` com `26 planos`, `SBRE-MOD-19` com `150 planos`, `SBRE-MOD-28` com `3 planos`).
  3. Clicar na pílula `"Afeta 26 planos neste arquivo • Ver callsigns →"` da regra `SBRE-EXC-ADEP`.
  4. No modal aberto, rolar a lista e digitar um prefixo no campo `"Filtrar CALLSIGN..."`.
  5. Fechar o modal e clicar em `"← Voltar ao Tratamento"`.
- **Resultado esperado:**
  - O modal lista todos os CALLSIGNs distintos afetados (com badge `Nx` quando um indicativo aparece múltiplas vezes) e filtra em tempo real.
  - Ao voltar ao tratamento, a tela de resultados de `RPL315` permanece preservada.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0720 — Filtros rápidos de regras e modal "Gerenciar Regras" com cadeado
- **Objetivo:** Validar busca textual, filtros por tipo/impacto e comportamento do botão `"Gerenciar Regras"`.
- **Requisitos associados:** `RPL-RF-0620`, `RPL-RF-0640`
- **Prioridade:** Média
- **Pré-condições:** Usuário na tela de Consulta de Regras de `SBRE`.
- **Dados necessários:** Termos de busca: `KALUK`, `SBGL`, `EET`, `INEXISTENTE999`.
- **Procedimento:**
  1. Digitar `KALUK` na barra de pesquisa e confirmar que a regra `SBRE-MOD-08` é exibida.
  2. Limpar a busca e alternar entre os botões `Todas`, `Exclusão`, `Modificação` (e `Com impacto no RPL`, se houver arquivo tratado).
  3. Digitar `INEXISTENTE999` e confirmar mensagem amigável de lista vazia.
  4. Clicar no botão `"Gerenciar Regras"` (com ícone de cadeado no canto superior direito).
- **Resultado esperado:**
  - Busca e filtros atualizam os cards instantaneamente.
  - O botão `"Gerenciar Regras"` exibe ícone de cadeado SVG local e abre modal informando que criação/edição/exclusão pela interface está em implementação e futuramente exigirá autenticação.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0730 — Verificação técnica de `SimulateRule` (dry-run) e concorrência do `JSONRuleProvider`
- **Objetivo:** Verificar via execução da suíte automatizada Go que `engine.SimulateRule` não muta planos originais e que `JSONRuleProvider` opera com segurança concorrente.
- **Requisitos associados:** `RPL-RF-0630`, `RPL-RNF-0120`
- **Prioridade:** Média
- **Pré-condições:** Ambiente com Go 1.22 ou Docker (`golang:1.22-alpine`).
- **Dados necessários:** Testes unitários existentes em `backend/internal/engine/simulator_test.go` e `backend/internal/rules/declarative_test.go`.
- **Procedimento:**
  1. Executar no diretório `backend/`: `go test -v ./internal/engine -run TestSimulateRule` e `go test -v ./internal/rules -run TestJSONRuleProviderHotReloadAndConcurrency`.
  2. Opcionalmente executar com detector de corrida: `go test -race ./internal/rules ./internal/engine`.
- **Resultado esperado:**
  - Todos os testes de simulação *dry-run* (modificação, exclusão, imutabilidade dos planos originais e teste em arquivo real SBRE) e de concorrência/hot-reload são aprovados sem falhas nem *data races*.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

---

## 10. Casos de Teste — Faixa 0800 (Wiki Operacional Dinâmica)

### RPL-CT-0800 — Renderização de `wiki.md`, ausência de checklist e edição em tempo real no disco
- **Objetivo:** Validar conteúdo atualizado da Wiki Operacional, layout limpo sem botões `"A fazer"`/`"Feito!"` e leitura imediata de edições em disco sem reinício.
- **Requisitos associados:** `RPL-RF-0700`, `RPL-RI-0140`
- **Prioridade:** Média
- **Pré-condições:** Aplicação em execução; acesso ao arquivo `wiki.md` montado no volume de configuração.
- **Dados necessários:** Arquivo `wiki.md` padrão e uma linha temporária de teste para edição.
- **Procedimento:**
  1. Acessar `/wiki` pelo botão `"Wiki Operacional"` na barra superior.
  2. Conferir o conteúdo exibido nas 3 seções: (a) orientação do Nome do RPL como próximo da sequência do SAGITARIO; (b) orientação de download obrigatório apenas do `_CORRIGIDO.txt`; (c) montagem automática gráfica do pendrive na PLJ, sem menção a XTerm ou `/mnt`.
  3. Confirmar ausência total de botões `"A fazer"` ou `"Feito!"`.
  4. Adicionar uma linha temporária ao final de `wiki.md` no volume montado, recarregar `/wiki` no navegador **sem reiniciar o container** e, em seguida, reverter a linha temporária.
- **Resultado esperado:**
  - Títulos, listas numeradas/subitens, negrito, código inline, links e callout renderizam corretamente sem dependência externa.
  - A edição no disco aparece imediatamente após recarregar a página, atualizando o horário de `"Última atualização"`.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

---

## 11. Casos de Teste — Faixa 0900 (Armazenamento, Seed, Offline e Deploy)

### RPL-CT-0900 — Separação entre `TEMP_JOBS_DIR` (limpeza > 2h) e `DETALHADOS_DIR` (somente `_DETALHADO.txt`)
- **Objetivo:** Verificar que os 4 arquivos ficam apenas no diretório temporário e que o diretório persistente armazena exclusivamente `*_DETALHADO.txt` por FIR, preservando-o após expiração do job.
- **Requisitos associados:** `RPL-RF-0260`, `RPL-RF-0800`, `RPL-RI-0140`
- **Prioridade:** Alta
- **Pré-condições:** Ambiente local rodando via `docker compose up -d`.
- **Dados necessários:** Arquivo real `RPL_RVSM_SBRE_20261123_181422UTC.txt`.
- **Procedimento:**
  1. Processar o arquivo em `SBRE` informando `RPL315`.
  2. Inspecionar `./tmp_storage/<jobId>/` e confirmar presença dos 4 arquivos de saída e `meta.json`.
  3. Inspecionar `./detalhados/` e `./detalhados/SBRE/`.
  4. Para validar a expiração (> 2h), ajustar temporariamente `createdAt` em `meta.json` de um job de teste para 3 horas atrás e reiniciar o backend (ou executar `go test -v ./internal/storage`).
- **Resultado esperado:**
  - `./detalhados/` contém as 4 subpastas (`SBBS/`, `SBCW/`, `SBRE/`, `SBAZ/`).
  - `./detalhados/SBRE/` contém **exclusivamente** `RPL_RVSM_SBRE_20261123_181422UTC_DETALHADO.txt` (nenhum `_CORRIGIDO`, `_REMOVIDOS` ou `_ESTATISTICA`).
  - Job expirado é removido de `TEMP_JOBS_DIR` (download passa a retornar HTTP `404`), enquanto o arquivo em `./detalhados/SBRE/` permanece intacto.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0910 — Seed automático não-destrutivo de `rules.json`, `aerodromos.txt` e `wiki.md`
- **Objetivo:** Confirmar que na 1ª subida com volume de configuração vazio os arquivos padrão são copiados automaticamente e que arquivos previamente editados nunca são sobrescritos.
- **Requisitos associados:** `RPL-RF-0810`, `RPL-RNF-0130`, `RPL-RI-0140`
- **Prioridade:** Alta
- **Pré-condições:** Imagem `tratador_rpl_backend:latest` (ou `rpl-v2-backend:latest`) construída; diretório temporário vazio no host para simular volume de produção.
- **Dados necessários:** Diretório temporário vazio (ex.: `/tmp/teste-seed-config`).
- **Procedimento:**
  1. Subir um container efêmero do backend montando `/tmp/teste-seed-config:/opt/app/config/cindactas`.
  2. Verificar os arquivos criados em `/tmp/teste-seed-config` e os logs de inicialização.
  3. Editar `/tmp/teste-seed-config/wiki.md` adicionando um marcador personalizado e recriar o container com o mesmo volume.
  4. Conferir o conteúdo de `/tmp/teste-seed-config/wiki.md` após o segundo boot.
- **Resultado esperado:**
  - Na 1ª subida são copiados automaticamente `sbbs/rules.json`, `sbbs/aerodromos.txt`, `sbcw/rules.json`, `sbre/rules.json`, `sbre/aerodromos.txt`, `sbaz/rules.json` e `wiki.md`.
  - Na 2ª subida o marcador personalizado em `wiki.md` permanece 100% preservado.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0920 — Operação offline sem CDNs externas e limite de tamanho de upload
- **Objetivo:** Confirmar ausência total de chamadas a domínios externos de CDN no frontend e rejeição de uploads acima de `25 MiB`.
- **Requisitos associados:** `RPL-RNF-0110`, `RPL-RNF-0150`, `RPL-RNF-0180`
- **Prioridade:** Alta
- **Pré-condições:** Aplicação em execução; navegador com DevTools (aba Network).
- **Dados necessários:** Um arquivo `.txt` sintético maior que `25 MiB` (ex.: `26 MiB` gerado localmente).
- **Procedimento:**
  1. Navegar por todas as telas (`/`, `/cindacta/sbre`, `/cindacta/sbre/rules`, `/wiki` e `/cindacta/sbre/dashboard`) monitorando a aba Network.
  2. Tentar enviar o arquivo de `26 MiB` no upload de `SBRE`.
- **Resultado esperado:**
  - Nenhuma requisição é enviada a CDNs externas (Google Fonts, unpkg, jsdelivr, etc.); todos os ativos carregam do próprio host.
  - O envio acima de `25 MiB` é recusado com erro HTTP `400` e mensagem indicando o limite de 25 MB.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 

### RPL-CT-0930 — Empacotamento offline, atualização controlada no `gort` e verificação de saúde
- **Objetivo:** Validar geração do pacote `.tar.gz` com dupla tag, execução segura de `atualizar-rpl.sh`, isolamento de rede em `tratarpl.yml` e saúde da API.
- **Requisitos associados:** `RPL-RNF-0110`, `RPL-RNF-0160`, `RPL-RNF-0170`, `RPL-RI-0120`, `RPL-RI-0130`
- **Prioridade:** Alta
- **Pré-condições:** Acesso ao ambiente de build e, para validação final, ao servidor de produção/homologação `gort` com rede `rdecntrs-gort`.
- **Dados necessários:** Versão de pacote (ex.: `4.1`), `tratarpl.yml`, `scripts/export-prod.sh`, `scripts/atualizar-rpl.sh`.
- **Procedimento:**
  1. Na máquina de build, executar `./scripts/export-prod.sh 4.1` e conferir geração de `tratador_rpl_v4.1.tar.gz`.
  2. No servidor destino, copiar `tratador_rpl_v4.1.tar.gz`, `tratarpl.yml` e `atualizar-rpl.sh` e executar `./atualizar-rpl.sh tratador_rpl_v4.1.tar.gz`.
  3. Verificar que eventuais containers conflitantes com `VIRTUAL_HOST=rpl.tiop.cindacta3.intraer` foram removidos antes do `up -d`.
  4. Verificar que o `.tar.gz` foi removido somente ao final, que `rpl_backend` não expõe portas no host e que `GET /api/v1/health` (via `rpl_frontend` / proxy) retorna `{"status":"ok"}`.
- **Resultado esperado:**
  - Imagens `:4.1` e `:latest` carregadas offline sem acesso à internet.
  - Containers `rpl_frontend` e `rpl_backend` em estado `Up` (`restart: always`), respondendo em `http://rpl.tiop.cindacta3.intraer`.
  - Pacote `.tar.gz` removido automaticamente após sucesso.
- **Estado da execução:** `NÃO EXECUTADO`
- **Resultado obtido:** 
- **Data de execução:** 
- **Versão ou build testada:** 
- **Responsável pela execução:** 
- **Evidências:** 
- **Observações:** 
