# urls.py
from django.urls import path
from django.http import HttpResponseRedirect
from django.views.generic import TemplateView
from trata_rpl.views import index, cindacta1, cindacta2, cindacta3, cindacta4, upload_error_file, wiki, construction
from trata_rpl.views import upload_file, download_file, upload_error

urlpatterns = [
    path('', index, name='index'),
    path('upload/<str:page_template>/', upload_file, name='upload_file'),
    path('upload_error/<str:page_template>/', upload_error, name='upload_error'),
    path('download/<path:file_path>/', download_file, name='download_file'),
    path('cindacta1/', cindacta1, name='cindacta1'),    
    path('cindacta2/', cindacta2, name='cindacta2'),
    path('cindacta3/', cindacta3, name='cindacta3'),
    path('cindacta4/', cindacta4, name='cindacta4'),
    path('wiki/', wiki, name='wiki'),
    path('upload_error_file/<str:page_template>/', upload_error_file, name='upload_error_file'),      
    path('script_error/', TemplateView.as_view(template_name='script_error.html'), name='script_error'),
    path('submit_sucessful/', TemplateView.as_view(template_name='submit_sucessful.html'), name='submit_sucessful'),     
    path('construction/', construction, name='construction'),        
]

