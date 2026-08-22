#!/usr/bin/python
# -*- coding: utf-8 -*-
# rules_sbcw.py - Regras de Tratamento de RPL
#
# Autor         : João Santos <dossantosjbssj@fab.mil.br>
# Atualização   : 29/11/2023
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
# v112023-0.1, João Santos
#   - Criação do arquivo de regras que deverá ser importado na função Main
#   - Inserção da função que consulta as regras de Exclusão
#   - Inserção das regras de exclusão para o ACC-CW
#   - Inserção da função que consulta as regras de Modificação
#   - Inserção das regras de modificação para o ACC-CW

########################################################################
################# INÍCIO DA DECLARAÇÃO DE VARIÁVEIS ####################
########################################################################

exc_rules = []
exc_rules.append("Contém GERTU na rota: ")
exc_rules.append("Contém UKBER na rota: ")
exc_rules.append("Contém VUMEV na rota: ")
exc_rules.append("Decola de SBCF pela UZ21: ")
exc_rules.append("Decola de SBCF para SBFZ, SBSO ou SBFI: ")
exc_rules.append("Decola de SBKP para SBSR, SBPS, SBML, SBAU, SBUL ou SBAE: ")
exc_rules.append("Decola de SBSP para SBJP, SBSG, SBIP, SBRF, SBCF, SBFZ, SBMK ou SBAR: ")
exc_rules.append("Decola de SBGO para SBGR: ")
exc_rules.append("Decola de SBRP para SBRJ: ")
exc_rules.append("Decola de SBGR para SBRF, SBJE, SBMK, SBCF, SBJU, SBFZ, SBTE, SBPL: ")
exc_rules.append("Decola de SBBR para SBSP, SBSG: ")
exc_rules.append("Decola de SBGO, SBUL ou SBSR para SBSP: ")
exc_rules.append("Decola de SBPS para SBPA: ")
exc_rules.append("Decola de SBCY para SBCG: ")
exc_rules.append("Decola de SBCA para SBSP: ")
#exc_rules.append("Decola de SBMG para SBSP: ")
exc_rules.append("Decola de SBAU para SBSP: ")

#--------------------------------------------------------------------------------------------------------------

mod_rules = []
mod_rules.append("Insere ESILO caso possua na rota UZ65, antes de EDMOX ou ANSOK -> ")
mod_rules.append("Em ADEP SBNM, substitui MOXAP por KEKAR -> ")
mod_rules.append("Em ADEP SBCG via UZ42 remove ZARES, insere NEVKU e EETSBCW -> ")
mod_rules.append("Caso LOKAR na rota, inserir coordenada antes -> ")
mod_rules.append("Em ADEP SBKP e ADES SBTG remove OBLUG -> ")
mod_rules.append("Em ADEP SBCG e ROTA contém UZ63 remove UZ63 -> ")
mod_rules.append("Em ADEP SBGL e ADES SBRF, subsitui o EETSBBS por EETSBRF -> ")
mod_rules.append("Em ADEP SBDN e ADES SBSP, REMOVE O EETSBCW -> ")
mod_rules.append("Em ADEP SBGL e ADES SBRF, REMOVE O EETSBBS -> ")
mod_rules.append("Em ADEP SBLO e ADES SBPS, e ainda a rota iniciar por AKTIT, insere ESILO após UZ65 -> ")
mod_rules.append("Em ADEP SBCX e ADES SBFL remove ITBAX -> ")
mod_rules.append("Em ADEP SBFI e ADES SBMO modifica rota e estimados -> ")
mod_rules.append("Em ADEP SBSP e ADES SBFI modifica estimados -> ")
mod_rules.append("Em ADEP SBCG e ADES SBGO e rota inicia por UM544 insere CREMA -> ")
mod_rules.append("Em ADEP SBCT e ADES SBFL se a rota for apenas W48, insere ARVIS e PANIR -> ")
mod_rules.append("Em ADES SBPA e ARPEP estiver na rota, substitui por W18 DOGPA -> ")
mod_rules.append("Em ADES SBSP e rota contém PUMUS UTLOT, substitui por este trecho por ANSOK -> ")
mod_rules.append("Em ADEP SBSM e ADES SBFL se a rota contém TOPIL, remove TOPIL -> ")
mod_rules.append("Em ADEP SBFL e ADES SBSM se a rota contém A309, insere ARVUS antes de A309 -> ")
mod_rules.append("Em ADEP SBPK e ADES SBFL se a rota contém A309, insere ARVUS depois de A309 -> ")
mod_rules.append("Em ADEP SBNM e ADES SBFL se a rota contém MADKI, remove MADKI -> ")
mod_rules.append("Em ADEP SBFL e ADES SBSP se a rota contém Z47, remove Z47 -> ")
mod_rules.append("Em ADEP SBCF e ADES SBJR se a rota contém IRAXO, substitui toda rota por 2015S04332W MCA 2259S04240W/N0155VFR VFR REA -> ")
mod_rules.append("Em ADEP SBCR e ADES SBKP se a rota contém UTLOT, substitui por PAKAT -> ")
mod_rules.append("Em ADEP SBCG e ADES SBKP ou ADES SBSP se a rota contém UTLOT, substitui por PAKAT -> ")
mod_rules.append("Em ADEP SBGL e ADES SBSP, REMOVE O EETSBSP -> ")
mod_rules.append("Em ADEP SBFL e ADES SBCH, insere o fixo USTUN -> ")

#--------------------------------------------------------------------------------------------------------------

#Regex
import re
ukbevRegex = r"UKBEV.*"
gertuRegex = r"GERTU.*"
vumevRegex = r"VUMEV.*"
iraxoRegex = r"IRAXO.*"

                                            ######################################
                                            ###REGRAS DE EXCLUSÃO - CINDACTA II###
                                            ######################################

def exclude_rules(rpl):
        
# REMOVE OS VOOS QUE POSSUEM O FIXO GERTU NA ROTA
    if any(re.search(gertuRegex, s)for s in rpl.rota):					
        return True, 0
            
# REMOVE OS VOOS QUE POSSUEM O FIXO UKBEV NA ROTA
    if any(re.search(ukbevRegex, s)for s in rpl.rota):					
        return True, 1

# REMOVE OS VOOS QUE POSSUEM O FIXO VUMEV NA ROTA
    if any(re.search(vumevRegex, s)for s in rpl.rota):					
        return True, 2
    
# REMOVE OS VOOS QUE DECOLAM DE SBCF PELA UZ21
    if rpl.adep == "SBCF" and "UZ21" in rpl.rota:			
        return True, 3

# REMOVE OS VOOS QUE DECOLAM DE SBCF PARA SBFZ
    if rpl.adep == "SBCF" and (rpl.ades == "SBSP" or rpl.ades == "SBFZ" or rpl.ades == "SBFI"):			
        return True, 4

# REMOVE OS VOOS QUE DECOLAM DE SBKP para SBSR, SBPS, SBML, SBAU ou SBAE
    if rpl.adep == "SBKP" and (rpl.ades == "SBSR" or rpl.ades == "SBPS" or rpl.ades == "SBML" or rpl.ades == "SBAU" or rpl.ades == "SBAE" or rpl.ades == "SBUL"):		
        return True, 5
    
# REMOVE OS VOOS QUE DECOLAM DE SBSP para SBJP, SBIP ou SBAR
    if rpl.adep == "SBSP" and (rpl.ades == "SBJP" or rpl.ades == "SBCF" or rpl.ades == "SBFZ" or rpl.ades == "SBRF" or rpl.ades == "SBIP" or rpl.ades == "SBAR" or rpl.ades == "SBSG" or rpl.ades == "SBGR" or rpl.ades == "SBMK"):		
        return True, 6

# REMOVE OS VOOS QUE DECOLAM DE SBGO para SBGR
    if (rpl.adep == "SBGO") and rpl.ades == "SBGR":		
        return True, 7

# REMOVE OS VOOS QUE DECOLAM DE SBRP PARA SBRJ
    if (rpl.adep == "SBRP" and rpl.ades == "SBRJ"):		
        return True, 8

# REMOVE OS VOOS QUE DECOLAM DE SBGR PARA SBRF, SBJE, SBMK, SBCF, SBJU, SBFZ, SBTE, SBPL
    if (rpl.adep == "SBGR" and (rpl.ades == "SBRF" or rpl.ades == "SBJE" or rpl.ades == "SBMK" or rpl.ades == "SBCF" or rpl.ades == "SBJU" or rpl.ades == "SBFZ" or rpl.ades == "SBTE" or rpl.ades == "SBPL")):		
        return True, 9

# REMOVE OS VOOS QUE DECOLAM DE SBBR PARA SBSP E SBSG
    if (rpl.adep == "SBBR" and (rpl.ades == "SBSP" or rpl.ades == "SBSG")):		
        return True, 10
    
# REMOVE OS VOOS QUE DECOLAM DE SBGO, SBUL OU SBSR PARA SBPS
    if (rpl.adep == "SBGO" or rpl.adep == "SBSR" or rpl.adep == "SBUL") and rpl.ades == "SBSP":		
        return True, 11
    
# REMOVE OS VOOS QUE DECOLAM DE SBPS PARA SBPA
    if (rpl.adep == "SBPS" and rpl.ades == "SBPA"):		
        return True, 12

# REMOVE OS VOOS QUE DECOLAM DE SBCY PARA SBCG
    if (rpl.adep == "SBCY" and rpl.ades == "SBCG"):		
        return True, 13

# REMOVE OS VOOS QUE DECOLAM DE SBCA PARA SBSP
    if (rpl.adep == "SBCA" and rpl.ades == "SBSP"):		
        return True, 14
    
# REMOVE OS VOOS QUE DECOLAM DE SBMG PARA SBSP  // REGRA RETIRADA A PEDIDO DO SO DHEIN EM 22/04/2025
#    if (rpl.adep == "SBMG" and rpl.ades == "SBSP"):		
#        return True, 15
        
# REMOVE OS VOOS QUE DECOLAM DE SBAU PARA SBSP
    if (rpl.adep == "SBAU" and rpl.ades == "SBSP"):		
        return True, 15
    
# CASO NÃO OBEDEÇA NENHUMA CONDIÇÃO, NÃO REMOVER   
    else:
        return False, None    
    
                                            #########################################
                                            ###REGRAS DE MODIFICAÇÃO - CINDACTA II###
                                            #########################################
                                               
def modify_rules(rpl):     
       
# INSERE ESILO ENTRE A UZ65 E EDMOX OU ANSOK
    if "UZ65" in rpl.rota and ("EDMOX" or "ANSOK") in rpl.rota:       
        if "EDMOX" in rpl.rota:
            if rpl.rota.index("EDMOX") == rpl.rota.index("UZ65") + 1:
                rpl.rota.insert(rpl.rota.index("UZ65") + 1,"ESILO")
                return True, 0
        if "ANSOK" in rpl.rota:
            if rpl.rota.index("ANSOK") == rpl.rota.index("UZ65") + 1:
                rpl.rota.insert(rpl.rota.index("UZ65") + 1,"ESILO")						
                return True, 0         
        return False, None
        
# SUBSTITUI MOXAP POR KEKAR QUANDO ADEP SBNM
    if (rpl.adep=="SBNM" and "MOXAP" in rpl.rota):
        index = rpl.rota.index("MOXAP")                                        
        rpl.rota.insert(index, "KEKAR")
        rpl.rota.remove("MOXAP")                        
        return True, 1
        
# QUANDO ADEP SBCG VIA UZ42 REMOVE O FIXO ZARES E O EETSBCW
    if (rpl.adep=="SBCG" and ("UZ42" and "ZARES") in rpl.rota):
        index = rpl.rota.index("ZARES")
        rpl.rota.remove("ZARES")
        rpl.rota.insert(index, "NEVKU")
        rpl.remove_eet()	                                            
        return True, 2
        
# INSERE COORDENADA ANTES DE LOKAR       
    if("LOKAR" in rpl.rota):        
        index = rpl.rota.index("LOKAR")        
        rpl.rota.insert(index,"DCT")
        rpl.rota.insert(index,"2253S04815W")	            
        return True, 3        
    
# REMOVE O FIXO OBLUG QUANDO ADEP SBKP E ADES SBTG
    if rpl.adep == "SBKP" and rpl.ades == "SBTG" and "OBLUG" in rpl.rota:        
        rpl.rota.remove("OBLUG")
        return True, 4
                            
# REMOVE UZ63 QUANDO ADEP SBCG E ADES SBCY
    if(rpl.adep=="SBCG" and rpl.ades=="SBCY" and "UZ63" in rpl.rota):        
        rpl.rota.remove("UZ63")									
        return True, 5
    
# SUBSTITUI O EETSBBS POR EETSBRF QUANDO ADEP SBGL E ADES SBRF
    if(rpl.adep=="SBGL" and rpl.ades=="SBRF" and rpl.eet[0]==['SBBS']):
        rpl.remove_eet("SBBS")                
        rpl.eet[0].append("SBRE")
        rpl.eet[1].append("0022")								
        return True, 6
    
# REMOVE O EETSBCW QUANDO ADEP SBDN E ADES SBSP
    if(rpl.adep=="SBDN" and rpl.ades=="SBSP"):
        rpl.remove_eet("SBCW")                        
        return True, 7
    
# REMOVE O EETSBBS QUANDO ADEP SBGL E ADES SBRF
    if(rpl.adep=="SBGL" and rpl.ades=="SBRF"):
        rpl.remove_eet("SBBS")                        
        return True, 8
    
# INSERE ESILO APÓS UZ65 QUANDO ADEP SBLO E ADES SBPS COMEÇANDO POR AKTIT
    if(rpl.adep=="SBLO" and rpl.ades=="SBPS") and "AKTIT" in rpl.rota:
        index = rpl.rota.index("UZ65")
        rpl.rota.insert(index+1,"ESILO")									
        return True, 9
    
# REMOVE ITBAX QUANDO ADEP SBCX E ADES SBFL
    if(rpl.adep=="SBCX" and rpl.ades=="SBFL") and "ITBAX" in rpl.rota:        
        rpl.rota.remove("ITBAX")
        return True, 10
    
# QUANDO ADEP SBFI E ADES SBMO MODIFICA A ROTA E OS ESTIMADOS
    if(rpl.adep=="SBFI" and rpl.ades=="SBMO"):
        NIVEL = rpl.rota[0]
        del rpl.rota[:]
        rpl.rota.insert(0,NIVEL + " OPORU ESILO ANSOK")
        rpl.remove_eet("SARR") 
        rpl.remove_eet("SBCW") 
        return True, 11
    
# QUANDO ADEP SBRJ E ADES SBRP E UTPIN NA ROTA, SUBSTITUI POR XONOK
    if(rpl.adep == "SBRJ" and rpl.ades=="SBRP") and "UTPIN" in rpl.rota:
        index = rpl.rota.index("UTPIN")
        fixo = "XONOK"
        rpl.rota.insert(index, fixo)
        rpl.rota.remove("UTPIN")
        return True, 12
    
# EFETUA ALTERAÇÕES NO EET QUANDO DEP SBSP E ADES SBFI
    if(rpl.adep=="SBSP" and rpl.ades=="SBFI"):
        rpl.remove_eet("SBCW")      
        rpl.eet[0].append("SBCW")
        rpl.eet[1].append("0100")          
        rpl.remove_eet("SGFA")              
        rpl.eet[0].append("SGFA")
        rpl.eet[1].append("0106")																
        return True, 13
    
# QUANDO ADEP SBCG E ADES SBGO E ROTA INICIA POR UM544, INSERE CREMA NO INÍCIO
    if(rpl.adep == "SBCG" and rpl.ades=="SBGO") and "UM544" in rpl.rota and rpl.rota.index("UM544") == 1:
        rpl.rota.insert(1, "CREMA")
        return True, 14

# QUANDO ADEP SBCT E ADES SBFL E ROTA CONTÉM APENAS W48, INSERE ARVIS ANTES E PANIR DEPOIS
    if(rpl.adep == "SBCT" and rpl.ades=="SBFL") and "W48" in rpl.rota and len(rpl.rota) == 2:
        rpl.rota.insert(1, "ARVIS")
        rpl.rota.append("PANIR")
        return True, 15
    
# QUANDO ADES SBPA E ARPEP NA ROTA, SUBSTITUI POR W18 DOGPA
    if(rpl.ades == "SBPA" and "ARPEP" in rpl.rota):
        index = rpl.rota.index("ARPEP")
        rpl.rota.insert(index, "W18 DOGPA")
        rpl.rota.remove("ARPEP")
        return True, 16

# QUANDO ADES SBSP E PUMUS UTLOT NA ROTA, SUBSTITUI POR ANSOK
    if(rpl.ades == "SBSP" and "PUMUS" in rpl.rota and "UTLOT" in rpl.rota):
        index = rpl.rota.index("PUMUS")
        rpl.rota.insert(index, "ANSOK")
        rpl.rota.remove("PUMUS")
        rpl.rota.remove("UTLOT")
        return True, 17
    
# QUANDO ADEP SBSM E ADES SBFL, SE TOPIL NA ROTA, REMOVER
    if(rpl.adep == "SBSM" and rpl.ades == "SBFL" and "TOPIL" in rpl.rota):        
        rpl.rota.remove("TOPIL")        
        return True, 18
    
# QUANDO ADEP SBFL E ADES SBSM, SE A309 NA ROTA, INSERE ARVUS ANTES
    if(rpl.adep == "SBFL" and rpl.ades == "SBPK" and "A309" in rpl.rota):        
        index = rpl.rota.index("A309")
        rpl.rota.insert(index, "ARVUS")           
        return True, 19    

# QUANDO ADEP SBPK E ADES SBFL, SE A309 NA ROTA, INSERE ARVUS DEPOIS
    if(rpl.adep == "SBPK" and rpl.ades == "SBFL" and "A309" in rpl.rota):        
        index = rpl.rota.index("A309")
        rpl.rota.insert(index+1, "ARVUS")           
        return True, 20

# QUANDO ADEP SBNM E ADES SBFL, SE MADKI NA ROTA, REMOVER
    if(rpl.adep == "SBNM" and rpl.ades == "SBFL" and "MADKI" in rpl.rota):                
        rpl.rota.remove("MADKI")           
        return True, 21
    
# QUANDO ADEP SBFL E ADES SBSP, SE Z47 NA ROTA, REMOVER
    if(rpl.adep == "SBFL" and rpl.ades == "SBSP" and "Z47" in rpl.rota):                
        rpl.rota.remove("Z47")           
        return True, 22
    
# QUANDO ADEP SBCF E ADES SBJR, SE IRAXO NA ROTA, SUBSTITUI ROTA COMPLETA POR 2015S04332W MCA 2259S04240W/N0155VFR VFR REA
    if(rpl.adep == "SBCF" and rpl.ades == "SBJR" and any(re.search(iraxoRegex, s)for s in rpl.rota)):                
        rpl.rota.clear()
        rpl.rota.insert(0, "2015S04332W MCA 2259S04240W/N0155VFR VFR REA")        
        return True, 23

# QUANDO ADEP SBCR E ADES SBKP, SE UTLOT NA ROTA, SUBSTITUI POR PAKAT
    if(rpl.adep == "SBCR" and rpl.ades == "SBKP" and "UTLOT" in rpl.rota):
        index = rpl.rota.index("UTLOT")
        rpl.rota.insert(index, "PAKAT")
        rpl.rota.remove("UTLOT")        
        return True, 24

# QUANDO ADEP SBCR E ADES SBKP, SE UTLOT NA ROTA, SUBSTITUI POR PAKAT
    if (rpl.adep == "SBCG" and rpl.ades in {"SBKP", "SBSP"} and "UTLOT" in rpl.rota):
        index = rpl.rota.index("UTLOT")
        rpl.rota.insert(index, "PAKAT")
        rpl.rota.remove("UTLOT")        
        return True, 25

# QUANDO ADEP SBGL E ADES SBSP REMOVE O EET SBSP
    if rpl.adep == "SBGL" and rpl.ades == "SBSP":
        if "SBSP" in rpl.eet[0]:
            rpl.remove_eet("SBSP")
            return True, 26
        
# QUANDO ADEP SBGL E ADES SBSP REMOVE O EET SBSP
    if rpl.adep == "SBFL" and rpl.ades == "SBCH":
        rpl.rota.insert(1,"USTUN")
        return True, 27

    #else:
    return False, None