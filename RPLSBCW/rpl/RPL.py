#!/usr/bin/python
# -*- coding: utf-8 -*-

class RPL:
    
	def __init__(self):
		self.rota = ["" , ""]
		self.rotaFull = ""
		self.linha = ["","","",""]
		self.adep = ""
		self.ades = ""
		self.matricula = ""
		self.estado = 'A'
		self.regraEx = ''
		self.regraMod = ''
		self.pbn = []
		self.pbnidx = 0
		self.eet = [[],[]]
		self.eetidx = 0
		self.eetlst = 0
		self.procpbn = 0
		self.doeet = 0
		self.dovelfl = 0
		self.nivel = ""
		
	def rpl(self):
		return "{0}{1}{2}{3}".format(self.linha[0],self.linha1(),self.linha2(),self.linha[3])

	def linha1(self):
		return " ".join(self.rota)+"\n"

	def linha2(self):
		itens = self.linha[2].split()
		
		separador = ' '
		l2 = self.linha[2].split()
		eet = self.eet
		if self.doeet == 1:
			for i in range(self.eetidx , self.eetlst +1 , 1):
				itens.pop(self.eetidx)
			if (len(eet[0])>0):
				eet[0][0] = "EET/"+eet[0][0]
				self.eetlst = self.eetidx
				for i in range (0, len(eet[0])):
					itens.insert(self.eetlst, eet[0][i]+eet[1][i])
					self.eetlst += 1
		for item in itens:	
			if item[:4] == 'PBN/':
				self.procpbn = 1	
				pos = len(self.linha[2])-1 
				try:
					pos = itens.index("PBN/")
				except ValueError:
					foo='bar'
				itens.remove(item)
				itens.insert(self.pbnidx, "PBN/"+"".join(self.pbn))
		alterou = 1
		for val in l2:
			if "PBN/"+"".join(self.pbn) == val:
				alterou = 0
		if alterou == 1:
			if self.estado == 'M':
				self.estado = 'F'
			else:
				self.estado = 'P'
 
		if self.procpbn == 1 or self.doeet == 1:
			return separador.join(itens)+"\n"
		
		return self.linha[2]

	def acerta_pbn(self):
		bloqueios = [['S2','S1'],['C4','C3'],['D4','D3']]
		for bl in bloqueios:
			for i in self.pbn:
				if bl[0] == i:
					for j in self.pbn:
						if bl[1] == j:
							self.pbn.remove(j)
		for i in range (0,len(self.pbn)-1):		
			for j in range (i+1,len(self.pbn)):
				if self.pbn[i] == self.pbn[j]:
					self.pbn.remove(self.pbn[j])
     
	def separa_linha2(self):
		self.linha[2] = self.linha[2].replace('(','')
		self.linha[2] = self.linha[2].replace(')','')
		self.rota = self.linha[1].split()
		self.rotaFull = self.linha[1] 
		self.adep = self.linha[0].split()[len(self.linha[0].split())-2]
		self.matricula = self.linha[0].split()[2]
		self.ades = self.linha[2].split()[0]
		#buscar PBN/ e EET/
		dezoito = []
		i = 0
		for dezoito in self.linha[2].split():
			if dezoito[0:4] == 'PBN/':
				pbn = []

				for x in range(4, len(dezoito)-1, 2):
					pbn.append(dezoito[x:x+2])
				self.pbn = pbn
				self.pbnidx = i
			i += 1
		i=0
		for dezoito in self.linha[2].split():
			if (dezoito[0:4] == 'EET/'):
				self.eetidx = i
				self.eetlst = i
				self.eet[0].append(dezoito[4:8])
				self.eet[1].append(dezoito[8:])
			
			elif (self.eetidx > 0):
					if (dezoito.find("/") >= 0): 
						break
					else:
						self.eet[0].append(dezoito[:4])
						self.eet[1].append(dezoito[4:])
						self.eetlst=i
			i += 1	

	def remover_duplicatas_eet(self):
		for rpl_eet in self.eet:
			if not rpl_eet[0]:  # Verifica se a lista não está vazia
				continue

			# Cria uma lista para armazenar os índices das duplicatas a serem removidas
			indices_a_remover = []
			seen = set()

			for i, valor in enumerate(rpl_eet[0]):
				if valor in seen:
					indices_a_remover.append(i)
				else:
					seen.add(valor)
			
			# Remove as duplicatas
			for index in sorted(indices_a_remover, reverse=True):
				del rpl_eet[0][index]
				del rpl_eet[1][index]

# Exemplo de uso
# rpl.eet = [['SBBS', 'SBBS'], ['0124', '0125']]
# Após chamar remover_duplicatas_eet, rpl.eet será [['SBBS'], ['0124']]

   	
	def remove(self):		
			self.estado = 'R'			
   
	def velfl(self):
		self.velocidade = self.rota[0][2:6]
		self.nivel = self.rota[0][7:]
  
	def mudafl(self, novofl):
		self.nivel = novofl
		self.rota[0] = self.rota[0][0:7] + self.nivel
  
	def mudaAF(self):
		if "REA" in self.rota:
			itera = 0
			for _ in self.rota:
				if len(self.rota[itera]) >= 7 and self.rota[itera][0] == "/" and self.rota[itera][6] == "A":
					self.rota[itera] = self.rota[itera][0:6] + "F" + self.nivel
				elif len(self.rota[itera]) >= 18 and self.rota[itera][0] == '2' and self.rota[itera][17] == "A":
					self.rota[itera] = self.rota[itera][0:17] + "F0" + self.rota[itera][19:]
				itera += 1
	
    
	def removeDCT(self):
		if "DCT" in self.rota:
			while "DCT" in self.rota:
				self.rota.remove("DCT")
    
	def insert_eet(self, localidade="", valor=""):
		tam = len(localidade)
		if tam == 0:
			localidade = "SBRE"
		elif tam != 4:
			raise Exception("Formato de localidade inválido")

		try:
			self.eet[0].append(localidade)
			self.eet[1].append(valor)  # Substitua 'valor' pelo valor desejado

			self.doeet = 1
		except ValueError as err:
			print(err.with_traceback())
   
	def remove_eet(self, localidade = ""):
		tam=len(localidade)
		if (tam == 0):
			localidade = "SBRE"
		elif(tam < 0 or ( 0 < tam < 4 or tam > 4)):
			raise Exception("Formato de localidade inválido")
		try:
				eet = [[],[]]			
				for e in range(0,len(self.eet[0])):			
					if not ( self.eet[0][e] == localidade ):
						eet[0].append(self.eet[0][e])
						eet[1].append(self.eet[1][e])
				self.eet = eet
				self.doeet = 1
		except  ValueError as err:	
				print(err.with_traceback())