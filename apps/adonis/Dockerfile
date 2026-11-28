# node:24-slim (Node 24.x on Debian), pinned by the digest of the image index. Checked on 2026-11-28, linux/arm64 present.
# The stages follow the Dockerfile of the AdonisJS deployment guide: https://docs.adonisjs.com/guides/getting-started/deployment
FROM node:24-slim@sha256:873f586f3794f52281bd039bf02c048a0be08fde619338f9941bad1eb6b34530 AS base
WORKDIR /app

# All dependencies, for the TypeScript build.
FROM base AS deps
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund

# The production build: "node ace build" writes the JavaScript output to ./build.
FROM deps AS build
COPY . .
RUN node ace build

# The production dependencies of the build output only.
FROM base AS prod-deps
COPY --from=build /app/build/package.json /app/build/package-lock.json ./
RUN npm ci --omit=dev --no-audit --no-fund

FROM base
ENV NODE_ENV=production HOST=0.0.0.0 PORT=3333 LOG_LEVEL=warn TZ=UTC SESSION_DRIVER=database
COPY --from=build /app/build /app
COPY --from=prod-deps /app/node_modules /app/node_modules
COPY docker/entrypoint.sh /usr/local/bin/entrypoint.sh
# The image user "node" (uid 1000) runs the app. It writes only /app/tmp.
RUN mkdir -p /app/tmp && chown node:node /app/tmp
USER node
EXPOSE 3333
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
CMD ["serve"]
