#!/usr/bin/python
# -*- coding: utf-8 -*-

class FIR:
    fir_names = ['SBRE', 'SBCW', 'SBBS', 'SBAZ']
    
    def __init__(self, name):
        if name not in self.fir_names:
            raise ValueError(f"FIR não encontrada")
        self.nome = name
