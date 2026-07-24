FROM node:26.3.0-alpine3.23 AS web
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY tsconfig.json tsconfig.app.json tsconfig.node.json vite.config.ts ./
COPY web ./web
RUN npm run build

FROM golang:1.26.5-alpine3.23 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
COPY web/embed.go ./web/embed.go
COPY --from=web /src/web/dist ./web/dist
RUN mkdir -p /out/data && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/vibe-cooking ./cmd/vibe-cooking

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/vibe-cooking /vibe-cooking
COPY --chown=65532:65532 --from=build /out/data /data
ENV DATA_DIR=/data \
    LISTEN_ADDRESS=:8080
VOLUME ["/data"]
EXPOSE 8080
ENTRYPOINT ["/vibe-cooking"]
