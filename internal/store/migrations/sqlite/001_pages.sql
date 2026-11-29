-- Textos das páginas internas. Cada linha é uma página em /app/{slug}.
-- Para criar uma página nova, adicione uma linha aqui (ou num novo arquivo
-- 002_*.sql) e um item no menu em internal/web/menu.go.

CREATE TABLE IF NOT EXISTS pages (
  slug  TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  body  TEXT NOT NULL
);

INSERT OR IGNORE INTO pages (slug, title, body) VALUES
  ('hello', 'Hello world', 'Olá! Este é o ponto de partida do seu app. Edite este texto direto no banco, na tabela pages.'),
  ('sobre', 'Sobre', 'Este app foi criado a partir do Starter Go: layout pronto, banco SQLite ou MySQL, e deploy no Coolify com um clique.');
