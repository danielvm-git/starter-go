// Package version guarda a versão do app.
//
// O valor é injetado no build a partir do arquivo VERSION (que o big-release
// atualiza a cada release):
//
//	go build -ldflags "-X github.com/danielvm-git/starter-go/internal/version.Version=$(cat VERSION)"
package version

// Version é a versão semântica sem o prefixo "v" (ex.: 0.1.0).
var Version = "0.0.0-dev"
