# tenantkit: generated, do not edit
# Build from the repository root: docker build -t commsgun-ui ui
FROM node:24.22.3-trixie-slim@sha256:4d00acb4bcc42c454c4eb801526f7ad7f772ea3bd4fd168c5cc2e384abcbb9d4 AS build
ENV COREPACK_ENABLE_DOWNLOAD_PROMPT=0
WORKDIR /src
RUN corepack enable
COPY . .
RUN pnpm install --frozen-lockfile && pnpm build

FROM node:24.22.3-trixie-slim@sha256:4d00acb4bcc42c454c4eb801526f7ad7f772ea3bd4fd168c5cc2e384abcbb9d4
LABEL org.opencontainers.image.source="https://github.com/davcs86/commsgun"
WORKDIR /app
COPY --from=build /src/build ./build
COPY --from=build /src/package.json ./package.json
USER 10001:10001
# XFF_DEPTH=1 assumes exactly one trusted proxy in front, the edge's Caddy, sending a single-entry
# X-Forwarded-For; behind any other proxy chain the client address (and the sign-in limit) is wrong.
ENV NODE_ENV=production HOST=0.0.0.0 PORT=9202 ADDRESS_HEADER=x-forwarded-for XFF_DEPTH=1
EXPOSE 9202
CMD ["node", "build"]
