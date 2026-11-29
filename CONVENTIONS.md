# Convenções — starter-go

Segue a metodologia [bigpowers](https://github.com/danielvm-git/bigpowers), no
mesmo padrão dos repositórios `bigbase-canary-*`. Este arquivo é o recorte que
vale para este starter.

## Conventional Commits e versionamento semântico

Todo commit segue o [Conventional Commits 1.0.0](https://www.conventionalcommits.org/pt-br/v1.0.0/).
A versão segue o [SemVer 2.0.0](https://semver.org/lang/pt-BR/) e é decidida no
release pelo `big-release`, a partir do histórico de commits. Ninguém escolhe a
versão à mão.

**Formato:** `<tipo>(<escopo>): <descrição>` (espaço depois dos dois-pontos).

- `feat`: sobe o minor (funcionalidade nova)
- `fix`: sobe o patch (correção)
- `perf`: sobe o patch (desempenho)
- `docs`, `chore`, `style`, `refactor`, `test`, `build`, `ci`: não sobem versão (a não ser com breaking change)
- `BREAKING CHANGE:` no rodapé, ou `!` depois do tipo: sobe o major

## Git e GitHub

- Trabalho novo entra por branch e PR para a `main`. O CI precisa estar verde antes do merge.
- **Atribuição:** NUNCA use `Co-authored-by:` nem rodapés de agente de IA. O hook
  `commit-msg` e o CI recusam esses commits.
- `VERSION` e `CHANGELOG.md` são do `big-release`: não edite à mão.
- Use `gh` para operações no GitHub (`gh run watch`, `gh pr checks`), não a API REST direto.
- Não crie issues a partir de workflows automáticos.

## Hooks (`hook-commits`, adaptado)

Num clone novo: `git config core.hooksPath .githooks` (ou `make hooks`).

- `.githooks/pre-commit` roda `scripts/preflight.sh`: Preflight vermelho bloqueia o commit.
- `.githooks/commit-msg` roda `scripts/check-commits.sh`: confere o Conventional Commits e a falta de atribuição de IA.

## Sempre verde

Preflight e CI precisam estar verdes antes de qualquer trabalho novo.

**Preflight:** `bash scripts/preflight.sh` (ou `make preflight`): `go vet`, `golangci-lint`, `go test` e `go build`, nas duas variantes (sem tag e `-tags mysql`).

**CI:** `.github/workflows/ci.yml` roda o mesmo Preflight, confere os commits e
faz o `docker build` com smoke test.

## Release

`.github/workflows/release.yml` roda depois do CI verde na `main`:

1. `big-release` (configurado em `.big-release.yml`) cria a tag `vX.Y.Z`, o
   `CHANGELOG.md` e o GitHub Release;
2. o workflow grava a versão no `VERSION` e nos templates de
   `deploy/coolify/`, num commit `chore(release): ... [skip ci]`;
3. publica as imagens `:X.Y.Z-sqlite` e `:X.Y.Z-mysql` no GHCR, para amd64 e arm64.

Rodar o workflow à mão (`gh workflow run Release`) só republica a imagem da
versão que está no `VERSION`.

Não publique pacotes em npm, PyPI ou Packagist: isto é um app, não uma biblioteca.

## Defeitos encontrados

Uma falha de gate que dá para reproduzir é um defeito, mesmo que apareça durante
outro trabalho. Corrija na hora (se for trivial) ou registre. "Já estava assim"
não libera um gate vermelho.

## Código defensivo

O que já existe e deve continuar existindo:

- **Timeouts** no servidor HTTP e no healthcheck.
- **Retry** na conexão com o banco ao subir (no compose o MySQL sobe depois do app).
- **Healthcheck** em `/healthz`, que consulta o banco: o Coolify e o Docker usam essa rota.
- **Migrations** numa transação por arquivo, aplicadas uma vez cada.
