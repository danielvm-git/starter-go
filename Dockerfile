# syntax=docker/dockerfile:1
#
# Uma imagem por banco:
#   docker build --build-arg DB=sqlite -t starter:sqlite .
#   docker build --build-arg DB=mysql  -t starter:mysql  .
#
# A versão vem do arquivo VERSION (atualizado pelo big-release).

ARG GO_VERSION=1.23

# Compila na arquitetura do runner e gera o binário para a de destino
# (amd64 ou arm64), sem emulação.
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build
ARG DB=sqlite
ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -tags "${DB}" \
      -ldflags "-s -w -X github.com/danielvm-git/starter-go/internal/version.Version=$(cat VERSION)" \
      -o /out/starter ./cmd/starter \
 && mkdir -p /out/data

# Imagem final sem shell nem gerenciador de pacotes (~15 MB).
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/starter /app/starter
# Pasta do SQLite já com o dono certo: volumes novos herdam essa permissão.
COPY --from=build --chown=65532:65532 /out/data /data

ENV PORT=8080 \
    DATABASE_PATH=/data/app.db
EXPOSE 8080
VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD ["/app/starter", "healthcheck"]

USER nonroot:nonroot
ENTRYPOINT ["/app/starter"]
