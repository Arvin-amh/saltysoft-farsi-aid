from django.urls import path
from . import views

app_name = 'group9'  

urlpatterns = [
    path('', views.home, name='group9'),
    path('login/', views.login, name='group9'), 
    path('submit-text/', views.submit_text, name='submit_text'),
]
