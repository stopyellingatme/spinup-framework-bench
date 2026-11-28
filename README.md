# spinup-framework-bench

This repository holds the framework apps of the spinup framework comparison. The comparison measures spinup and similar full-stack frameworks on one CPU core and on two CPU cores, with the same machine, the same PostgreSQL, the same data, and the same HTTP contract.

- The contract: [ADR 0042](https://github.com/stopyellingatme/spinup/blob/main/docs/adr/0042-framework-comparison.md) in the spinup repository.
- The work: [epic #79](https://github.com/stopyellingatme/spinup/issues/79) in the spinup repository.
- The harness, the load generator, and the conformance checker: `scripts/perf/fw/` and `scripts/perf/loadgen/` in the spinup repository. The harness runs the apps of this repository as images.

This repository holds no results. The results go to `perf/baseline/frameworks/` in the spinup repository, with the commit of the harness and the commit of this repository.

## Layout

Each framework gets one directory, `apps/<framework>/`, with these files:

- `Dockerfile`: a linux/arm64 image with pinned base images (tag and digest).
- The lockfiles of the framework (for example `Gemfile.lock`, `composer.lock`, `uv.lock`, `mix.lock`, `bun.lock`, `go.sum`, `Cargo.lock`).
- `mapping.json`: the notes mapping of the conformance checker (ADR 0042, section 8.6).
- `CONFIG.md`: the configuration sheet. Each value (server, worker count, pool size, memory setting) has a source URL. A row is not published with a value that nobody verified (ADR 0042, section 2).

## Rules

1. Each app follows the production guide of its framework. The app issue in the spinup repository names the guide.
2. Each app uses the neutral schema and the HTTP contract of ADR 0042, section 9. The conformance checker must pass before any measured window.
3. A change of an app after the community review (ADR 0042, section 20) gets a new run of that app.
4. The maintainers of each framework can open an issue or a pull request here. The review stays open for 14 days or until a maintainer answers.

## License

MIT. See `LICENSE`. Each app also lists the licenses of the third-party files that it ships.
