# Buffalo app of the framework benchmark (ADR 0042, issue #96).
# Build: docker build -t fwbench-app-buffalo:1 .
# The base images are pinned by digest. Checked on 2026-11-28 (linux/arm64/v8 present).
FROM golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
ENV GOTOOLCHAIN=local CGO_ENABLED=0 GOFLAGS=-p=2
RUN apk add --no-cache git
# The Buffalo CLI builds the binary. Its last release is v0.18.14 (the CLI repository is
# github.com/gobuffalo/cli). The application pins github.com/gobuffalo/buffalo v1.1.4 in go.mod.
RUN go install github.com/gobuffalo/cli/cmd/buffalo@v0.18.14
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# --environment production sets GO_ENV=production in the binary. -k skips the asset pipeline
# (the API has none). The binary embeds the migrations and database.yml and has the command migrate.
RUN buffalo build --environment production --skip-template-validation -k --ldflags "-s -w" -o /out/app

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/app /app
# Go 1.21 and later initialise packages in the order of their import paths. The package models
# then runs pop.Connect before the generated package "a" loads the embedded database.yml, so
# Pop finds no configuration. The file on disk (the working directory is /) fixes this with no
# code change. The embedded copy stays the same file.
WORKDIR /
COPY database.yml /database.yml
USER nonroot
EXPOSE 3000
ENTRYPOINT ["/app"]
