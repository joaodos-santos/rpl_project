from django.shortcuts import render, redirect
from django.http import HttpResponse, FileResponse, JsonResponse
from django.conf import settings
import requests
from bs4 import BeautifulSoup
import os
import subprocess


def index(request):
    
    dates = reqCGNA()

    return render(request, 'index.html', {'rpl_info': dates})
    
def wiki(request):
    # Lógica adicional, se necessário
    return render(request, 'wiki.html')

def cindacta1(request):
    dynamic_page_template_value = "cindacta1.html"  
    return render(request, 'cindacta1.html', {'dynamic_page_template_value': dynamic_page_template_value})

def cindacta2(request):
    dynamic_page_template_value = "cindacta2.html"  
    return render(request, 'cindacta2.html', {'dynamic_page_template_value': dynamic_page_template_value})

def cindacta3(request):
    dynamic_page_template_value = "cindacta3.html"  
    return render(request, 'cindacta3.html', {'dynamic_page_template_value': dynamic_page_template_value})

def cindacta4(request):
    dynamic_page_template_value = "cindacta4.html"  
    return render(request, 'cindacta4.html', {'dynamic_page_template_value': dynamic_page_template_value})

def upload_error_file(request, page_template):
    return render(request, 'upload_error_file.html', {'page_template': page_template})

def construction(request):
    return render(request, 'construction.html')


# Função de upload
def upload_file(request, page_template):
    
    if request.method == 'POST':
        if 'file' not in request.FILES:
            # Caso nenhum arquivo seja selecionado
            return render(request, page_template, {'popup_message': "Nenhum arquivo RPL foi selecionado"})

        file = request.FILES['file']
        
       # Verifica se o arquivo é do tipo .txt
        if not file.name.endswith('.txt'):
            return render(request, page_template, {'popup_message': "O arquivo deverá ser no formato .txt"})

        os.makedirs(settings.UPLOADS_DIR, exist_ok=True)
        
        # Salva o arquivo enviado no servidor
        file_path = os.path.join(settings.UPLOADS_DIR, file.name)
        with open(file_path, 'wb') as destination:
            for chunk in file.chunks():
                destination.write(chunk)

        # Executa a função que roda o script
        if(executar_modificacao(file_path, page_template)) != True:
            # Redireciona para a página de erro
            resultado, erro_message = executar_modificacao(file_path, page_template)            
            return render(request, 'script_error.html', {'erro_message': erro_message})                           

        # Atribui os arquivos gerados a variáveis, identificando cada um por nomenclatura
        arquivo_info = file_path.split('.txt')[0] + "_INFO.txt"
        arquivo_corrigido = file_path.split('.txt')[0] + "_CORRIGIDO.txt"
        arquivo_removidos = file_path.split('.txt')[0] + "_REMOVIDOS.txt"
        arquivo_estatistica = file_path.split('.txt')[0] + "_ESTATISTICA.txt"
        arquivo_detalhado = file_path.split('.txt')[0] + "_DETALHADO.txt"

        # Lê o conteúdo do arquivo INFO para exibir na página de Informações
        with open(arquivo_info, 'r') as info_file:
            info_content = info_file.read()

        # Retorna a página de downloads passando como argumento os arquivos gerados
        return render(request, 'download_links.html', {
            'info': info_content,
            'arquivo_corrigido': arquivo_corrigido,
            'arquivo_removidos': arquivo_removidos,
            'arquivo_estatistica': arquivo_estatistica,
            'arquivo_detalhado': arquivo_detalhado,
        })

def download_file(request, file_path):
    file_full_path = os.path.join(settings.BASE_DIR, file_path)
        
    # Verifica se o arquivo existe antes de tentar abri-lo
    if os.path.exists(file_full_path):        
        return FileResponse(open(file_full_path, 'rb'), as_attachment=True)
    else:
        # Caso o arquivo não seja encontrado, redireciona para página de erro    
        erro_message = "Arquivo não encontrado, efetue o carregamento novamente. Em caso de dúvida, contate o CINDACTA III"   
        return render(request, 'script_error.html', {'erro_message': erro_message})

#Função de execução do Script correspondente
def executar_modificacao(arquivo, page_template):
    # Mapeamento de templates para diretórios
    diretorio_mapping = {
        'cindacta1.html': 'RPLSBBS',
        'cindacta2.html': 'RPLSBCW',
        'cindacta3.html': 'RPLSBRE',
        'cindacta4.html': 'RPLSBAZ',
    }

    # Obtém o diretório correspondente ao template
    diretorio_centro = diretorio_mapping.get(page_template, 'default_directory')

    # Substitui a parte correspondente ao diretório no comando
    comando = f'python {diretorio_centro} {arquivo}'

    try:
        # Executa o comando usando subprocess
        subprocess.run(comando, shell=True, check=True, capture_output=True, text=True)              
        
        return True
    
    except subprocess.CalledProcessError as e:
        # Retorna None indicando um erro crítico
        if hasattr(e, 'returncode'):
            if (e.returncode == 2):
                e.stderr = "Scritp em implementação"
        return None, e.stderr
    
def upload_error(request, page_template):    
    if request.method == 'POST':
        diretorio_mapping = {
            'cindacta1.html': 'RPLSBBS',
            'cindacta2.html': 'RPLSBCW',
            'cindacta3.html': 'RPLSBRE',
            'cindacta4.html': 'RPLSBAZ',
        }
            
        diretorio_FIR = diretorio_mapping.get(page_template, 'default_directory')

        if 'file' not in request.FILES:
            return render(request, page_template, {'popup_message': "Nenhum arquivo RPL foi selecionado"})

        file = request.FILES['file']

        # Verifica se o arquivo é do tipo .txt
        if not file.name.endswith('.txt'):
            return render(request, page_template, {'popup_message': "O arquivo deverá ser no formato .txt"})

        # Verifica se o diretório existe
        diretorio_path = os.path.join(settings.UPLOADS_DIR, diretorio_FIR)
        if not os.path.exists(diretorio_path):
            # Se não existir, cria o diretório
            os.makedirs(diretorio_path)

        # Salva o arquivo enviado no diretório
        file_path = os.path.join(diretorio_path, file.name)
        with open(file_path, 'wb') as destination:
            for chunk in file.chunks():
                destination.write(chunk)

        return redirect('submit_sucessful')  # Redireciona para a página inicial após o envio
    else:
        return HttpResponse(request.method)
    
def reqCGNA():
    url = 'https://portal.cgna.intraer/sistemas/rpl'
    rpl_info = ''

    try:
        response = requests.get(url, verify=False)  # Desabilita a verificação do certificado SSL

        if response.status_code == 200:
            soup = BeautifulSoup(response.text, 'html.parser')
            # Encontrando e capturando o texto das tags strong
            strong_tags = soup.select('.text-success strong')

            if strong_tags:
                rpl_info = strong_tags[0].get_text(strip=True)

    except requests.RequestException as e:
        # Tratamento de erro caso ocorra uma exceção ao fazer a requisição
        print(f"Ocorreu um erro ao fazer a requisição: {e}")
        rpl_info = 'Erro ao obter informação do Portal'

    except Exception as ex:
        # Outros erros que podem ocorrer durante o processamento
        print(f"Ocorreu um erro inesperado: {ex}")
        rpl_info = 'Erro inesperado ao obter informação do Portal'

    return rpl_info