# Tratamento do RPL ACCRE
## Arquivo principal: main.py

### CINDACTA III / Divisão Técnica
### Subdivisão de tecnologia da informação
### Seção de informática operacional
### (81) 2129-8293
#### Autor                 : João Santos <dossantosjbssj@fab.mil.br>
#### Manutenção    : Diego Varejão <varejaodfav@fab.mil.br>
#### Atualização   : 12/12/2023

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

#### **Este arquivo pertence ao diretório RPLSBRE, que também contém as seguintes dependências para execução:**
- A definição da classe RPL: **RPL.py**
- O arquivo de regras de exclusão e modificação: **rules_sbre.py**
  
### Execução:
```Para executar o código e gerar os arquivos, será necessário colocar o diretório completo RPLSBRE/ e o arquivo de RPLs extraído do CGNA no mesmo diretório e executar o comando: `$ python RPLSBRE nomedoarquivo`.``` 

### Saída:
- Os 5 arquivos gerados serão criados no mesmo diretório onde o comando foi executado. Cada um deles será nomeado com o nome original do arquivo RPL do comando, acrescido da terminologia referente ao seu conteúdo, por exemplo:
  - nomedoarquivo_CORRIGIDOS.txt
  - nomedoarquivo_REMOVIDOS.txt
  - nomedoarquivo_INFO.txt
#
### Histórico

- v082023-0.3 03-08-2023, João Santos
  - Inserção da função que substitui o dígito A pelo dígito F no nível de vôo, para adequação ao SAGITARIO
  - Modificação do arquivo de estatísticas, para exibir a regra de remoção e de modificação
  - Modificação na saída do terminal, exibindo as quantidades de planos corrigidos
- v072023-0.2 13-07-2023, João Santos
  - Adição de regras de mudança de rotas
  - Adição de aeródromo SBCP como ADES não controlado por SBRE
  - Remoção de regras de mudança de rotas obsoletas
  - Criação das variáveis estatísticas
  - Criação do arquivo RPLRSVM_ESTATISTICA.txt
- v092023-0.1 06-09-2023, João Santos
  - Modificação das regras de inclusão de coordenadas, excluindo a condição da Matrícula da Aeronave
- v102023-0.2 11-10-2023, João Santos
  - Modificação das regras devido ao projeto Cardeal
  - Inserção da regra de exclusão SBGV
- v112023-0.3 17-11-2023, João Santos
  - Modificação da geração de um arquivo INFO contendo as saídas do script. 
  - Inserção do script dentro de um contexto web
  - Validação do tipo de arquivo, verificando se tratar de um arquivo do tipo RPLRVSM de acordo com o cabeçalho
- v122023-0.4 12-12-2023, João Santos
  - Criação da função remoção do "DCT" de todas as rotas
  - Criação da função de substituição do A por F para adequação ao SAGITARIO

