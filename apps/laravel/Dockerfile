# dunglas/frankenphp:1-php8.5-trixie (FrankenPHP 1.14.0, PHP 8.5.13), pinned by the digest of the image index.
# composer:2 (Composer 2.11.3), pinned by the digest of the image index. Both checked on 2026-11-28, linux/arm64 present.
FROM composer:2@sha256:5b2137f112f939a92788ceb5e55f54859d9dbf467a44037cf7760bdda949f365 AS composer

FROM dunglas/frankenphp:1-php8.5-trixie@sha256:b8e0919047838ea32771ef573d74df9a9128de1e908a999366e26c11bc6e7ba4 AS base
# pdo_pgsql and pcntl (Octane uses the signal constants) come from the PHP source of the image. IPE_PROCESSOR_COUNT limits the parallel jobs of the build.
RUN IPE_PROCESSOR_COUNT=2 install-php-extensions pdo_pgsql pcntl \
 && cp "$PHP_INI_DIR/php.ini-production" "$PHP_INI_DIR/php.ini"
COPY docker/php.ini $PHP_INI_DIR/conf.d/zz-bench.ini
ENV PHP_MEMORY_LIMIT=128M
WORKDIR /app

FROM base AS build
RUN IPE_PROCESSOR_COUNT=2 install-php-extensions zip
COPY --from=composer /usr/bin/composer /usr/bin/composer
ENV COMPOSER_ALLOW_SUPERUSER=1
COPY composer.json composer.lock ./
RUN composer install --no-dev --no-scripts --no-autoloader --prefer-dist --no-interaction --no-progress
COPY . .
# The Octane worker script is ignored by git (the default .gitignore of octane:install). Copy the stub of
# Octane here, as octane:install does. The runtime user cannot write public/, so the start cannot copy it.
# The caches that do not depend on the environment are made here. The config cache is made at the start.
RUN cp vendor/laravel/octane/src/Commands/stubs/frankenphp-worker.php public/frankenphp-worker.php \
 && composer dump-autoload --no-dev --optimize --classmap-authoritative --no-interaction \
 && php artisan route:cache \
 && php artisan event:cache \
 && php artisan view:cache \
 && rm -rf tests

FROM base
ENV APP_ENV=production APP_DEBUG=false LOG_CHANNEL=stderr LOG_LEVEL=error \
    OCTANE_SERVER=frankenphp OCTANE_WORKERS=1 OCTANE_MAX_REQUESTS=500
COPY --from=build /app /app
# The runtime user writes only storage, bootstrap/cache, and the Caddy directories.
RUN useradd --uid 10001 --no-create-home --home-dir /app app \
 && chown -R app:app /app/storage /app/bootstrap/cache /data/caddy /config/caddy
USER app
EXPOSE 8000
ENTRYPOINT ["/app/docker/entrypoint.sh"]
CMD ["serve"]
