#!/usr/bin/python
# -*- coding: utf-8 -*-
# rules_sbre.py - Regras de Tratamento de RPL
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
#   - Inserção das regras de exclusão para o ACC-RE
# v112023-0.2, João Santos
#   - Inserção da função que consulta as regras de Modificação
#   - Inserção das regras de modificação para o ACC-RE

########################################################################
################# INÍCIO DA DECLARAÇÃO DE VARIÁVEIS ####################
########################################################################

exc_rules = []
exc_rules.append("ADEP não pertence à FIR-RE: ")
exc_rules.append("ADEP SBVT com saída fora da jurisdição do ACCRE: ")
exc_rules.append("ADEP SBTE com saída fora da jurisdição do ACCRE: ")
exc_rules.append("Possui o fixo OPMIG, obsoleto: ")
exc_rules.append("ADEP SBGV com saída fora da jurisdição do ACCRE: ")

#--------------------------------------------------------------------------------------------------------------

mod_rules = []
mod_rules.append("Em ADEP SBVC e ORAPA na rota, substitui ORAPA por coordenada -> ")
mod_rules.append("Em ADEP SBJU e EDVAR na rota, substitui EDVAR por coordenada -> ")
mod_rules.append("Em ADEP SWKQ e ILNOT na rota, substitui ILNOT por coordenada -> ")
mod_rules.append("Em ADEP SBPS e OPTEB na rota, insere coordenada antes de OPTEB -> ")
mod_rules.append("Em ADEP SBIL e OPTEB na rota, insere coordenada antes de OPTEB -> ")
mod_rules.append("Em ADEP SNAB e ADES SBRF, MODIFICA ROTA -> ")
mod_rules.append("Em ADEP SNTO e ADES SBCF, insere coordenada antes de ATIMI -> ")
mod_rules.append("Em ADEP SBFZ e ADES SBGL, insere fixo na aerovia -> ")
mod_rules.append("Em ADEP SBJU e OGTID na rota, insere fixo e coordenada na rota -> ")
mod_rules.append("Em ADEP SBPS e ADES SBGR, insere coordenada antes de REDAD -> ")
mod_rules.append("Em ADEP SBSV e ADES SBGR, substitui fixo por coordenada na rota -> ")
mod_rules.append("Em ADEP SBTE e MOSNI na rota, substitui MOSNI por coordenada -> ")
mod_rules.append("Em ADEP SBSV e VUGOK na rota, substitui VUGOK por coordenada -> ")
mod_rules.append("Em ADEP SBPS e ADES SBBR, substitui rota -> ")
mod_rules.append("Em ADEP SBFZ e ADES SBSV, insere rota complementando aerovia -> ")
mod_rules.append("Em ADEP SBVT e ADES SBCF, insere dois fixos de entrada na aerovia Z73 -> ")
mod_rules.append("Em ADEP SNLN e ADES SBCF, insere fixo de saída da FIR -> ")
mod_rules.append("Em ADEP SNTO e ADES SBCF, insere fixo de saída da FIR -> ")
mod_rules.append("Quando a rota for: UN857 MOLSU, insere fixo de entrada na aerovia e saída da FIR -> ")
mod_rules.append("Quando a rota for: DABAD UPUVI UZ59 VADOP, insere fixo de entrada na aerovia e saída da FIR -> ")
mod_rules.append("Quando a rota for: NANDU IROBI, insere ALETA entre estes fixos -> ")
mod_rules.append("Em ADEP SBVC e ADES SBSV quando a rota for: UBLEK EDNOB, substitui UBLEK por UBLUP na rota -> ")
mod_rules.append("Em ADEP SBRF e ADES SNAB quando a rota começar por NEUMA, substitui por IROSI -> ")
mod_rules.append("Em ADEP SBSV e ADES SBSL quando a rota começar por BOGUT, substitui rota por BOGUT PTL TNA SLI -> ")
mod_rules.append("Em ADEP SBPS e ADES SBRJ quando a rota tiver EDPOX OPVIG, insere fixo ENTUM entre estes fixos -> ")
mod_rules.append("Em ADEP SBVC e ADES SBSV quando a rota tiver IMBIN, remove IMBIN e adiciona ATEXO no final da rota -> ")
mod_rules.append("Em ADEP SBJU e ADES SBFZ, remove USVAD -> ")
mod_rules.append("Em ADEP SBRF e ADES SBBE adiciona TNA antes de PAPEL -> ")

                                            #######################################
                                            ###REGRAS DE EXCLUSÃO - CINDACTA III###
                                            #######################################

def exclude_rules(rpl):

# REMOVE OS VOOS QUE NÃO DECOLAM DE AERODROMOS CONTROLADOS POR SBRE
    aerodromos = []    
        
    with open('RPLSBRE/aerodromos.txt', 'r') as file:
        for linha in file:
            aerodromo = linha.strip()
            aerodromos.append(aerodromo)
        
    if (rpl.adep not in aerodromos):
        return True, 0
            
# REMOVE OS VOOS QUE DECOLAM DE SBVT COM JURISDIÇÃO DE SBCW / SBBS / SBAZ
    if rpl.adep == "SBVT" and ( rpl.ades == "SBCT" or rpl.ades == "SBCP" or rpl.ades == "SBBE" or rpl.ades == "SBEG" or rpl.ades == "SBFL" or rpl.ades == "SBGL" or rpl.ades == "SBGR" or rpl.ades == "SBIP" or rpl.ades == "SBMK" or rpl.ades == "SBKP" or rpl.ades == "SBPA"  or rpl.ades == "SBRJ"  or rpl.ades == "SBRP"  or rpl.ades == "SBSP"  or rpl.ades == "SBSR"  or rpl.ades == "SBUL" or rpl.ades == "SBNF"):
        return True, 1

# REMOVE OS VOOS QUE DECOLAM DE SBTE COM JURISDIÇÃO DE SBCW / SBBS / SBAZ
    if rpl.adep == "SBTE" and (rpl.ades == "SBBE" or rpl.ades == "SBEG" or rpl.ades == "SBSL" or rpl.ades == "SBMQ"):
        return True, 2

# REMOVE 
    if "OPIMG" in rpl.rota:
        return True, 3
    
# REMOVE SBGV
    if rpl.adep == "SBGV":
        return True, 4

# CASO NÃO OBEDEÇA NENHUMA CONDIÇÃO, NÃO REMOVER   
    else:
        return False, None    
    
                                            ##########################################
                                            ###REGRAS DE MODIFICAÇÃO - CINDACTA III###
                                            ##########################################
                                                
def modify_rules(rpl):     
       
# SUBSTITUI ORAPA POR COORDENADA
# ROTA ORIGINAL: ORAPA DCT EDNOB
# ROTA MODIFICADA: 1435S04030W DCT EDNOB
    if (rpl.adep=="SBVC" and "ORAPA" in rpl.rota):
        index = rpl.rota.index("ORAPA")                                
        coordenada = "1435S04030W"
        rpl.rota.insert(index, coordenada)
        rpl.rota.remove("ORAPA")        
        return True, 0
        
# SUBSTITUI EDVAR POR COORDENADA
# ROTA ORIGINAL: EDVAR DCT DOTKU
# ROTA MODIFICADA: 0628S03914W DCT DOTKU      
    if (rpl.adep=="SBJU" and "EDVAR" in rpl.rota):
        index = rpl.rota.index("EDVAR")                                
        coordenada = "0628S03914W"
        rpl.rota.insert(index, coordenada)
        rpl.rota.remove("EDVAR")                        
        return True, 1
        
# SUBSTITUI ILNOT POR COORDENADA
# ROTA ORIGINAL: DCT 0906S04225W/N0260F170 IFR DCT 0831S03908W DCT ILNOT
# ROTA MODIFICADA: DCT 0906S04225W/N0260F170 IFR DCT 0831S03908W DCT 0757S03608W DCT    
    if (rpl.adep=="SWKQ" and "ILNOT" in rpl.rota):
        index = rpl.rota.index("ILNOT")                                
        coordenada = "0757S03608W DCT"
        rpl.rota.insert(index, coordenada)
        rpl.rota.remove("ILNOT")                                               
        return True, 2
        
# INSERE COORDENADA ANTES DE OPTEB        
    if("OPTEB" in rpl.rota and (rpl.adep=="SBPS" or rpl.adep=="SBIL")):
        if (rpl.adep=="SBPS"):
            index = rpl.rota.index("OPTEB")                                
            coordenada = "1758S04210W DCT"
            rpl.rota.insert(index, coordenada)     
            return True, 3
        elif(rpl.adep=="SBIL"):
            index = rpl.rota.index("OPTEB")                                
            coordenada = "1724S04158W DCT"                            
            return True, 4
        return False, None
    
# MUDA A ROTA QUANDO ADEP SNAB E ADES SBRF         
    if (rpl.adep=="SNAB") and ( rpl.ades=="SBRF" ):
        NIVEL = rpl.rota[0]
        del rpl.rota[:]
        rpl.rota.insert(0,NIVEL + " DCT 0737S04004W/N0155F090 IFR DCT 0740S03752W DCT 0742S03602W DCT")
        return True, 5
                            
# INSERE COORDENADA ANTES DE ATIMI        
    if (rpl.adep=="SNTO" and rpl.ades=="SBCF"):
        if("ATIMI" in rpl.rota):
            index = rpl.rota.index("ATIMI")                                
            coordenada = "1830S04221W DCT"
            rpl.rota.insert(index, coordenada)                                                     
            return True, 6
                        
# INSERE FIXO NA AEROVIA UZ29 ANTES DE KALUK        
    if (rpl.adep=="SBFZ" and rpl.ades=="SBGL"):
        if("KALUK" in rpl.rota):
            index = rpl.rota.index("KALUK")                                
            fixo = "DAPSI"
            rpl.rota.insert(index, fixo)                                                         
            rpl.remove_eet("SBBS")  
            return True, 7
                        
# INSERE FIXO E COORDENADA NA ROTA QUANDO ADEP SBJU E OGTID NA ROTA        
    if (rpl.adep=="SBJU" and "OGTID" in rpl.rota):             
        index = rpl.rota.index("OGTID")                                
        coordenada = "0823S03948W"
        rpl.rota.insert(index,coordenada)                                    
        rpl.rota.remove("OGTID")                                
        return True, 8

# INSERE COORDENADA ANTES DE REDAD        
    if (rpl.adep=="SBPS" and rpl.ades=="SBGR"):             
        if("REDAD" in rpl.rota):                                        
            index = rpl.rota.index("REDAD")                                
            coordenada = "1844S04226W DCT"
            rpl.rota.insert(index, coordenada)                                                     
            return True, 9
                    
# SUBSTITUI MICRO POR COORDENADA        
    if (rpl.adep=="SBSV" and rpl.ades=="SBSL"):            
        if("MICRO" in rpl.rota):                                        
            index = rpl.rota.index("MICRO")                                
            coordenada = "0442S04323W"
            rpl.rota.insert(index, coordenada)                                                     
            rpl.rota.remove("MICRO")
            return True, 10
                        
# SUBSTITUI MOSNI POR COORDENADA                
    if (rpl.adep=="SBTE" and "MOSNI" in rpl.rota):                            
        index = rpl.rota.index("MOSNI")                                
        coordenada = "0533S04136W"
        rpl.rota.insert(index, coordenada)                                                         
        rpl.rota.remove("MOSNI")
        return True, 11
                
# SUBSTITUI VUGOK POR COORDENADA        
    if (rpl.adep=="SBSV" and "VUGOK" in rpl.rota):                            
        index = rpl.rota.index("VUGOK")                                
        coordenada = "1406S04048W"
        rpl.rota.insert(index, coordenada)                                                         
        rpl.rota.remove("VUGOK")
        return True, 12
                                        
# SUBSTITUI ROTA EM ADEP SBPS E ADES SBBR        
    if (rpl.adep=="SBPS" and rpl.ades=="SBBR" and "ULVOX" in rpl.rota):                
        NIVEL = rpl.rota[0]
        del rpl.rota[:]
        rpl.rota.insert(0,NIVEL + " DCT 1650S04159W DCT 1711S04558W DCT")       
        return True, 13

# INSERE ROTA NA AEROVIA UZ19        
    if (rpl.adep=="SBFZ" and rpl.ades=="SBSV" and rpl.rota.index("UZ19")==1):       
        NIVEL = rpl.rota[0]
        del rpl.rota[:]
        rpl.rota.insert(0,NIVEL + " UGEPO UZ19 FROTI DCT")
        return True, 14
    
# INSERE FIXO DE ENTRADA NA AEROVIA Z73
    if (rpl.adep=="SBVT" and rpl.ades=="SBCF" and "Z73" in rpl.rota):
        index = rpl.rota.index("Z73")
        fixo = "NIKSU OPLOX"
        rpl.rota.insert(index, fixo)
        return True, 15
        
# INSERE FIXO DE SAÍDA DA FIR
    if (rpl.adep=="SNLN" and rpl.ades=="SBCF" and "NIMBI" not in rpl.rota):
        index = rpl.rota.index("IFR")
        fixo = "DCT NIMBI"
        rpl.rota.insert(index+1, fixo)
        return True, 16
        
# INSERE FIXO DE SAÍDA DA FIR
    if (rpl.adep=="SNTO" and rpl.ades=="SBCF" and "ARUDI" in rpl.rota):
        index = rpl.rota.index("ARUDI")
        fixo = "EDPIG DCT"
        rpl.rota.insert(index, fixo)
        return True, 17
    
# INSERE FIXO DE ENTRADA NA AEROVIA E SAÍDA DA FIR QUANDO NÃO HÁ SATBU
    regex_rota = any(rpl.rota[i:i+2] == ["UN857", "MOLSU"] for i in range(len(rpl.rota) - 1))
    if regex_rota:
        indexUN857 = rpl.rota.index("UN857")
        if indexUN857==0 or rpl.rota[indexUN857-1] != "SATBU":
            fixo = "XUVUD"
            rpl.rota.insert(indexUN857, fixo)
        index = rpl.rota.index("MOLSU")
        fixo = "DOGSU"
        rpl.rota.insert(index, fixo)
        return True, 18
        
# INSERE FIXO DE ENTRADA NA AEROVIA E SAÍDA DA FIR 
    regex_rota = any(rpl.rota[i:i+4] == ["DABAD", "UPUVI", "UZ59", "VADOP"] for i in range(len(rpl.rota) - 3))
    if regex_rota:
        index = rpl.rota.index("UZ59")
        fixo = "SARNU"
        rpl.rota.insert(index, fixo)
        rpl.rota.remove("UPUVI")
        index = rpl.rota.index("VADOP")
        fixo = "UPUVI"
        rpl.rota.insert(index, fixo)
        return True, 19        

# INSERE FIXO DE SAÍDA NA FIR ENTRE NANDU E IROBI
    regex_rota = any(rpl.rota[i:i+2] == ["NANDU", "IROBI"] for i in range(len(rpl.rota) - 1))
    if regex_rota:
        index = rpl.rota.index("IROBI")
        fixo = "ALETA"
        rpl.rota.insert(index, fixo)        
        return True, 20

# INSERE DCT NO FINAL DA ROTA UBLEK EDNOB
    regex_rota = any(rpl.rota[i:i+2] == ["UBLEK", "EDNOB"] for i in range(len(rpl.rota) - 1))
    if (rpl.adep=="SBVC" and rpl.ades=="SBSV" and regex_rota):    
        index = rpl.rota.index("UBLEK")
        fixo = "UBLUP"
        rpl.rota.insert(index, fixo)        
        rpl.rota.remove("UBLEK")
        return True, 21
    
# SUBSTITUI NEUMA POR IROSI    
    if (rpl.adep=="SBRF" and rpl.ades=="SNAB" and "NEUMA" in rpl.rota):        
        index = rpl.rota.index("NEUMA")
        fixo = "IROSI"
        rpl.rota.insert(index, fixo)        
        rpl.rota.remove("NEUMA")
        return True, 22
    
# SUBSTITUI ROTA POR BOGUT PTL TNA SLI
    if (rpl.adep=="SBSV" and rpl.ades=="SBSL" and "BOGUT" in rpl.rota and rpl.rota.index("BOGUT")==1):                
        NIVEL = rpl.rota[0]
        del rpl.rota[:]
        rpl.rota.insert(0,NIVEL + " BOGUT PTL TNA SLI")        
        return True, 23

# INSERE FIXO ENTUM COMO PONTO LIMITE DE FIR
    if (rpl.adep=="SBPS" and rpl.ades=="SBRJ" and "EDPOX" in rpl.rota and "OPVIG" in rpl.rota and (rpl.rota.index("OPVIG")-1)==(rpl.rota.index("EDPOX"))):                
        index = rpl.rota.index("OPVIG")
        rpl.rota.insert(index, "ENTUM")        
        return True, 24

# REMOVE IMBIN E ADICIONA ATEXO
    if (rpl.adep=="SBVC" and rpl.ades=="SBSV" and "IMBIN" in rpl.rota):                
        rpl.rota.remove("IMBIN")
        if "ATEXO" not in rpl.rota:
            rpl.rota.append("ATEXO")               
        return True, 25
    
# REMOVE USVAD
    if (rpl.adep=="SBJU" and rpl.ades=="SBFZ" and "USVAD" in rpl.rota):                
        rpl.rota.remove("USVAD")        
        return True, 26

# ADICIONA TNA
    if (rpl.adep=="SBRF" and rpl.ades=="SBBE"):
        index_mumag=rpl.rota.index("MUMAG")
        index_papel=rpl.rota.index("PAPEL")
        if(index_papel-index_mumag==1):
            fixo="TNA"
            rpl.rota.insert(index_papel, fixo)        

            return True, 27

    #else:
    return False, None

        