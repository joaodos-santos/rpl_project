#Para informações detalhadas sobre o histórico e funcionalidades, 
#Consulte o arquivo readme_mainpy.md neste diretório.

########################################################################
################# INÍCIO DA DECLARAÇÃO DE VARIÁVEIS ####################
########################################################################

#Integer
processados=0
totalRemv=0
totalMod=0
itera=0
array_remv_index = 0
array_modif_index = 0
h=0

#String
script_regional = "SBCW"
mensagem_info = ""

#Array / List
countRemv= {}
countModif= {}
rplarray = []
contagens = {}

#Boolean
excluded = False
modified = False

########################################################################
################## FIM DA DECLARAÇÃO DE VARIÁVEIS ######################
########################################################################

import sys
import re
from rpl import RPL
from rpl.FIR import FIR
from rpl.rules_sbcw import exclude_rules, modify_rules    
from rpl.rules_sbcw import mod_rules, exc_rules 

########################################################################
###################### LEITURA DO ARQUIVO RPL ##########################
########################################################################

try:
    with open(sys.argv[1]) as rvsm:
        rvsm_data = rvsm.readlines()
                
        # Padrão para procurar a expressão do cabeçalho "RPL RVSM {NOME} - {DD/MM/AA}"
        padrao = re.compile(r'RPL RVSM (\w+) - (\d{2}/\d{2}/\d{2})')
        # Padrão de conferência se já houve correção "CORRIGIDO AUTOMATICAMENTE"
        padrao2 = re.compile(r'CORRIGIDO AUTOMATICAMENTE')
		
        regional = None #confere o regional do arquivo
        data = None     #confere a data do arquivo

        for line in rvsm_data:
            match = padrao.search(line)                        
            if match:
                regional, data = match.groups()
                break
        for line in rvsm_data:
            match2 = padrao2.search(line)
            if match2:
                mensagem_info = f"Este arquivo já passou por tratamento anteriormente!"
                break
                        
        if(regional == None):
            mensagem_erro = f"Arquivo não é um arquivo RPL-RVSM válido. Efetue o download no Portal do CGNA"
            sys.stderr.write(mensagem_erro)
            sys.exit(1)  # Saída 1 indica um erro, exibindo a mensagem acima
        else:                        
            fir = FIR(regional)                     
                
        if script_regional != regional:
            mensagem_erro = f"Arquivo RPL referente à FIR {regional}. Acesse a página do Regional correspondente ou utilize um arquivo RPL da FIR {script_regional}"
            sys.stderr.write(mensagem_erro)
            sys.exit(1)  # Saída 1 indica um erro, exibindo a mensagem acima
        rvsm.seek(0)
        header = rvsm.readlines()[:3]
        header.append("@----!!!!!!!----CORRIGIDO AUTOMATICAMENTE----!!!!!!!----\r\n")
        lidos = 0
        i = 0
        rpls = []
        pos = 0

##############################
#VERIFICA ONDE INICIAM OS RPL#
##############################

        for a in rvsm_data:
            if a[0] == "#":
                break
            pos += 1

#Limita até a ultima linha de cabeçalho

        pos -= 1

####################################################
#EXCLUI AS LINHAS DE CABEÇALHO DO BUFFER DE LEITURA#
####################################################

        while pos >= 0:
            rvsm_data.pop(pos)
            pos -= 1

###########################################
#CRIA OS OBJETOS RPL CONFORME LÊ O ARQUIVO#
###########################################

        for line in rvsm_data:
            if i == 0:
                RPLi = RPL.RPL()
            RPLi.linha[i] = line
            i = i + 1
            if i == 4:
                rpls.append(RPLi)
                lidos +=1
                i = 0
except IOError:
    print ("Arquivo "+sys.argv[1]+" nao encontrado.")
    sys.exit()

########################
#PROCESSAMENTO DE DADOS#
########################

for rpl in rpls:        

#Processa rpls, prepara para tratamento

    rpl.separa_linha2()
    rpl.velfl()
    rpl.acerta_pbn()    
    rpl.mudaAF()
        
    if(len(rpl.rota)) >= 3:                
        rpl.removeDCT()
        
                                            ########################
                                            ###REGRAS CINDACTA II###
                                            ########################
                                                      
    excluded, array_remv_index= exclude_rules(rpl)        

    if(excluded):                
        rpl.remove()
        rpl.regraEx = array_remv_index+1                                                        
        countRemv[array_remv_index] = countRemv.get(array_remv_index, 0) + 1
        totalRemv +=1    
    else:
        modified, array_modif_index = modify_rules(rpl)                                           
        if(modified):
            rpl.estado = 'M'
            rpl.regraMod = array_modif_index+1                        
            countModif[array_modif_index] = countModif.get(array_modif_index, 0) + 1
            totalMod += 1

                                            ########################
                                            ####ARQUIVOS GERADOS####
                                            ########################

#__________________________________________ARQUIVO DE PLANOS CORRIGIDOS__________________________________________#
out = sys.argv[1].split('.txt')[0]+"_CORRIGIDO.txt"
with open(out,'w') as escreve:
    for heading in header:
        escreve.write(heading)
    for plano in rpls:
        if plano.estado != 'R':                        
            escreve.write(plano.rpl())
            processados +=1
                              
#__________________________________________ARQUIVO DE PLANOS REMOVIDOS__________________________________________#
out = sys.argv[1].split('.txt')[0]+"_REMOVIDOS.txt"
with open(out,'w') as escreve:
    for heading in header:
        escreve.write(heading)
    for plano in rpls:
        if plano.estado == 'R':
            escreve.write(plano.rpl())

#__________________________________________ARQUIVO DE ESTATÍSTICAS__________________________________________#
out = sys.argv[1].split('.txt')[0]+"_ESTATISTICA.txt"
with open(out, 'w') as escreve:
    
    escreve.write("-----------------Remoções: "+"\n")
    for i in range(len(exc_rules)):                                    
        escreve.write(exc_rules[i]+str(countRemv.get(i,0)) +"\n")
    escreve.write("Total de remoções: "+str(totalRemv)+"\n\n")
    escreve.write("-----------------Modificação devido a acordos operacionais ou pontos de HANDOFF:\n") 
    for i in range(len(mod_rules)):                      
        escreve.write(mod_rules[i]+str(countModif.get(i,0)) +"\n")
    escreve.write("Total de modificações: "+str(totalMod)+"\n\n")
    escreve.write("-----------------Total de Planos a serem inseridos:\n")
    escreve.write("Total de Planos no RPL CORRIGIDO: " + str(processados))  

#__________________________________________ARQUIVO DE ESTATÍSTICAS DETALHADO__________________________________________#
out = sys.argv[1].split('.txt')[0]+"_DETALHADO.txt"
with open(out, 'w') as escreve:
    
    escreve.write("-----------------Remoções: "+"\n")
    for i in range(len(exc_rules)):
        escreve.write(exc_rules[i] +str(countRemv.get(i,0)) + "\n")

        rplarray = []  # Reinicializando rplarray para cada exc_rules[i]
        for rpl in rpls:
            if rpl.estado == 'R' and rpl.regraEx == (h + 1):
                rplarray.append(rpl.matricula)

        rplarray.sort()

        contagens = {}  # Reinicializando contagens para cada exc_rules[i]
        for string in rplarray:
            if string in contagens:
                contagens[string] += 1
            else:
                contagens[string] = 1

        for string, contagem in contagens.items():
            escreve.write(string + " - " + str(contagem) + " planos\n")
                
        h += 1  # Incrementando x após cada exc_rules[i]
                
    escreve.write("Total de remoções: "+str(totalRemv)+"\n\n")
    escreve.write("-----------------Modificação devido a acordos operacionais ou pontos de HANDOFF:"+"\n") 
    h=0
    for i in range(len(mod_rules)):
        escreve.write(mod_rules[i]+str(countModif.get(i,0)) +"\n")

        rplarray = []  # Reinicializando rplarray para cada exc_rules[i]
        for rpl in rpls:
            if rpl.estado == 'M' and rpl.regraMod == (h + 1):
                rplarray.append(rpl.matricula)

        rplarray.sort()

        contagens = {}  # Reinicializando contagens para cada exc_rules[i]
        for string in rplarray:
            if string in contagens:
                contagens[string] += 1
            else:
                contagens[string] = 1

        for string, contagem in contagens.items():
            escreve.write(string + " - " + str(contagem) + " planos\n")
                
        h += 1  # Incrementando x após cada exc_rules[i]
    escreve.write("Total de Modificações: "+str(totalMod)+"\n\n")
    
    escreve.write("-----------------INDICATIVOS PROCESSADOS COM SUA RESPECTIVA QUANTIDADE:\n")
    h = 0
    for rpl in rpls:
        if rpl.estado != 'R':
            rplarray.append(rpl.matricula)
            h += 1

        rplarray.sort()

        contagens = {}  # Reinicializando contagens 
    for string in rplarray:
        if string in contagens:
            contagens[string] += 1
        else:
            contagens[string] = 1

    for string, contagem in contagens.items():
        escreve.write(string + " - " + str(contagem) + " planos\n")
    escreve.write("Total de Planos no RPL: " + str(h))

#__________________________________________ARQUIVO RESUMIDO__________________________________________#
out = sys.argv[1].split('.txt')[0]+"_INFO.txt"
with open(out,'w') as escreve:        
    escreve.write   ("\n"+mensagem_info+
                   "\nRPL: "+regional + " - " + data +
                    "\nPlanos Lidos: "+str(lidos) +
                    "\nPlanos Removidos: "+str(totalRemv) +
                    "\nPlanos Modificados: "+str(totalMod) +
                    "\nPlanos Resultantes: "+str(processados))