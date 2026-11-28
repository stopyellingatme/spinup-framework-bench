# Loco app of the framework benchmark (ADR 0042, issue #94).
# Build: docker build -t fwbench-app-loco:1 .
# The base images are pinned by digest. Checked on 2026-11-28 (linux/arm64/v8 present).
# The form follows the Dockerfile template of loco-gen 1.3.1 (`cargo loco generate deployment`):
# a Rust build stage, then debian:bookworm-slim with the binary and config/.
FROM rust:1.100.0-bookworm@sha256:75d26c23c24cc6ea1cdabf0714a6bff8fd7bf3248716043fd7ae86dac7f41b94 AS builder
WORKDIR /usr/src
COPY . .
# The machine is shared: two parallel jobs. The release profile is the default of
# the scaffold (opt-level 3, no LTO).
RUN --mount=type=cache,id=fwdev-loco-registry,target=/usr/local/cargo/registry \
    --mount=type=cache,id=fwdev-loco-target,target=/usr/src/target \
    cargo build --release --locked -j 2 --bin bench_loco-cli \
 && mkdir -p /out && cp target/release/bench_loco-cli /out/bench_loco-cli

FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e
WORKDIR /usr/app
COPY --from=builder /usr/src/config config
COPY --from=builder /out/bench_loco-cli bench_loco-cli
ENV LOCO_ENV=production
USER 65532:65532
EXPOSE 5150
ENTRYPOINT ["/usr/app/bench_loco-cli"]
CMD ["start"]
