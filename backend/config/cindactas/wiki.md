## 1 — Download do Arquivo de RPL no Portal CGNA (INTRAER)

1. Acessar o Portal do CGNA em [https://portal.cgna.intraer/sistemas/rpl](https://portal.cgna.intraer/sistemas/rpl).
2. Identificar o **RPL FUTURO** na cor verde e conferir a data de validade no título.
3. Clicar em **"BDR"** e selecionar o CPD do ACC correspondente à sua FIR.
4. Efetuar o download do arquivo `.zip` e descompactar o arquivo `.txt`.

## 2 — Upload, Validação e Tratamento do Arquivo RPL

1. Renomear o arquivo extraído no padrão `RPL_FIR_DATA.txt` (utilizando a data de ativação do RPL).
2. Selecionar o CINDACTA correspondente na página inicial da aplicação.
3. Selecionar o arquivo `.txt` e clicar em **"Fazer Upload"** para validar cabeçalho, FIR e integridade.
4. Após a validação, clicar no botão verde **"Tratar RPL"**, informar o **Nome do RPL** e confirmar.
   - O **Nome do RPL** preenchido deve ser o **próximo da sequência de RPLs tratados no SAGITARIO** (até 8 caracteres alfanuméricos, ex.: `RPL315`).
5. Efetuar o download do arquivo **`_CORRIGIDO.txt`** e salvá-lo no pendrive.

> **Orientação sobre os downloads:** Para a operação e importação no SAGITARIO, o único download necessário é o arquivo **corrigido** (`_CORRIGIDO.txt`). Os demais arquivos gerados (`_REMOVIDOS.txt`, `_ESTATISTICA.txt` e `_DETALHADO.txt`) só precisam ser baixados para fins de **conferência ou auditoria**.

## 3 — Inserção no SAGITARIO (Posição PLJ / GBDS)

1. Inserir o pendrive na posição **PLJ** (versão igual à cadeia operacional). A PLJ já conta com interface gráfica Linux que **monta o pendrive automaticamente** — basta conferir o caminho da montagem para informá-lo no passo de importação no GBDS.
2. Abrir o **GBDS** com credenciais cadastradas no SAGITARIO e selecionar a **Base de Dados** em vigor.
3. No menu lateral esquerdo, acessar **"Tratamento de RPL" → "Novo"**, informar o **próximo nome da sequência de RPLs** (mesmo nome utilizado no tratamento) e salvar.
4. Selecionar o RPL criado → **"Alterar"** → **Importar Dados ("Substituir")** → informar o caminho da montagem automática do pendrive no campo de substituição do RPL e selecionar o arquivo `_CORRIGIDO.txt`.
