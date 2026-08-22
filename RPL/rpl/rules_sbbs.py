#!/usr/bin/python
# -*- coding: utf-8 -*-
# rules_sbre.py - Regras de Tratamento de RPL
#
# Autor         : João Santos <dossantosjbssj@fab.mil.br>
# Atualização   : 06/12/2023
#
# CINDACTA III / Divisão Técnica
# Subdivisão de tecnologia da informação
# Seção de informática operacional
# (81) 2129-8293
#
# ----------------------------------------------------------------------
# Este arquivo contém o conjunto de regras que serão submetidas a cada RPL
# de modo que satisfeitas as condições, o RPL seja removido ou modificado
# e seja possível sua liberação no SAGITARIO. As condições inseridas neste
# arquivo devem ser disponibilizadas por um Controlador de Tráfego Aéreo com
# perfil habilitado como GBDS, de modo a respeitar os acordos operacionais.
#
# ----------------------------------------------------------------------
# Histórico
# v122023-0.1, João Santos
#   - Criação do arquivo de regras que deverá ser importado na função Main
#   - Inserção da função que consulta as regras de Exclusão
#   - Inserção das regras de exclusão para o ACC-BS
#   - Inserção da função que consulta as regras de Modificação
#   - Inserção das regras de modificação para o ACC-BS

########################################################################
################# INÍCIO DA DECLARAÇÃO DE VARIÁVEIS ####################
########################################################################

exc_rules = []
exc_rules.append("ADEP não pertence à FIR-BS: ")
exc_rules.append("ADEP SBKP com saída fora da jurisdição do ACCBS: ")
exc_rules.append("ADEP SBSP com saída fora da jurisdição do ACCBS: ")
exc_rules.append("ADEP SBGR com saída fora da jurisdição do ACCBS: ")
exc_rules.append("ADEP SBCF com saída fora da jurisdição do ACCBS: ")
exc_rules.append("ADEP SBAR com saída fora da jurisdição do ACCBS: ")
exc_rules.append("ADEP SBRD com saída fora da jurisdição do ACCBS: ")
exc_rules.append("ADEP SBFI com saída fora da jurisdição do ACCBS: ")
exc_rules.append("ADEP SBDN com saída fora da jurisdição do ACCBS: ")
exc_rules.append("ADEP SBLO com saída fora da jurisdição do ACCBS: ")
exc_rules.append("ADEP SBGR/SBSP/SBKP com saída EGEVA: ")


#--------------------------------------------------------------------------------------------------------------

mod_rules = []
mod_rules.append("Substitui POSTA por NINDI -> ") #1
mod_rules.append("Insere RELAB entre PANAS e UZ16 -> ") #2
mod_rules.append("Remove o ponto MORPI da rota -> ") #3
mod_rules.append("Insere ERVOB na UZ4 entre PABES e TEGEP -> ") #4
mod_rules.append("Substitui MANDU por PULKU -> ") #5
mod_rules.append("Substitui ESLID por PUDKA na rota UM417 ESLID MATMO -> ") #6
mod_rules.append("Remove o ponto MILOL quando a rota for MILOL RORIP -> ") #7
mod_rules.append("Remove /N0260F160 SCB290025/N0260F170 da rota e insere /N0260F170 -> ") #8
mod_rules.append("Substitui EET/SBRF por EET/SBRE -> ") #9
mod_rules.append("Substitui a rota GILNI LUVSU pela rota GIMPO DOKRA 1733S04633W -> ") #10
mod_rules.append("Substitui IFR GILNI por REINA ENSIG -> ") #11
mod_rules.append("Insere POSMU entre KADOR e XUXUG -> ") #12
mod_rules.append("Em ADEP SBSP/SBKP/SBGR e SID GERTU, remove EET SBCW e SBBS -> ") #13
mod_rules.append("Em ADEP SBSP/SBKP/SBGR e SID LOKAR, remove EET SBCW e SBBS -> ") #14
mod_rules.append("Em ADEP SBSP/SBKP/SBGR e SID NUXEL, remove EET SBCW e SBBS -> ") #15
mod_rules.append("Em ADEP SBSP/SBKP/SBGR e SID OBLUG, remove EET SBCW e SBBS -> ") #16
mod_rules.append("Em ADEP SBSP/SBKP/SBGR e SID VUMEV, remove EET SBCW e SBBS quando houver 3 EET -> ") #17

                                            #######################################
                                            ###REGRAS DE EXCLUSÃO - CINDACTA III###
                                            #######################################
import re

def exclude_rules(rpl):
        
# REMOVE OS VOOS QUE NÃO DECOLAM DE AERODROMOS CONTROLADOS POR SBBS
    aerodromos = []
    
    print
    with open('RPLSBBS/aerodromos.txt', 'r') as file:
        for linha in file:
            aerodromo = linha.strip()
            aerodromos.append(aerodromo)
        
    if (rpl.adep not in aerodromos):
        return True, 0
            
# REMOVE OS VOOS QUE DECOLAM DE SBKP COM JURISDIÇÃO DE SBCW / SBRE / SBAZ
    if rpl.adep == "SBKP" and ( rpl.ades == "SBVT" or rpl.ades == "SBFI" or rpl.ades == "SBDN" or rpl.ades == "SBPA" or rpl.ades == "SBJV" or rpl.ades == "SBCR" or rpl.ades == "SBNF" or rpl.ades == "SBFL" or rpl.ades == "SBCT" or rpl.ades == "SBJA" or rpl.ades == "SBPG"  or rpl.ades == "SBRJ"  or rpl.ades == "SBMG"  or rpl.ades == "SBTD"  or rpl.ades == "SBCG"  or rpl.ades == "SSGG" or rpl.ades == "SNCP"  or rpl.ades == "SBGL"  or rpl.ades == "SBCX"  or rpl.ades == "SBCP"  or rpl.ades == "SBCH" or rpl.ades == "SBLO"  or rpl.ades == "SBCA"  or rpl.ades == "SBPF"  or rpl.ades == "SBPP"  or rpl.ades == "SBDB"):
        return True, 1

# REMOVE OS VOOS QUE DECOLAM DE SBSP COM JURISDIÇÃO DE SBCW / SBRE / SBAZ
    if rpl.adep == "SBSP" and ( rpl.ades == "SBVT" or rpl.ades == "SBFI" or rpl.ades == "SBDN" or rpl.ades == "SBPA" or rpl.ades == "SBJV" or rpl.ades == "SBNF" or rpl.ades == "SBFL" or rpl.ades == "SBCT" or rpl.ades == "SBJA" or rpl.ades == "SBRJ"  or rpl.ades == "SBMG" or rpl.ades == "SBCG" or rpl.ades == "SBGL"  or rpl.ades == "SBCX" or rpl.ades == "SBLO"  or rpl.ades == "SBDB"  or rpl.ades == "SBZM"  or rpl.ades == "SBJR"  or rpl.ades == "SSLB"):
        return True, 2
    
# REMOVE OS VOOS QUE DECOLAM DE SBGR COM JURISDIÇÃO DE SBCW / SBRE / SBAZ
    if rpl.adep == "SBGR" and ( rpl.ades == "SBVT" or rpl.ades == "SBFI" or rpl.ades == "SBDN" or rpl.ades == "SBPA" or rpl.ades == "SBJV" or rpl.ades == "SBNF" or rpl.ades == "SBFL" or rpl.ades == "SBCT" or rpl.ades == "SBJA" or rpl.ades == "SBRJ"  or rpl.ades == "SBMG" or rpl.ades == "SBCG" or rpl.ades == "SBGL"  or rpl.ades == "SBCX" or rpl.ades == "SBLO"  or rpl.ades == "SBPF"  or rpl.ades == "SBZM"  or rpl.ades == "SGAS"  or rpl.ades == "SBCA" or rpl.ades == "SBCH" or rpl.ades == 'SBNM' or rpl.ades == 'SBPK'):
        return True, 3
    
# REMOVE OS VOOS QUE DECOLAM DE SBCF COM JURISDIÇÃO DE SBCW / SBRE / SBAZ
    if rpl.adep == "SBCF" and ( rpl.ades == "SBRJ" or rpl.ades == "SBCB" or rpl.ades == "SBGL" or rpl.ades == "SBZM"):
        return True, 4
    
# REMOVE OS VOOS QUE DECOLAM DE SBAR COM JURISDIÇÃO DE SBCW / SBRE / SBAZ
    if rpl.adep == "SBAR" and ( rpl.ades == "SBCF"):
        return True, 5

# REMOVE OS VOOS QUE DECOLAM DE SBRD COM JURISDIÇÃO DE SBCW / SBRE / SBAZ
    if rpl.adep == "SBRD" and ( rpl.ades == "SBKP"):
        return True, 6
    
# REMOVE OS VOOS QUE DECOLAM DE SBFI COM JURISDIÇÃO DE SBCW / SBRE / SBAZ
    if rpl.adep == "SBFI" and ( rpl.ades == "SBSP"):
        return True, 7    

# REMOVE OS VOOS QUE DECOLAM DE SBDN COM JURISDIÇÃO DE SBCW / SBRE / SBAZ
    if rpl.adep == "SBDN" and ( rpl.ades == "SBSP" or rpl.ades == 'SBGR'):
        return True, 8

# REMOVE OS VOOS QUE DECOLAM DE SBDN COM JURISDIÇÃO DE SBCW / SBRE / SBAZ
    if rpl.adep == "SBLO" and ( rpl.ades == "SBKP"):
        return True, 9
    
# REMOVE OS VOOS QUE DECOLAM DE SBSP/SBGR/SBKP COM SAÍDA EGEVA
    if (rpl.adep == "SBSP" or rpl.adep == "SBGR" or rpl.adep == "SBKP") and "EGEVA" in rpl.rota:
        return True, 10    

# CASO NÃO OBEDEÇA NENHUMA CONDIÇÃO, NÃO REMOVER   
    else:
        return False, None    
    
                                            ########################################
                                            ###REGRAS DE MODIFICAÇÃO - CINDACTA I###
                                            ########################################
                                                
def modify_rules(rpl):     
       
# SUBSTITUI POSTA POR NINDI
    if ("POSTA" in rpl.rota):
        index = rpl.rota.index("POSTA")                                
        fixo = "NINDI"
        rpl.rota.insert(index, fixo)
        rpl.rota.remove("POSTA")        
        return True, 0
        
# INSERE FIXO RELAB ENTRE PANAS E UZ16   
    if ("PANAS" in rpl.rota and "UZ16" in rpl.rota) and "RELAB" not in rpl.rota:
        index = rpl.rota.index("UZ16")                                
        fixo = "RELAB"
        rpl.rota.insert(index, fixo)                             
        return True, 1
        
# REMOVE MORPI 
    if ("MORPI" in rpl.rota):       
        rpl.rota.remove("MORPI")                                               
        return True, 2
        
# INSERE FIXO NO MEIO DA UZ4
    regex_rota = any(rpl.rota[i:i+3] == ["PABES", "UZ4", "TEGEP"] for i in range(len(rpl.rota) - 2))
    if regex_rota:
        index = rpl.rota.index("UZ4")
        fixo = "UZ4 ERVOB"
        rpl.rota.insert(index, fixo)
        return True, 3
    
# SUBSTITUI MANDU POR PULKU     
    if ("MANDU" in rpl.rota):
        index = rpl.rota.index("MANDU")                                
        fixo = "PULKU"
        rpl.rota.insert(index, fixo)
        rpl.rota.remove("MANDU")     
        return True, 4
                            
# SUBSTITUI ESLID POR PUDKA NA ROTA UM417 ESLID MATMO
    regex_rota = any(rpl.rota[i:i+3] == ["UM417", "ESLID", "MATMO"] for i in range(len(rpl.rota) - 2))
    if regex_rota:
        index = rpl.rota.index("ESLID")
        fixo = "PUDKA"
        rpl.rota.insert(index, fixo)
        rpl.rota.remove("ESLID")     
        return True, 5
                        
# REMOVE MILOL QUANDO A ROTA FOR MILOL RORIP
    regex_rota = any(rpl.rota[i:i+2] == ["MILOL", "RORIP"] for i in range(len(rpl.rota) - 1))
    if regex_rota:        
        rpl.rota.remove("MILOL")          
        return True, 6
                        
# SUBSTITUI /N0260F160 SCB290025/N0260F170 POR APENAS /N0260F170
    if("SCB290025/N0260F170" in rpl.rota):        
        del rpl.rota[:]
        rpl.rota.insert(0,"/N0260F170" + " LOKAR")                                 
        return True, 7

# SUBSTITUI EET/SBRF POR EET/SBRE       
    for i in range(len(rpl.eet[0])):
        if rpl.eet[0][i] == 'SBRF':            
            rpl.eet[0][i] = 'SBRE' 
            rpl.remove_eet("SBRF")                   
            return True, 8
                    
# SUBSTITUI ROTA
# ROTA ORIGINAL: GILNI LUVSU
# ROTA MODIFICADA: GIMPO DOKRA 1733S04633W
    regex_rota = any(rpl.rota[i:i+2] == ["GILNI", "LUVSU"] for i in range(len(rpl.rota) - 1))    
    if(regex_rota):                                        
        index = rpl.rota.index("GILNI")                                
        nova_rota = "GIMPO DOKRA 1733S04633W"
        rpl.rota.insert(index, nova_rota)                                                     
        rpl.rota.remove("GILNI")
        rpl.rota.remove("LUVSU")
        return True, 9
                        
# SUBSTITUI IFR GILNI POR REINA ENSIG
    regex_rota = any(rpl.rota[i:i+2] == ["IFR", "GILNI"] for i in range(len(rpl.rota) - 1))    
    if (regex_rota):                            
        index = rpl.rota.index("IFR")                                
        rota_nova = "REINA ENSIG"
        rpl.rota.insert(index, rota_nova)                                                         
        rpl.rota.remove("IFR")
        rpl.rota.remove("GILNI")
        return True, 10
                
# INSERE POSMU ENTRE KADOR E XUXUG
    regex_rota = any(rpl.rota[i:i+2] == ["KADOR", "XUXUG"] for i in range(len(rpl.rota) - 1))    
    if (regex_rota):                            
        index = rpl.rota.index("XUXUG")                                
        fixo = "POSMU"
        rpl.rota.insert(index, fixo)        
        return True, 11
    
# REMOVE EET SBCW E SBBS, QUANDO A SAÍDA FOR GERTU MANTÉM APENAS SBAZ QUANDO HOUVER
    if ((rpl.adep == "SBGR" or rpl.adep == "SBKP" or rpl.adep =="SBSP") and "GERTU" in rpl.rota) and len(rpl.eet[0])>1:                
        if (rpl.eet[0][0] == "SBCW" and rpl.eet[0][1] == "SBBS"):
            rpl.remove_eet("SBCW")
            rpl.remove_eet("SBBS")            
        elif(rpl.eet[0][0] == "SBBS"):
            rpl.remove_eet("SBBS")        
        return True, 12

# REMOVE EET SBCW E SBBS, QUANDO A SAÍDA FOR LOKAR MANTÉM APENAS SBAZ QUANDO HOUVER
    if ((rpl.adep == "SBGR" or rpl.adep == "SBKP" or rpl.adep =="SBSP") and "LOKAR" in rpl.rota) and len(rpl.eet[0])>1:
        rpl.remove_eet("SBCW")
        rpl.remove_eet("SBBS")
        return True, 13
    
# REMOVE EET SBCW E SBBS, QUANDO A SAÍDA FOR NUXEL MANTÉM APENAS SBRE QUANDO HOUVER
    if ((rpl.adep == "SBGR" or rpl.adep == "SBKP" or rpl.adep =="SBSP") and "NUXEL" in rpl.rota) and len(rpl.eet[0])>1:
        if("SBCW" in rpl.eet[0]):
            rpl.remove_eet("SBCW")
        if("SBBS" in rpl.eet[0]):
            rpl.remove_eet("SBBS")        
        return True, 14
        
# REMOVE EET SBCW E SBBS, QUANDO A SAÍDA FOR OBLUG MANTÉM APENAS SBCW QUANDO FOR O ÚLTIMO
    if ((rpl.adep == "SBGR" or rpl.adep == "SBKP" or rpl.adep =="SBSP") and "OBLUG" in rpl.rota) and len(rpl.eet[0])>1:
        if(len(rpl.eet[0])>2):
            novo_eet = [[rpl.eet[0][-1]], [rpl.eet[1][-1]]]           
            rpl.remove_eet("SBCW")
            rpl.remove_eet("SBBS")
            rpl.eet = novo_eet            
        else:
            rpl.remove_eet("SBCW")
            rpl.remove_eet("SBBS")
        return True, 15
        
# REMOVE EET SBCW E SBBS, QUANDO A SAÍDA FOR VUMEV MANTÉM APENAS SBRE QUANDO FOR O ÚLTIMO
    if ((rpl.adep == "SBGR" or rpl.adep == "SBKP" or rpl.adep =="SBSP") and "VUMEV" in rpl.rota) and len(rpl.eet[0])>2:
        rpl.remove_eet("SBCW")
        rpl.remove_eet("SBBS")        
        return True, 16    
        
    else:
        return False, None

        