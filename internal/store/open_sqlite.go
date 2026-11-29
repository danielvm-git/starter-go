//go:build !mysql

package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	// Driver SQLite em Go puro: o build continua com CGO_ENABLED=0.
	_ "modernc.org/sqlite"

	"github.com/danielvm-git/starter-go/internal/config"
)

// Driver é o banco compilado neste binário.
const Driver = "sqlite"

//go:embed migrations/sqlite/*.sql
var migrationsFS embed.FS

// Open abre (e cria, se preciso) o arquivo SQLite em cfg.DatabasePath.
func Open(ctx context.Context, cfg config.Config) (*SQLStore, error) {
	if err := os.MkdirAll(filepath.Dir(cfg.DatabasePath), 0o755); err != nil {
		return nil, fmt.Errorf("criar pasta do banco: %w", err)
	}

	// WAL permite leituras enquanto há escrita; busy_timeout evita erros
	// "database is locked" em picos.
	dsn := "file:" + cfg.DatabasePath +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)" +
		"&_pragma=foreign_keys(1)" +
		"&_pragma=synchronous(NORMAL)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("abrir sqlite: %w", err)
	}
	// O SQLite aceita um escritor por vez; uma conexão só é o mais simples.
	db.SetMaxOpenConns(1)

	if err := pingWithRetry(ctx, db, 3, time.Second); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("conectar no sqlite: %w", err)
	}

	sub, err := fs.Sub(migrationsFS, "migrations/sqlite")
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return newSQLStore(db, sub), nil
}
