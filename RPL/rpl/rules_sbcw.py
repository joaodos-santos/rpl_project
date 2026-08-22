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
exc_rules.append("Decola de SBCF para SBFZ: ")
exc_rules.append("Decola de SBKP para SBSR, SBPS, SBML, SBAU ou SBAE: ")
exc_rules.append("Decola de SBSP para SBJP, SBSG, SBIP, SBRF, SBCF, SBFZ ou SBAR: ")
exc_rules.append("Decola de SBGO ou SBNM para SBGR: ")
exc_rules.append("Decola de SBRP para SBRJ: ")
exc_rules.append("Decola de SBGR para SBRF, SBJE, SBMK, SBCF, SBJU, SBFZ, SBTE, SBPL: ")
exc_rules.append("Decola de SBBR para SBSP, SBSG: ")
exc_rules.append("Decola de SBGO, SBUL ou SBSR para SBSP: ")
exc_rules.append("Decola de SBPS para SBPA: ")
exc_rules.append("Decola de SBCY para SBCG: ")

#--------------------------------------------------------------------------------------------------------------

mod_rules = []
mod_rules.append("Insere ESILO caso possua na rota UZ65, antes de EDMOX ou ANSOK -> ")
mod_rules.append("Em ADEP SBNM, substitui MOXAP por KEKAR -> ")
mod_rules.append("Em ADEP SBCG via UZ42 remove ZARES e EETSBCW -> ")
mod_rules.append("Caso LOKAR na rota, inserir coordenada antes -> ")
mod_rules.append("Em ADEP SBKP e ADES SBTG remove OBLUG -> ")
mod_rules.append("Em ADEP SBCG e ROTA contém UZ63 inclui PAPAN -> ")
mod_rules.append("Em ADEP SBGL e ADES SBRF, subsitui o EETSBBS por EETSBRF -> ")
mod_rules.append("Em ADEP SBDN e ADES SBSP, REMOVE O EETSBCW -> ")
mod_rules.append("Em ADEP SBGL e ADES SBRF, REMOVE O EETSBBS -> ")
mod_rules.append("Em ADEP SBLO e ADES SBPS, e ainda a rota iniciar por AKTIT, insere ESILO após UZ65 -> ")
mod_rules.append("Em ADEP SBCX e ADES SBFL remove ITBAX -> ")
mod_rules.append("Em ADEP SBFI e ADES SBMO modifica rota e estimados -> ")

#--------------------------------------------------------------------------------------------------------------

#Regex
import re
ukbevRegex = r"UKBEV.*"
gertuRegex = r"GERTU.*"
vumevRegex = r"VUMEV.*"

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
    if rpl.adep == "SBCF" and (rpl.ades == "SBSP" or rpl.ades == "SBFZ"):			
        return True, 4

# REMOVE OS VOOS QUE DECOLAM DE SBKP para SBSR, SBPS, SBML, SBAU ou SBAE
    if rpl.adep == "SBKP" and (rpl.ades == "SBSR" or rpl.ades == "SBPS" or rpl.ades == "SBML" or rpl.ades == "SBAU" or rpl.ades == "SBAE"):		
        return True, 5
    
# REMOVE OS VOOS QUE DECOLAM DE SBSP para SBJP, SBIP ou SBAR
    if rpl.adep == "SBSP" and (rpl.ades == "SBJP" or rpl.ades == "SBCF" or rpl.ades == "SBFZ" or rpl.ades == "SBRF" or rpl.ades == "SBIP" or rpl.ades == "SBAR" or rpl.ades == "SBSG" or rpl.ades == "SBGR"):		
        return True, 6

# REMOVE OS VOOS QUE DECOLAM DE SBNM OU SBGO para SBGR
    if (rpl.adep == "SBGO" or rpl.adep == "SBNM") and rpl.ades == "SBGR":		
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
        rpl.rota.remove("ZARES")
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
                            
# INSERE O FIXO PAPAN ANTES DA UZ63 QUANDO ADEP SBCG
    if(rpl.adep=="SBCG" and "UZ63" in rpl.rota):
        index = rpl.rota.index("UZ63")
        rpl.rota.insert(index,"PAPAN")									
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
                        
    else:
        return False, None
                        