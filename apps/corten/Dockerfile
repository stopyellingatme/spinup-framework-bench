# syntax=docker/dockerfile:1
# The corten app of the framework benchmark (ADR 0042, issue #97).
# Build: docker build -t fwbench-app-corten:1 .
# This file follows the Dockerfile that `corten new` 0.3.0 writes. The base images are pinned by
# digest. Checked on 2026-11-28 (linux/arm64 present). The build uses two jobs on a shared machine.
FROM rust:1-trixie@sha256:e84068000361bf3d4a5ba2b7647f62893528b1eb9f847d7a23b493f5ce8ea254 AS build
WORKDIR /src
COPY Cargo.toml Cargo.lock ./
COPY migrations ./migrations
COPY src ./src
# The template links zstd (the compress feature of corten) to the libzstd of this image.
# The runtime image below has libzstd.so.1.
ENV ZSTD_SYS_USE_PKG_CONFIG=1 CARGO_BUILD_JOBS=2
RUN --mount=type=cache,id=fwbench-corten-registry,target=/usr/local/cargo/registry \
    --mount=type=cache,id=fwbench-corten-target,target=/src/target,sharing=locked \
    find . -name target -prune -o -type f -exec touch {} + \
    && cargo build --release --locked -j 2 \
    && cp target/release/fwbench-corten /server

FROM debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0
# jemalloc, preloaded, as the template image of corten does.
RUN apt-get update && apt-get install -y --no-install-recommends libjemalloc2 && rm -rf /var/lib/apt/lists/*
ENV LD_PRELOAD=libjemalloc.so.2
ENV MALLOC_CONF=background_thread:true,tcache_max:524288
WORKDIR /app
COPY --from=build /server /app/server
ENV HOST=0.0.0.0 PORT=8080
EXPOSE 8080
USER 10001:10001
ENTRYPOINT ["/app/server"]
CMD ["serve"]
