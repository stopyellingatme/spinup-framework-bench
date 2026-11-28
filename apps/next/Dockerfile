# syntax=docker/dockerfile:1
# Next.js 16 standalone output on Node.js 24 (linux/arm64).
ARG NODE_IMAGE=node:24.22.3-bookworm-slim@sha256:873f586f3794f52281bd039bf02c048a0be08fde619338f9941bad1eb6b34530

FROM ${NODE_IMAGE} AS build
WORKDIR /app
ENV NEXT_TELEMETRY_DISABLED=1
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .
# The build loads lib/auth.ts, and Better Auth needs a secret. This value is for the build only.
# NEXT_BUILD_CPUS limits the build workers on the shared machine.
RUN BETTER_AUTH_SECRET=build-only-secret-0000000000000000000000 NEXT_BUILD_CPUS=2 npm run build

FROM ${NODE_IMAGE} AS run
WORKDIR /app
ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    BETTER_AUTH_TELEMETRY=0 \
    HOSTNAME=0.0.0.0 \
    PORT=3000
COPY --from=build /app/.next/standalone ./
COPY --from=build /app/.next/static ./.next/static
# The migrate command needs the whole drizzle-orm package. The standalone trace keeps only the files that the server uses.
COPY --from=build /app/node_modules/drizzle-orm ./node_modules/drizzle-orm
COPY --from=build /app/drizzle ./drizzle
COPY migrate.mjs cluster.cjs entrypoint.sh ./
USER node
EXPOSE 3000
ENTRYPOINT ["/app/entrypoint.sh"]
CMD ["serve"]
