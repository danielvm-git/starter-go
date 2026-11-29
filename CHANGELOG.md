# Changelog

Todas as mudanças relevantes deste projeto. O formato segue o
[Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e as versões
seguem o [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [0.1.0] - 2026-11-29

### Adicionado
- Landing page com hero, botões de ação e rodapé com a versão.
- App interno com header e footer fixos e só o canva rolando.
- Menu lateral com duas seções ("Início" e "Informações") e as páginas
  Hello world e Sobre, com texto vindo da tabela `pages`.
- Dois sabores de banco escolhidos no build: SQLite (padrão) e MySQL (`-tags mysql`).
- Migrations embutidas no binário, aplicadas ao subir.
- Rotas `/healthz` e `/version`, e comando `starter healthcheck` para o Docker.
- Dockerfile multi-stage com imagem distroless e usuário sem privilégios.
- Templates do Coolify para SQLite e MySQL.
- Tokens de design baseados no DESIGN.md do Notion.
