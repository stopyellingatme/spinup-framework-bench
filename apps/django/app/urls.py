from django.urls import path

from notes import views

urlpatterns = [
    path("healthz", views.healthz),
    path("api/auth/register", views.register),
    path("api/auth/login", views.login_view),
    path("api/notes", views.list_notes),
]
