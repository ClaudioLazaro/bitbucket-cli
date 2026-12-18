# Roadmap do bk

O objetivo é cobrir o máximo possível da API do Bitbucket sem inventar
comportamento: cada comando precisa de endpoint documentado, payload verificado
e teste contra uma API falsa antes de ser anunciado.

## Fase 1 - fundação (concluída)

- Cliente REST Cloud 2.0 com Basic, Bearer, OAuth 2.0, retry idempotente e
  paginação por cursor.
- Camada de caminhos para Data Center e paginação por `nextPageStart`.
- Configuração por host, keyring com fallback `0600`, variáveis `BK_*`.
- Detecção de repositório por `-R`, `BK_REPO` e remotes do git.
- `auth`, `repo`, `pr`, `pipeline`, `workspace`, `snippet`, `download`,
  `webhook`, `branch` (com restrições), `ssh-key`, `gpg-key`, `search`,
  `api`, `browse`, `config`, `alias`, `completion`, `version`.
- Saída `--json`, `--json=fields`, `--template`; TSV sem TTY.
- Testes de integração e e2e com binário compilado.

## Fase 1.5 - robustez e ergonomia (concluída)

- Paginação multi-página com `--limit` corrigida para Cloud e Data Center.
- Retry apenas em métodos idempotentes, com jitter, `Retry-After` limitado a 30s
  e cancelamento por contexto; `SIGINT`/`SIGTERM` cancelam a execução.
- Streaming real de logs, diffs e downloads; respostas JSON com teto explícito.
- `--json` validado, com campos aninhados e números preservados; `--jq` (gojq);
  funções extras de template; mensagens de lista vazia; TSV sanitizado; largura
  Unicode correta; pager configurável.
- `auth switch`, `auth setup-git` + `auth git-credential`,
  `--insecure-storage`, `auth status --skip-verify`, aviso de HTTP sem TLS.
- `pr edit`, `pr ready`, `pr status`, `pr close`, `pr list --search`,
  `pr comment --reply-to`, `pr diff --name-only`, `pr checks --watch` e exit 8,
  `--editor`, checkout de fork com fallback `refs/pull-requests`.
- `pipeline watch`, `logs --follow`, busca de build em todas as páginas,
  exclusão de variável por chave.
- `download get`, `webhook edit`, `branch create/delete`, `commit status list/create`,
  `workspace project list`, `repo create` sem owner explícito.
- Data Center: parsing de remote com path de contexto e porta SSH, `CloneURL`
  `http`/`ssh`, `repo edit` com payload DC, URLs de `browse` corretas, campos
  `public`/`scmId`.
- `browse` funciona sem login; `snippet`/`workspace`/`search` inferem workspace
  do repositório/remote.
- Completions dinâmicas de workspaces/projetos/branches; CI com `-race`.

## Fase 1.75 - itens estruturantes (concluída)

- **OAuth 2.0**: `bk auth login --web` com callback local, state aleatório,
  troca de código, refresh automático antes da expiração, persistência do
  refresh token/consumer no keyring/arquivo, `bk auth refresh` e endpoints
  configuráveis (`BK_CLIENT_ID`/`BK_CLIENT_SECRET`/`BK_OAUTH_*`).
- **Extensões**: `bk extension install/list/upgrade/remove` e dispatch
  `bk <nome>` para executáveis `bk-<nome>` instalados ou no `PATH`.
- **MCP server**: `bk mcp serve` (stdio JSON-RPC) com ferramentas de repos, PRs,
  pipelines, status, busca, `api_get`/`api_request` e modo `--read-only`;
  skill de agente em `skills/bk/SKILL.md`.
- **Upgrade/entrega**: `bk upgrade` com verificação de versão, download do
  release, validação SHA256 contra `checksums.txt` e substituição atômica;
  workflow de release gera SBOM SPDX (`bk.spdx.json`) e assina
  `checksums.txt` com cosign keyless (`.sig`/`.pem`).
- **Cloud restante**: `source` (`list/cat/diff/patch`), `tag` CRUD, `commit`
  (`list/view`, comentários), reports/annotations, deployments/environments e
  variáveis, merge queues (`pr queue`, merge 202 enfileirado), branching model,
  default reviewers, permissões explícitas de usuário/grupo, schedules de
  Pipelines e variáveis de workspace.
- **Data Center**: adapters REST 1.0 para pull requests (list/view/create/edit/
  merge/decline/reopen/approve/unapprove/comments/diff/commits), default branch,
  branches (create/delete/get via branch-utils), commits (list/view), source
  (list/cat/diff/patch) e build statuses (`/rest/build-status/1.0`).

## Fase 2 - Data Center completo (em andamento)

Já entregue: repositórios (list/view/create/clone/edit), branches (list),
pull requests, build statuses, browse, api, auth e default branch.

Restante:

- Projetos, usuários e grupos, permissões de projeto/repositório.
- Issues e Wikis (ainda existem no DC).
- Default reviewers e branch model no DC.
- Branch create/delete, tags, commits e source no DC (REST 1.0/branch-utils).
- Pipelines não existem como produto no Data Center; o equivalente de CI é
  coberto por build statuses.

## Fase 3 - autenticação e distribuição (parcial)

- [x] OAuth 2.0 web com callback local e refresh automático.
- [x] `bk upgrade` com checksum, SBOM SPDX e assinatura keyless do checksums.
- [ ] OAuth consumer configurável via config.yml (hoje env/flags/credencial).
- [x] Pacotes `.deb`/`.rpm` e manifests Homebrew/Scoop/Winget gerados no release.
- [x] Verificação de assinatura cosign dentro do `bk upgrade` (`--verify-signature`).
- [x] Documentação gerada a partir do Cobra (`docs/commands.md`).

## Fase 4 - cobertura Cloud restante

- [x] Deployments e environments + variáveis por ambiente.
- [x] Merge queues (`pr queue`).
- [x] Reports e annotations de commit.
- [x] Branching model (`branch model`).
- [x] Schedules de Pipelines.
- [x] Variáveis de workspace.
- [x] Default reviewers e permissões explícitas de usuário/grupo.
- [x] Comentários de commit, tags, source/files, diff/patch.
- [x] Pipelines: caches, runners (repo/workspace), SSH key, known hosts, OIDC e
  test reports de steps.
- [x] Projetos de workspace (CRUD) e permissões de projeto (usuários/grupos).
- [x] Watchers e forks (listagem). (Falta `bk repo sync`/espelhamento.)
- [x] `pr comment` editar/excluir/resolver threads. (Faltam comentários inline.)

## Fase 5 - ergonomia

- [x] Extensões no estilo `gh extension`.
- [x] `--jq` embutido, pager e completions dinâmicas.
- [x] MCP server stdio e skill de agente (`skills/bk`).
- [x] Renderização de Markdown no terminal (subconjunto: títulos, código, ênfase, links, listas e citações).
- [ ] `bk copilot` com ferramentas dedicadas (hoje via MCP).
- [ ] Cache local de metadados (workspaces, repositórios) com invalidação.
- [x] `--editor` em `pr create/edit/comment`, `repo edit` e `webhook edit`.
- [ ] Publicação automática dos manifests em tap/bucket/warehouse externos.

## Fora de escopo por decisão da Atlassian

- Issues e Wikis no Bitbucket Cloud: removidos em 20/08/2026. O comando
  `issue` não será criado para Cloud; o caminho é Jira.
- Code search no Cloud: depreciação anunciada para novembro/2026.
- App passwords: removidas em julho/2026; não haverá compatibilidade.
