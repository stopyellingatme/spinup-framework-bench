# python:3.13-slim-bookworm, linux/arm64, pinned by the digest of the image index (checked 2026-11-28).
FROM python:3.13-slim-bookworm@sha256:f0fa218d5b06f9b9235024fa061cde2cb141f726de52134471053d2d9b5324a3

ENV PYTHONUNBUFFERED=1 \
    PIP_DISABLE_PIP_VERSION_CHECK=1 \
    PIP_NO_CACHE_DIR=1

WORKDIR /srv/app

# The requirements file pins every package with its hashes. Wheels only: no compiler in the image.
COPY requirements.txt .
RUN pip install --require-hashes --only-binary :all: --no-deps -r requirements.txt

COPY manage.py entrypoint.sh ./
COPY app ./app
COPY notes ./notes

# Compile the bytecode at build time. The runtime user cannot write to /srv/app. It has a home for the Gunicorn control socket.
RUN python -m compileall -q /srv/app \
 && useradd --uid 10001 --create-home app

USER app
EXPOSE 8000
ENTRYPOINT ["/srv/app/entrypoint.sh"]
CMD ["serve"]
