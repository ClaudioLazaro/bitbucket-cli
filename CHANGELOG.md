# Changelog

Todas as mudanças relevantes deste projeto são documentadas aqui. O formato
segue [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e o projeto
usa [Semantic Versioning](https://semver.org/lang/pt-BR/).

## [Unreleased]

## [0.2.0] - 2026-12-18

### Adicionado (itens estruturantes)

- **OAuth 2.0**: `bk auth login --web` (authorization code com callback local,
  state aleatório e troca de código), refresh automático de access tokens
  expirados antes de cada comando, `bk auth refresh`, `auth token`/`auth status`
  com renovação, endpoints configuráveis (`BK_OAUTH_AUTHORIZE_URL`,
  `BK_OAUTH_TOKEN_URL`) e consumer por flags/env/credencial
  (`BK_CLIENT_ID`/`BK_CLIENT_SECRET`).
- **Extensões**: `bk extension list/install/upgrade/remove` (clone em
  `<config>/extensions/bk-<nome>`, verificação do executável `bk-<nome>`) e
  dispatch `bk <nome>` antes do Cobra com propagação de exit code.
- **MCP server**: `bk mcp serve [--read-only]` em JSON-RPC 2.0 stdio com
  ferramentas de repos, PRs, pipelines, `commit status`, `search code`,
  `api_get`/`api_request`; skill de agente em `skills/bk/SKILL.md`.
- **Upgrade e distribuição**: `bk upgrade [--check] [--force]` com comparação
  semver, download do release, validação SHA256 contra `checksums.txt`,
  extração tar.gz/zip e troca atômica do binário; workflow de release gera
  SBOM SPDX (`bk.spdx.json`) e assina `checksums.txt` com cosign keyless
  (`checksums.txt.sig`/`.pem`).
- **Cloud restante**: `source list/cat/diff/patch`, `tag list/view/create/delete`,
  `commit list/view`, `commit comment list/add/edit/delete`,
  `commit report list/view/set/delete`, `commit annotation list/set/delete`,
  `deployment list/view`, `deployment environment list/create/delete`,
  `deployment variable list/set/delete`, `pr queue list/items/remove` e
  `pr merge` tratando 202 de merge queue, `branch model` (`--settings`,
  `--effective`), `repo default-reviewer list/add/remove`, `repo permission
  list/set/remove`, `pipeline schedule list/create/enable/disable/delete` e
  `workspace variable list/set/delete`.
- **Data Center**: adapters REST 1.0 para pull requests (list com filtros
  client-side, view, create com fromRef/toRef/reviewers, edit com version,
  merge com version/strategyId, decline, reopen, approve/unapprove, comments via
  activities e POST comments, diff em streaming e commits), default branch via
  `/branches/default` e build statuses via `/rest/build-status/1.0`.

### Adicionado (segunda rodada estruturante)

- **Upgrade/assinatura**: `bk upgrade --verify-signature` verifica a assinatura
  keyless do checksums com `cosign` (identidade restrita ao workflow GitHub
  Actions do repositório); workflow gera `.deb`/`.rpm` via nfpm e manifests
  Homebrew/Scoop/Winget (`internal/release` + `script/gen-packaging`).
- **Pipelines**: `pipeline cache list/delete`, `pipeline runner
  list/get/create/update/delete`, `workspace runner ...`, `pipeline ssh-key
  get/set/delete`, `pipeline known-host list/get/add/update/delete`,
  `pipeline test-report` (resumo/casos/motivos) e `workspace oidc [--keys]`.
- **Workspace/projetos**: CRUD de projetos (`workspace project
  view/create/edit/delete`) e permissões explícitas de projeto para usuários e
  grupos (`workspace project permission list/set/remove`).
- **Repositório/PR**: `repo watchers`, `repo forks` e `pr comment
  edit/delete/resolve/unresolve`.
- **Data Center**: `branch create/delete` via branch-utils, `branch get`
  (via `branches?filterText`), `commit list/view`, `source list/cat/diff/patch`
  (browse/raw/diff REST 1.0) e default branch fallback em `branch create`.

- **Ergonomia**: renderização segura de Markdown no terminal em `pr view` e
  `pr comments` (títulos, blocos/inline code, ênfase, links, listas e citações;
  escapes ANSI removidos da entrada) e `--editor` em `repo edit`/`webhook edit`.

### Corrigido

- Paginação `GetAll` não entra mais em panic quando `--limit` cruza páginas
  (qualquer endpoint que devolva páginas menores que o pedido).
- Retry deixou de repetir `POST`/`PATCH` (evita PR/pipeline/comentário em
  duplicidade), agora observa cancelamento do contexto, limita `Retry-After` a
  30s e adiciona jitter.
- `resolveURL` recusa downgrade de esquema (`https` → `http`) em URLs absolutas
  retornadas pela API.
- Logs de pipeline, diffs, arquivos de snippet e downloads são transmitidos em
  streaming, sem corte silencioso em 64 MiB; respostas JSON que excedem 64 MiB
  retornam erro explícito.
- Timeout de 60s deixa de abortar downloads/logs em andamento (streaming usa o
  contexto; JSON/uploads mantêm o timeout ajustável por `BK_HTTP_TIMEOUT`).
- `pipeline logs --follow` transmite bytes novos por offset sem bufferizar o
  log inteiro; `pr diff --name-only` faz parsing em streaming.
- `pr checks --watch` espera checks aparecerem (lista vazia conta como
  pendente) e consulta todos os status para não perder pendentes além de
  `--limit`.
- URLs de `browse` preservam `/` em branches como `feature/x` (escape por
  segmento); comparação de host trata IPv6 corretamente.
- `config set git_protocol http` é rejeitado com mensagem clara (somente
  `https`/`ssh`).
- `--hostname` global deixa de ser sombreado por flags locais em `auth`;
  `auth token --hostname outro` retorna o token armazenado do outro host.
- `auth logout` remove a credencial dos dois backends e falha se o keyring não
  puder ser limpo; `auth login --insecure-storage` limpa entrada antiga do
  keyring.
- `auth login`, `auth status`, `auth logout` e `auth token` respeitam o
  `--hostname` global; `--hostname` não muta mais `BK_HOST` no processo.
- Data Center: parsing de remotes com path de contexto e porta SSH (`:7999`),
  `CloneURL` aceita links `http`/`ssh`, `repo edit` envia payload DC
  (`public`/`description`), `repo list` rejeita `--role`/`--sort` em vez de
  ignorar, `repo create` respeita `--public` e campos `public`/`scmId` são
  lidos.
- URLs de `browse` no Data Center usam `/browse/` e
  `/pull-requests/{id}/overview`, com escape de branch/path.
- `pr create --update` falha quando não existe PR aberto para atualizar;
  `pr edit`/`--update` conseguem limpar descrição e alternar draft; erro de
  `git.CommitBody` não é mais descartado.
- `api`: `-f a.b=1` em GET vira parâmetro `a.b=1` (em vez de `map[...]`);
  `--include` exibe status/headers mesmo em erro; `-H Authorization` tem
  precedência sobre a credencial.
- `resolvePipeline` procura builds em todas as páginas; UUID com chave
  desbalanceada é rejeitado.
- `ReadLine`/`ReadPassword` compartilham um reader (não perdem linhas em
  múltiplos prompts).
- TSV sanitiza abas/quebras; largura de tabela considera caracteres largos
  (CJK/emoji).
- `browse` funciona sem login e offline; `snippet`, `workspace`, `search` e
  `repo list` inferem workspace do repositório/remote.

### Adicionado

- Saída: validação de `--json=campos` com lista de campos disponíveis no
  `--help`, campos aninhados (`author.display_name`), preservação de números
  grandes/ordem, `--jq` (gojq), funções de template (`timeago`, `truncate`,
  `indent`, `tablerow`), mensagens de lista vazia, pager configurável e
  `--jq` em `bk api`.
- Auth: `auth switch`, `auth setup-git`, `auth git-credential` (hidden),
  `auth login --insecure-storage`, `auth status --skip-verify`, aviso de HTTP
  sem TLS.
- PR: `pr status`, `pr edit`, `pr ready`, alias `pr close`, `pr list --search`,
  `pr list --base/--head` com completion dinâmica, `pr comment --reply-to`,
  `pr comment --editor`, `pr create/edit --editor`, `pr diff --name-only`,
  `pr checks --watch` e exit code 8 para checks pendentes, checkout de fork com
  remote e fallback `refs/pull-requests/{id}/from`.
- Pipeline: `pipeline watch`, `pipeline logs --follow`, `pipeline logs` e
  `pr view`/`pr diff` com pager, exclusão de variável por chave.
- Comandos: `download get`, `webhook edit`, `branch create`/`delete`,
  `commit status list/create`, `workspace project list`, `repo create` sem
  owner explícito, `repo clone --ssh` via `git_protocol` configurável.
- Config: chaves `git_protocol`, `editor`, `pager`; variáveis `BK_HTTP_TIMEOUT`,
  `BK_GIT_PROTOCOL`, `BK_EDITOR`, `BK_PAGER`.
- Cancelamento gracioso via `SIGINT`/`SIGTERM` (exit 130); `User-Agent` inclui
  versão/plataforma.
- Completions dinâmicas de workspaces/projetos/branches.
- Testes expandidos (unitários e integração) e CI com `go test -race`.

## [0.1.2] - 2026-11-05

### Corrigido

- `pr create` não sobrescreve mais um pull request aberto. Quando já existe PR
  aberto da mesma origem para o mesmo destino, o Bitbucket Cloud responde ao
  POST **atualizando o PR existente** (título, descrição, revisores) em vez de
  recusar; o comando agora confere antes e falha mostrando o PR. Para alterar
  de propósito, `--update` faz um PUT explícito no PR existente.
- `pr create --fill --head <branch>` lê o assunto e o corpo do último commit
  **dessa branch** (local ou `origin/<branch>`), e não do HEAD do clone.
- `pipeline list` mostra a branch de origem nas pipelines de pull request
  (`target.source`), que antes saíam com a coluna vazia.

## [0.1.1] - 2026-11-05

### Corrigido

- `pr list` e `pr view` não quebram mais quando a API devolve `summary` como
  objeto `{raw, markup, html}`. O texto é extraído e `--json` continua emitindo
  uma string.
- `pipeline logs` envia `Accept: text/plain`, segue o redirecionamento 307 para
  o storage sem vazar o `Authorization` e tenta `Accept: */*` quando o host
  responde 406.
- `pipeline logs --step` aceita índice 1-based, nome do step ou UUID; a tabela
  de `pipeline view` agora mostra o índice.

## [0.1.0] - 2026-11-05

Primeira versão funcional. Foco em Bitbucket Cloud, com camada de host
preparada para Data Center.

### Adicionado

- Cliente REST Cloud 2.0 com Basic auth (API token), Bearer (access token) e
  PAT de Data Center, retry com backoff e dicas para 401/403/404.
- Paginação por cursor `next` no Cloud e `nextPageStart` no Data Center.
- Configuração por host, `BK_*`, keyring do SO e fallback `credentials.json`
  com permissão `0600`.
- Descoberta de repositório por `-R`, `BK_REPO` e remotes HTTPS/SSH do git.
- Comandos `auth` (`login`, `logout`, `status`, `token`).
- Comandos `repo` (`list`, `view`, `create`, `clone`, `fork`, `edit`, `delete`).
- Comandos `pr` (`list`, `view`, `create`, `checkout`, `merge`, `decline`,
  `reopen`, `approve`, `unapprove`, `request-changes`, `comment`, `comments`,
  `diff`, `checks`, `commits`).
- Comandos `pipeline` (`list`, `view`, `run`, `stop`, `logs`, `variable`).
- Comandos `workspace` (`list`, `view`, `members`).
- Comandos `snippet` (`list`, `view`, `create`, `clone`, `delete`).
- Comandos `download` (`list`, `upload`, `delete`).
- Comandos `webhook` (`list`, `view`, `create`, `delete`).
- Comandos `branch` (`list`, `restriction list/create/delete`).
- Comandos `ssh-key` e `gpg-key` (`list`, `add`, `delete`).
- `search code` (best-effort, com aviso de depreciação).
- `api` com `--field`, `--raw-field`, `--header`, `--input`, `--paginate`,
  `--include` e `--silent`.
- `browse`, `config`, `alias`, `completion`, `version`.
- Saída `--json`, `--json=campos` e `--template`; TSV sem TTY.
- Aliases de comando e completion para bash, zsh, fish e PowerShell.
- Referência de comandos gerada (`docs/commands.md`) e teste que detecta
  documentação desatualizada.
- Suíte de testes com API falsa, e2e do binário compilado e `-race`.
- CI de lint/testes (`ci.yml`) e build multi-plataforma (`build.yml`) com
  snapshot na `main` e release por tag `v*`, incluindo checksums.

### Limitações conhecidas

- Data Center: somente autenticação, repositórios, branches, browse e `api`.
- Cloud: sem issues/wikis (removidos pela Atlassian em 20/08/2026).
- OAuth web ainda não implementado.
- Code search do Cloud anunciado para depreciação em novembro/2026.
- Sem extensões, pager ou renderização de Markdown.
- `download upload` usa arquivo temporário para multipart, não streaming puro.

[Unreleased]: https://github.com/ClaudioLazaro/bitbucket-cli/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/ClaudioLazaro/bitbucket-cli/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/ClaudioLazaro/bitbucket-cli/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/ClaudioLazaro/bitbucket-cli/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/ClaudioLazaro/bitbucket-cli/releases/tag/v0.1.0
