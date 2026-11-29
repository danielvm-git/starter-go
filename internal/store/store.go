// Package store acessa o banco de dados.
//
// O banco é escolhido no build:
//   - padrão (sem tags): SQLite, arquivo em DATABASE_PATH
//   - go build -tags mysql: MySQL, conexão em DATABASE_DSN
//
// O resto do app só conhece o tipo Page e os métodos do SQLStore, então
// trocar de banco não muda nada fora deste pacote.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"
)

// Page é o conteúdo de uma página interna, guardado na tabela pages.
type Page struct {
	Slug  string
	Title string
	Body  string
}

// ErrNotFound indica que não existe página com o slug pedido.
var ErrNotFound = errors.New("página não encontrada")

// SQLStore implementa o acesso ao banco com database/sql.
// As queries usam placeholders "?", aceitos pelo SQLite e pelo MySQL.
type SQLStore struct {
	db         *sql.DB
	migrations fs.FS
}

func newSQLStore(db *sql.DB, migrations fs.FS) *SQLStore {
	return &SQLStore{db: db, migrations: migrations}
}

// Page busca uma página pelo slug.
func (s *SQLStore) Page(ctx context.Context, slug string) (Page, error) {
	var p Page
	err := s.db.QueryRowContext(ctx,
		`SELECT slug, title, body FROM pages WHERE slug = ?`, slug,
	).Scan(&p.Slug, &p.Title, &p.Body)
	if errors.Is(err, sql.ErrNoRows) {
		return Page{}, ErrNotFound
	}
	if err != nil {
		return Page{}, fmt.Errorf("buscar página %q: %w", slug, err)
	}
	return p, nil
}

// Ping confirma que o banco responde (usado pelo /healthz).
func (s *SQLStore) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// Close fecha a conexão com o banco.
func (s *SQLStore) Close() error {
	return s.db.Close()
}

// Migrate aplica, em ordem alfabética, os arquivos .sql que ainda não
// constam na tabela schema_migrations. Cada arquivo roda numa transação.
func (s *SQLStore) Migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx,
		`CREATE TABLE IF NOT EXISTS schema_migrations (version VARCHAR(255) NOT NULL PRIMARY KEY)`,
	); err != nil {
		return fmt.Errorf("criar schema_migrations: %w", err)
	}

	files, err := fs.Glob(s.migrations, "*.sql")
	if err != nil {
		return fmt.Errorf("listar migrations: %w", err)
	}
	sort.Strings(files)

	for _, name := range files {
		var applied int
		if err := s.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, name,
		).Scan(&applied); err != nil {
			return fmt.Errorf("consultar migration %s: %w", name, err)
		}
		if applied > 0 {
			continue
		}
		raw, err := fs.ReadFile(s.migrations, name)
		if err != nil {
			return fmt.Errorf("ler migration %s: %w", name, err)
		}
		if err := s.apply(ctx, name, string(raw)); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLStore) apply(ctx context.Context, name, src string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar migration %s: %w", name, err)
	}
	defer tx.Rollback() //nolint:errcheck // sem efeito depois do Commit

	for _, stmt := range SplitStatements(src) {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (version) VALUES (?)`, name,
	); err != nil {
		return fmt.Errorf("registrar migration %s: %w", name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("concluir migration %s: %w", name, err)
	}
	return nil
}

// SplitStatements divide um arquivo .sql em comandos.
//
// Regra simples: um comando termina quando uma linha termina em ";".
// Linhas vazias e comentários "--" no início da linha são ignorados.
func SplitStatements(src string) []string {
	var out []string
	var b strings.Builder
	for _, line := range strings.Split(src, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "--") {
			continue
		}
		b.WriteString(line)
		b.WriteString("\n")
		if strings.HasSuffix(t, ";") {
			stmt := strings.TrimSuffix(strings.TrimSpace(b.String()), ";")
			out = append(out, stmt)
			b.Reset()
		}
	}
	if rest := strings.TrimSpace(b.String()); rest != "" {
		out = append(out, rest)
	}
	return out
}

// pingWithRetry espera o banco ficar disponível (útil quando o app sobe
// antes do banco, como no docker compose).
func pingWithRetry(ctx context.Context, db *sql.DB, attempts int, wait time.Duration) error {
	var err error
	for i := 0; i < attempts; i++ {
		if err = db.PingContext(ctx); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
	return err
}
