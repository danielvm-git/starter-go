// Package config lê a configuração do app a partir de variáveis de ambiente.
package config

import "os"

// Config reúne tudo o que o app precisa para subir.
type Config struct {
	// AppName aparece no logo, no título das páginas e no rodapé.
	AppName string
	// RepoURL é usado nos links "GitHub" e "Changelog" do rodapé.
	RepoURL string
	// Port é a porta HTTP (padrão 8080).
	Port string
	// DatabasePath é o arquivo do SQLite (build padrão).
	DatabasePath string
	// DatabaseDSN é a conexão do MySQL (build com -tags mysql).
	DatabaseDSN string
}

// Load lê as variáveis de ambiente, com padrões para rodar localmente.
func Load() Config {
	return Config{
		AppName:      env("APP_NAME", "Starter"),
		RepoURL:      env("REPO_URL", "https://github.com/danielvm-git/starter-go"),
		Port:         env("PORT", "8080"),
		DatabasePath: env("DATABASE_PATH", "data/app.db"),
		DatabaseDSN:  os.Getenv("DATABASE_DSN"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
