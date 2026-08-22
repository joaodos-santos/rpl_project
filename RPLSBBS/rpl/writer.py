#!/usr/bin/python
# -*- coding: utf-8 -*-
import sys
from rpl import RPL
from rpl.rules import exclude_rules, modify_rules
from rpl.rules import ex_rule_1,ex_rule_2,ex_rule_3
from rpl.rules import mod_rule_1, mod_rule_2, mod_rule_3, mod_rule_4, mod_rule_5, mod_rule_6, mod_rule_7, mod_rule_8
from rpl.rules import mod_rule_9, mod_rule_10, mod_rule_11, mod_rule_12, mod_rule_13, mod_rule_14
import re

    
def write_estatistics(self):
    out = sys.argv[1].split('.txt')[0]+"_ESTATISTICA.txt"
    with open(out, 'w') as escreve:

        escreve.write("-----------------Modificações para adequação ao SAGITARIO:\n")
        escreve.write("Substitui A por F no nível: "+str(alteraAF)+"\n\n")
        escreve.write("-----------------Remoções: "+"\n")
        escreve.write(ex_rule_1+" "+str(array_remv[0])+"\n")
        escreve.write(ex_rule_2+" "+str(array_remv[1])+"\n")
        escreve.write(ex_rule_3+" "+str(array_remv[2])+"\n")        
        escreve.write("Total de remoções: "+str(totalRemv)+"\n\n")
        escreve.write("-----------------Modificação devido a acordos operacionais ou pontos de HANDOFF:"+"\n")                
        escreve.write(mod_rule_1+str(array_modif[0])+"\n")
        escreve.write(mod_rule_2+str(array_modif[1])+"\n")        
        escreve.write(mod_rule_3+str(array_modif[2])+"\n")
        escreve.write(mod_rule_4+str(array_modif[3])+"\n")
        escreve.write(mod_rule_5+str(array_modif[4])+"\n")
        escreve.write(mod_rule_6+str(array_modif[5])+"\n")
        escreve.write(mod_rule_7+str(array_modif[6])+"\n")
        escreve.write(mod_rule_8+str(array_modif[7])+"\n")
        escreve.write(mod_rule_9+str(array_modif[8])+"\n")
        escreve.write(mod_rule_10+str(array_modif[9])+"\n")
        escreve.write(mod_rule_11+str(array_modif[10])+"\n")
        escreve.write(mod_rule_12+str(array_modif[11])+"\n")
        escreve.write(mod_rule_13+str(array_modif[12])+"\n")
        escreve.write(mod_rule_14+str(array_modif[13])+"\n")        
        escreve.write("Total de modificações: "+str(totalMod))
    
