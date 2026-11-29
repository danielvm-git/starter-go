#!/usr/bin/env bash
# Preflight: o mesmo que o CI roda. Cobre as duas variantes de banco.
set -euo pipefail
for tags in "" "mysql"; do
  echo "== variante: ${tags:-sqlite}"
  go vet -tags "$tags" ./...
  if command -v golangci-lint >/dev/null 2>&1; then
    golangci-lint run --build-tags "$tags" ./...
  else
    echo "SKIP: golangci-lint fora do PATH (o CI roda num job próprio)"
  fi
  go test -tags "$tags" ./... -count=1 -timeout 120s
  CGO_ENABLED=0 go build -tags "$tags" -o /dev/null ./cmd/starter
done
