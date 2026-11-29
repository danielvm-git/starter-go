//go:build mysql

package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/danielvm-git/starter-go/internal/config"
)

// Driver é o banco compilado neste binário.
const Driver = "mysql"

//go:embed migrations/mysql/*.sql
var migrationsFS embed.FS

// Open conecta no MySQL usando cfg.DatabaseDSN, por exemplo:
//
//	app:senha@tcp(10.0.1.5:3306)/app?tls=true
//
// No HeatWave da Oracle o endpoint é privado: o app precisa estar na mesma VCN.
func Open(ctx context.Context, cfg config.Config) (*SQLStore, error) {
	if cfg.DatabaseDSN == "" {
		return nil, errors.New("DATABASE_DSN não definido (ex.: app:senha@tcp(10.0.1.5:3306)/app?tls=true)")
	}

	mc, err := mysql.ParseDSN(cfg.DatabaseDSN)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_DSN inválido: %w", err)
	}
	mc.ParseTime = true

	db, err := sql.Open("mysql", mc.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("abrir mysql: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Espera até ~30s: no compose o MySQL costuma subir depois do app.
	if err := pingWithRetry(ctx, db, 15, 2*time.Second); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("conectar no mysql: %w", err)
	}

	sub, err := fs.Sub(migrationsFS, "migrations/mysql")
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return newSQLStore(db, sub), nil
}
