# Starter Go

Ponto de partida para novos apps: landing page, app interno com layout
pronto, banco SQLite ou MySQL, e deploy no Coolify com um clique.

O app vem com duas páginas de exemplo, **Hello world** e **Sobre**, em duas
seções do menu lateral. Elas existem para mostrar como criar páginas e
seções novas. O texto de cada uma fica no banco, na tabela `pages`.

## Primeiros passos

```bash
# 1. Troque o caminho do módulo pelo do seu repositório
grep -rl 'github.com/danielvm-git/starter-go' . | xargs perl -pi -e 's#github.com/danielvm-git/starter-go#github.com/SEU-USUARIO/SEU-APP#g'

# 2. Baixe as dependências e gere o go.sum (faça commit dele)
go mod tidy

# 3. Rode
make run        # http://localhost:8080
make test
```

Antes do primeiro commit, ative os hooks: `git config core.hooksPath .githooks`
(veja `CONVENTIONS.md`).

Requer Go 1.23 ou mais novo. Não precisa de CGO.

## Layout

```
┌──────────────┬──────────────────────────────────────┐
│ 1 marca      │ 2 barra superior (busca, ver site)   │  64px fixo
├──────────────┼──────────────────────────────────────┤
│ 3 menu       │ 5 título da página                   │
│   Início     │   texto vindo da tabela pages        │  só esta área rola
│   Informações│                                      │
├──────────────┼──────────────────────────────────────┤
│ 4 perfil     │ 9 rodapé (versão, links)             │  52px fixo
└──────────────┴──────────────────────────────────────┘
```

| Onde mexer | Arquivo |
|---|---|
| Menu lateral (seções e itens) | `internal/web/menu.go` |
| Estrutura do app (zonas 1 a 9) | `internal/web/templates/app.html` |
| Landing page | `internal/web/templates/landing.html` |
| Rodapé, logo e ícones | `internal/web/templates/partials.html` |
| Cores, fontes, cantos, espaçamentos | `internal/web/static/css/tokens.css` |
| Textos das páginas (dados iniciais) | `internal/store/migrations/*/001_pages.sql` |

## Criar uma página nova

1. Crie uma migration nova com o texto, nos dois bancos:

   ```sql
   -- internal/store/migrations/sqlite/002_contato.sql
   INSERT OR IGNORE INTO pages (slug, title, body) VALUES
     ('contato', 'Contato', 'Fale com a gente pelo e-mail ...');
   ```

   ```sql
   -- internal/store/migrations/mysql/002_contato.sql
   INSERT IGNORE INTO pages (slug, title, body) VALUES
     ('contato', 'Contato', 'Fale com a gente pelo e-mail ...');
   ```

2. Adicione o item no menu, em `internal/web/menu.go`:

   ```go
   {Slug: "contato", Label: "Contato", Icon: "info"},
   ```

Pronto: a página fica em `/app/contato`. Para uma **seção nova** no menu
(um novo divisor), adicione outro `MenuSection` com seu `Label`.

As migrations rodam sozinhas quando o app sobe, uma única vez cada. No texto,
uma linha em branco vira um novo parágrafo. Nos arquivos `.sql`, cada comando
termina numa linha que acaba em `;`.

## Banco de dados

O banco é escolhido no build, por build tag:

| | SQLite (padrão) | MySQL |
|---|---|---|
| Build | `go build ./cmd/starter` | `go build -tags mysql ./cmd/starter` |
| Configuração | `DATABASE_PATH` (padrão `data/app.db`) | `DATABASE_DSN` |
| Imagem | `:X.Y.Z-sqlite` | `:X.Y.Z-mysql` |
| Bom para | protótipo, MVP, site interno | vários usuários, mais de uma instância |

O SQLite roda em modo WAL com uma conexão só. Para MySQL local:
`make run-mysql` (sobe o app e um MySQL 8.4 com docker compose).

## Variáveis de ambiente

| Variável | Padrão | Para quê |
|---|---|---|
| `PORT` | `8080` | Porta HTTP |
| `APP_NAME` | `Starter` | Nome no logo, títulos e rodapé |
| `REPO_URL` | `https://github.com/danielvm-git/starter-go` | Links GitHub e Changelog |
| `DATABASE_PATH` | `data/app.db` | Arquivo do SQLite |
| `DATABASE_DSN` | (vazio) | Conexão MySQL, ex.: `app:senha@tcp(10.0.1.5:3306)/app?tls=true` |

## Rotas

| Rota | O que faz |
|---|---|
| `/` | Landing page |
| `/app` | Redireciona para o primeiro item do menu |
| `/app/{slug}` | Página interna com o texto da tabela `pages` |
| `/healthz` | `ok` se o banco responde (usado pelo Coolify) |
| `/version` | `{"version":"0.1.0"}` |

## Deploy no Coolify

**Template SQLite (um clique).** Use `deploy/coolify/starter-sqlite.yaml`
como template de serviço, ou crie um recurso "Docker Compose" apontando
para este repositório (usa o `docker-compose.yml`). O volume `starter-data`
guarda o banco: sem ele, os dados somem a cada deploy.

**Template MySQL.** Crie o banco antes, depois use
`deploy/coolify/starter-mysql.yaml` e preencha `DATABASE_DSN`. Com o
HeatWave Always Free da Oracle, o endpoint do banco é privado: rode o
Coolify numa VM da mesma VCN e libere a porta 3306 só para ela.

Os templates usam a variável `SERVICE_FQDN_APP_8080`, que faz o Coolify
gerar o domínio e o HTTPS. Confira o nome na documentação da sua versão
do Coolify: versões mais novas também aceitam `SERVICE_URL_APP_8080`.

## Releases com big-release

A versão fica no arquivo `VERSION` e aparece no rodapé, no `/version` e
no log de inicialização.

1. Faça commits no padrão Conventional Commits (`feat:`, `fix:`, ...).
2. A cada push na `main`, depois que o CI passa, `.github/workflows/release.yml` roda o
   [big-release](https://github.com/danielvm-git/big-release) com a
   configuração de `.big-release.yml`: ele decide a versão, atualiza o
   `CHANGELOG.md`, cria a tag e o GitHub Release. Em seguida o workflow
   grava a versão no `VERSION` e nos templates de `deploy/coolify/`
   num commit `[skip ci]`.
3. Se saiu versão nova, o mesmo job publica as duas imagens no GitHub
   Container Registry (`:X.Y.Z-sqlite` e `:X.Y.Z-mysql`),
   para amd64 e arm64.

Para republicar a imagem da versão atual: `gh workflow run Release`.

Para ver o que sairia sem publicar nada: `big-release --dry-run`.

Réplicas na mesma estrutura: Node/TypeScript, Python e PHP.

## Estrutura

```
cmd/starter/            main: servidor HTTP e comando healthcheck
internal/config/        variáveis de ambiente
internal/store/         banco: SQLite (padrão) ou MySQL (-tags mysql) e migrations
internal/web/           rotas, menu, templates e CSS (tudo embutido no binário)
deploy/coolify/         templates de serviço do Coolify
Dockerfile              imagem distroless; --build-arg DB=sqlite|mysql
```

## Licença

MIT. Veja [LICENSE](LICENSE).
