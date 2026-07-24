FROM node:26.3.0-alpine3.23 AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web ./
RUN npm run build

FROM golang:1.26.5-alpine3.23 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY docs/embed.go docs/openapi.yaml ./docs/
COPY internal ./internal
COPY web/embed.go ./web/embed.go
COPY web/public ./web/public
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
