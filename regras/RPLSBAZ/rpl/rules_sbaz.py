#!/usr/bin/python
# -*- coding: utf-8 -*-
# rules_sbaz.py - Regras de Tratamento de RPL
#
# Autor         : João Santos <dossantosjbssj@fab.mil.br>
# Atualização   : 16/12/2023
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
#   - Inserção das regras de exclusão para o ACC-AZ
#   - Inserção da função que consulta as regras de Modificação
#   - Inserção das regras de modificação para o ACC-AZ

########################################################################
################# INÍCIO DA DECLARAÇÃO DE VARIÁVEIS ####################
########################################################################

exc_rules = []

#--------------------------------------------------------------------------------------------------------------

mod_rules = []
mod_rules.append("Insere coordenada antes de VURUP -> ") #1
mod_rules.append("Insere coordenada entre PAPEL e GILMU -> ") #2
mod_rules.append("Remove aerovia Z84 -> ") #3
mod_rules.append("Em ADEP SBRB e ADES SBBR, insere EET SBBS -> ") #4


                                            ######################################
                                            ###REGRAS DE EXCLUSÃO - CINDACTA IV###
                                            ######################################

def exclude_rules(rpl):

    return False, None    
    
                                            #########################################
                                            ###REGRAS DE MODIFICAÇÃO - CINDACTA IV###
                                            #########################################
                                                
def modify_rules(rpl):     
       
# INSERE COORDENADA ANTES DE VURUP
    if ("VURUP" in rpl.rota):
        index = rpl.rota.index("VURUP")                                
        coordenada = "0316S04213W"
        rpl.rota.insert(index, coordenada)             
        return True, 0
        
# INSERE COORDENADA ENTRE PAPEL E GILMU
    regex_rota = any(rpl.rota[i:i+2] == ["PAPEL", "GILMU"] for i in range(len(rpl.rota) - 1))
    if regex_rota:
        index = rpl.rota.index("GILMU")                                
        coordenada = "0441S04243W"
        rpl.rota.insert(index, coordenada)                             
        return True, 1
        
# REMOVE Z84
    if ("Z84" in rpl.rota):       
        rpl.rota.remove("Z84")                                               
        return True, 2
        
# INSERE EET SBBS    
    if (rpl.adep == "SBRB" and rpl.ades == "SBBR") and (len(rpl.eet[0])<3):                                
        rpl.insert_eet("SBBS", "0202")        
        return True, 3    
        
    else:
        return False, None

        