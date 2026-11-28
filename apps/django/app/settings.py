"""Settings of the django app of the framework benchmark (ADR 0042).

The file follows the output of `django-admin startproject` (Django 6.1.3).
The changes are the production values, the PostgreSQL pool, and the hasher.
Each change has a comment. CONFIG.md lists the sources.
"""
import os
from pathlib import Path
from urllib.parse import unquote, urlsplit

BASE_DIR = Path(__file__).resolve().parent.parent

# The benchmark shares one fixed key between the seed run and the measured run.
SECRET_KEY = os.environ["SECRET_KEY"]

# Production mode: no debug.
DEBUG = False

# The benchmark reaches the app by container name, by loopback, or by address.
ALLOWED_HOSTS = os.environ.get("ALLOWED_HOSTS", "*").split(",")

INSTALLED_APPS = [
    "django.contrib.admin",
    "django.contrib.auth",
    "django.contrib.contenttypes",
    "django.contrib.sessions",
    "django.contrib.messages",
    "django.contrib.staticfiles",
    "notes",
]

# The default stack of startproject. No middleware is added or removed.
MIDDLEWARE = [
    "django.middleware.security.SecurityMiddleware",
    "django.contrib.sessions.middleware.SessionMiddleware",
    "django.middleware.common.CommonMiddleware",
    "django.middleware.csrf.CsrfViewMiddleware",
    "django.contrib.auth.middleware.AuthenticationMiddleware",
    "django.contrib.messages.middleware.MessageMiddleware",
    "django.middleware.clickjacking.XFrameOptionsMiddleware",
]

ROOT_URLCONF = "app.urls"

TEMPLATES = [
    {
        "BACKEND": "django.template.backends.django.DjangoTemplates",
        "DIRS": [],
        "APP_DIRS": True,
        "OPTIONS": {
            "context_processors": [
                "django.template.context_processors.request",
                "django.contrib.auth.context_processors.auth",
                "django.contrib.messages.context_processors.messages",
            ],
        },
    },
]

WSGI_APPLICATION = "app.wsgi.application"


def _database():
    """Read DATABASE_URL and the pool size. The descriptor sets the numbers."""
    url = urlsplit(os.environ["DATABASE_URL"])
    options = {"sslmode": "disable"}
    for pair in filter(None, url.query.split("&")):
        key, _, value = pair.partition("=")
        options[key] = value
    # Each worker process owns one pool. DATABASE_POOL_MAX_SIZE is the size of
    # one pool. The total is WEB_CONCURRENCY times that size. The app does not
    # read the CPU count: the descriptor sets both numbers.
    max_size = int(os.environ.get("DATABASE_POOL_MAX_SIZE", "8"))
    workers = int(os.environ.get("WEB_CONCURRENCY", "1"))
    if max_size * workers > 40:
        raise ValueError("more than 40 connections (ADR 0042, section 10, item 5)")
    # The psycopg pool default is min_size 4 (Django passes pool=True to get it).
    options["pool"] = {"min_size": min(4, max_size), "max_size": max_size}
    return {
        "ENGINE": "django.db.backends.postgresql",
        "NAME": url.path.lstrip("/"),
        "USER": unquote(url.username or ""),
        "PASSWORD": unquote(url.password or ""),
        "HOST": url.hostname,
        "PORT": url.port or 5432,
        # CONN_MAX_AGE stays at the default of 0. The pool owns the connections.
        "OPTIONS": options,
    }


DATABASES = {"default": _database()}

# The validators of startproject. They apply to forms only, not to create_user.
AUTH_PASSWORD_VALIDATORS = [
    {"NAME": "django.contrib.auth.password_validation.UserAttributeSimilarityValidator"},
    {"NAME": "django.contrib.auth.password_validation.MinimumLengthValidator"},
    {"NAME": "django.contrib.auth.password_validation.CommonPasswordValidator"},
    {"NAME": "django.contrib.auth.password_validation.NumericPasswordValidator"},
]

# Table 1 uses argon2id with the spinup parameters. Table 2 uses the Django
# default list (PBKDF2). Set PASSWORD_HASHER=default to get Table 2.
if os.environ.get("PASSWORD_HASHER", "argon2") == "argon2":
    PASSWORD_HASHERS = ["app.hashers.BenchArgon2PasswordHasher"]

LANGUAGE_CODE = "en-us"
TIME_ZONE = "UTC"
USE_I18N = True
USE_TZ = True

STATIC_URL = "static/"

DEFAULT_AUTO_FIELD = "django.db.models.BigAutoField"

# Sessions: the defaults. The engine is the database engine and the cookie
# is `sessionid` for 1,209,600 s (two weeks). SESSION_SAVE_EVERY_REQUEST is off.

# Logging at warning level. Gunicorn has no access log by default.
LOGGING = {
    "version": 1,
    "disable_existing_loggers": False,
    "handlers": {"console": {"class": "logging.StreamHandler"}},
    "root": {"handlers": ["console"], "level": "WARNING"},
}
