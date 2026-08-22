# Tratamento do RPL ACCBS
## Arquivo principal: main.py

### CINDACTA III / Divisão Técnica
### Subdivisão de tecnologia da informação
### Seção de informática operacional
### (81) 2129-8293
#### Autor                 : João Santos <dossantosjbssj@fab.mil.br>
#### Manutenção    : Diego Varejão <varejaodfav@fab.mil.br>
#### Atualização   : 17/12/2023

----------------------------------------------------------------------
#### Este arquivo é um programa em Python que centraliza as regras e funções escritas para modificar o arquivo de plano de voo repetitivos no âmbito do Departamento de Controle do Espaço Aéreo. Após a execução deste programa, são gerados 5 arquivos:
- Arquivo de RPLs corrigidos 
  - Contém a listagem de RPLs que será inserida no SAGITARIO
- Arquivo de RPLs removidos
  - Contém todos os RPLs que foram REMOVIDOS da listagem original, para efeitos de conferência
- Arquivo de Estatísticas
  - Contém as quantidades de planos removidos e corrigidos, e em quais regras foram enquadrados
- Arquivo de Estatísticas detalhado
  - Contém especificamente os indicativos das aeronaves e a quantidade de planos de cada uma, separadas por regras
- Arquivo de informações resumido
  - Contém um resumo da execução da aplicação

#### **Este arquivo pertence ao diretório RPLSBBS, que também contém as seguintes dependências para execução:**
- A definição da classe RPL: **RPL.py**
- O arquivo de regras de exclusão e modificação: **rules_sbbs.py**
  
### Execução:
```Para executar o código e gerar os arquivos, será necessário colocar o diretório completo RPLSBBS/ e o arquivo de RPLs extraído do CGNA no mesmo diretório e executar o comando: `$ python RPLSBBS nomedoarquivo`.``` 

### Saída:
- Os 5 arquivos gerados serão criados no mesmo diretório onde o comando foi executado. Cada um deles será nomeado com o nome original do arquivo RPL do comando, acrescido da terminologia referente ao seu conteúdo, por exemplo:
  - nomedoarquivo_CORRIGIDOS.txt
  - nomedoarquivo_REMOVIDOS.txt
  - nomedoarquivo_INFO.txt
#
### Histórico

- v122023-0.1 06-12-2023, João Santos
  - Criação do Script referente à FIR-BS a partir do Script GERAL

