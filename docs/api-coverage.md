# Cobertura da API

Cada comando usa endpoints documentados da API do Bitbucket. O que não está
mapeado pode ser chamado com `bk api`.

Coluna de host: `C` = Cloud, `DC` = Data Center.

## Autenticação e identidade

| Comando | Endpoint | Host |
| --- | --- | --- |
| `bk auth login` | `GET /user` (verificação) | C |
| `bk auth login` | `GET /repos` (verificação) | DC |
| `bk auth status` | `GET /user` ou `GET /repos` | C/DC |
| `bk auth logout` | local (keyring/arquivo) | C/DC |
| `bk auth token` | local | C/DC |
| `bk auth switch` | local (`config.yml`) | C/DC |
| `bk auth setup-git` | `git config` local | C/DC |
| `bk auth git-credential` | local (helper do git) | C/DC |
| `bk auth login --web` / `auth refresh` | `GET /site/oauth2/authorize`, `POST /site/oauth2/access_token` | C |

## Repositórios e branches

| Comando | Endpoint | Host |
| --- | --- | --- |
| `bk repo list` | `GET /repositories/{workspace}` | C |
| `bk repo list` | `GET /projects/{key}/repos` ou `GET /repos` | DC |
| `bk repo view` | `GET /repositories/{w}/{slug}` | C |
| `bk repo view` | `GET /projects/{key}/repos/{slug}` | DC |
| `bk repo create` | `POST /repositories/{w}/{slug}` | C |
| `bk repo create` | `POST /projects/{key}/repos` | DC |
| `bk repo edit` | `PUT /repositories/{w}/{slug}` | C |
| `bk repo delete` | `DELETE /repositories/{w}/{slug}` | C/DC |
| `bk repo fork` | `POST /repositories/{w}/{slug}/forks` | C |
| `bk repo clone` | `GET` do repositório + `git clone` | C/DC |
| `bk repo edit` | `PUT /projects/{key}/repos/{slug}` (`public`, `description`) | DC |
| `bk branch list` | `GET /repositories/{w}/{slug}/refs/branches` | C |
| `bk branch list` | `GET /projects/{k}/repos/{slug}/branches` | DC |
| `bk branch create` | `POST /repositories/{w}/{slug}/refs/branches` | C |
| `bk branch delete` | `DELETE /repositories/{w}/{slug}/refs/branches/{name}` | C |
| `bk browse` | local (monta URL) | C/DC |

## Pull requests

Todos Cloud (`/repositories/{w}/{slug}/pullrequests`).

| Comando | Endpoint |
| --- | --- |
| `bk pr list` | `GET .../pullrequests` (`state` + `q`; `--search` usa `title ~`) |
| `bk pr view` | `GET .../pullrequests/{id}` |
| `bk pr status` | `GET /user` + `GET .../pullrequests` (`author.uuid`, `reviewers.uuid`) |
| `bk pr create` | `POST .../pullrequests` |
| `bk pr edit` / `ready` | `PUT .../pullrequests/{id}` (título, descrição, destino, reviewers, draft) |
| `bk pr checkout` | `GET` do PR + `git fetch` da branch |
| `bk pr merge` | `POST .../pullrequests/{id}/merge` |
| `bk pr decline` | `POST .../pullrequests/{id}/decline` |
| `bk pr reopen` | `PUT .../pullrequests/{id}` (`state=OPEN`) |
| `bk pr approve` / `unapprove` | `POST` / `DELETE .../approve` |
| `bk pr request-changes` | `POST` / `DELETE .../request-changes` |
| `bk pr queue list` | `GET .../merge-queues` (`target_branch`) | C |
| `bk pr queue items` | `GET .../merge-queues/{uuid}/queue` | C |
| `bk pr queue remove` | `DELETE .../merge-queues/{uuid}/queue/{pr_id}` | C |
| `bk pr merge` (fila ativa) | `POST .../pullrequests/{id}/merge` (202 + `Location`) | C |
| `bk pr comment` | `POST .../comments` (com `parent.id` para `--reply-to`) |
| `bk pr comments` | `GET .../comments` |
| `bk pr diff` | `GET .../diff` em streaming (`--name-only` filtra o unified diff) |
| `bk pr checks` | `GET .../statuses` (`--watch` faz polling) |
| `bk pr commits` | `GET .../commits` |

`bk pr create` consulta `GET .../pullrequests?state=OPEN&q=source.branch.name=...
AND destination.branch.name=...` antes do POST, porque o Bitbucket atualiza um
PR aberto existente em vez de recusar. `--update` faz `PUT .../pullrequests/{id}`.

## Pipelines

Todos Cloud (`/repositories/{w}/{slug}/pipelines...`).

| Comando | Endpoint |
| --- | --- |
| `bk pipeline list` | `GET /pipelines` |
| `bk pipeline view` | `GET /pipelines/{uuid}` + `GET /steps` |
| `bk pipeline run` | `POST /pipelines` |
| `bk pipeline stop` | `POST /pipelines/{uuid}/stopPipeline` |
| `bk pipeline logs` | `GET /pipelines/{uuid}/steps/{step}/log` (streaming; `--follow` relê o log até concluir) |
| `bk pipeline watch` | `GET /pipelines/{uuid}` em polling até `COMPLETED` |
| `bk pipeline variable list` | `GET /pipelines_config/variables` |
| `bk pipeline variable set` | `POST` ou `PUT /pipelines_config/variables/{uuid}` |
| `bk pipeline variable delete` | `DELETE /pipelines_config/variables/{uuid}` (aceita chave ou UUID) |

Pipelines de pull request (`pipeline_pullrequest_target`) têm `ref_name` nulo;
a branch de origem vem em `target.source` e a de destino em `target.destination`.
`bk pipeline list` usa `source` quando `ref_name` está vazio.

## Workspaces, snippets e downloads

| Comando | Endpoint | Host |
| --- | --- | --- |
| `bk workspace list` | `GET /workspaces` | C |
| `bk workspace view` | `GET /workspaces/{slug}` | C |
| `bk workspace members` | `GET /workspaces/{slug}/members` | C |
| `bk workspace project list` | `GET /workspaces/{slug}/projects` | C |
| `bk snippet list` | `GET /snippets/{workspace}` | C |
| `bk snippet view` | `GET /snippets/{w}/{id}` + `/files/{path}` | C |
| `bk snippet create` | `POST /snippets/{w}` (multipart) | C |
| `bk snippet delete` | `DELETE /snippets/{w}/{id}` | C |
| `bk snippet clone` | `git clone https://bitbucket.org/snippets/{w}/{id}.git` | C |
| `bk download list` | `GET /repositories/{w}/{s}/downloads` | C |
| `bk download get` | `GET .../downloads/{filename}` (streaming) | C |
| `bk download upload` | `POST .../downloads` (multipart `files`) | C |
| `bk download delete` | `DELETE .../downloads/{filename}` | C |

## Webhooks, restrições e chaves

| Comando | Endpoint | Host |
| --- | --- | --- |
| `bk webhook list/view` | `GET /repositories/{w}/{s}/hooks[/{uid}]` | C |
| `bk webhook create` | `POST /repositories/{w}/{s}/hooks` | C |
| `bk webhook edit` | `PUT /repositories/{w}/{s}/hooks/{uid}` | C |
| `bk webhook delete` | `DELETE .../hooks/{uid}` | C |
| `bk branch restriction list` | `GET .../branch-restrictions` | C |
| `bk branch restriction create` | `POST .../branch-restrictions` | C |
| `bk branch restriction delete` | `DELETE .../branch-restrictions/{id}` | C |
| `bk ssh-key list/add` | `GET` / `POST /users/{id}/ssh-keys` | C |
| `bk ssh-key delete` | `DELETE /users/{id}/ssh-keys/{key_id}` | C |
| `bk gpg-key list/add` | `GET` / `POST /users/{id}/gpg-keys` | C |
| `bk gpg-key delete` | `DELETE /users/{id}/gpg-keys/{fingerprint}` | C |

## Commits e build status

| Comando | Endpoint | Host |
| --- | --- | --- |
| `bk commit status list COMMIT` | `GET .../commit/{hash}/statuses` | C |
| `bk commit status create COMMIT` | `POST .../commit/{hash}/statuses/build` | C |
| `bk commit status list/create` | `GET/POST /rest/build-status/1.0/commits/{hash}` | DC |
| `bk branch create/delete` | `POST/DELETE /rest/branch-utils/1.0/projects/{k}/repos/{s}/branches` | DC |
| `bk branch list` / default branch | `GET .../branches` (`filterText`) e `GET .../branches/default` | DC |
| `bk commit list/view` | `GET .../commits` (`until`) e `.../commits/{id}` | DC |
| `bk source list/cat` | `GET .../browse/{path}?at=ref` e `.../raw/{path}?at=ref` | DC |
| `bk source diff/patch` | `GET .../diff?since=A&until=B` e `.../patch?since=A&until=B` | DC |
| `bk commit list [REF]` | `GET .../commits[/{revision}]` | C |
| `bk commit view COMMIT` | `GET .../commit/{hash}` | C |
| `bk commit comment list/add/edit/delete` | `GET/POST/PUT/DELETE .../commit/{hash}/comments[/{id}]` | C |
| `bk commit report list/view` | `GET .../commit/{hash}/reports[/{reportId}]` | C |
| `bk commit report set` | `PUT .../commit/{hash}/reports/{reportId}` | C |
| `bk commit report delete` | `DELETE .../commit/{hash}/reports/{reportId}` | C |
| `bk commit annotation list/set/delete` | `GET/PUT/DELETE .../reports/{reportId}/annotations[/{id}]` | C |
| `bk pr comment edit/delete/resolve/unresolve` | `PUT/DELETE .../pullrequests/{id}/comments/{comment_id}`, `POST/DELETE .../resolve` | C |

## Source, tags, branching model, revisores e permissões

| Comando | Endpoint | Host |
| --- | --- | --- |
| `bk source list REF [PATH]` | `GET .../src/{ref}/{path}` | C |
| `bk source cat REF PATH` | `GET .../src/{ref}/{path}` (raw) | C |
| `bk source diff/patch SPEC` | `GET .../diff/{spec}` / `.../patch/{spec}` | C |
| `bk tag list/view/create/delete` | `GET/POST/DELETE .../refs/tags[/{name}]` | C |
| `bk branch model [--settings|--effective]` | `GET .../branching-model`, `/settings`, `/effective-branching-model` | C |
| `bk repo default-reviewer list/add/remove` | `GET .../default-reviewers`, `PUT/DELETE .../default-reviewers/{username}` (`--effective` usa `/effective-default-reviewers`) | C |
| `bk repo permission list` | `GET .../permissions-config/users` e `/groups` | C |
| `bk repo permission set/remove` | `PUT/DELETE .../permissions-config/users/{id}` e `/groups/{slug}` | C |

## Deployments, environments e variáveis

| Comando | Endpoint | Host |
| --- | --- | --- |
| `bk deployment list/view` | `GET .../deployments[/{uuid}]` | C |
| `bk deployment environment list/create/delete` | `GET/POST/DELETE .../environments[/{uuid}]` | C |
| `bk deployment variable list/set/delete` | `GET/POST/PUT/DELETE .../deployments_config/environments/{env}/variables[/{uuid}]` | C |

## Pipelines: schedules e variáveis de workspace

| Comando | Endpoint | Host |
| --- | --- | --- |
| `bk pipeline schedule list/create` | `GET/POST .../pipelines_config/schedules` | C |
| `bk pipeline schedule enable/disable/delete` | `PUT/DELETE .../pipelines_config/schedules/{uuid}` | C |
| `bk workspace variable list/set/delete` | `GET/POST/PUT/DELETE /workspaces/{w}/pipelines-config/variables[/{uuid}]` | C |
| `bk pipeline cache list/delete` | `GET/DELETE .../pipelines-config/caches[/{uuid}]` (`DELETE` por nome usa `?name=`) | C |
| `bk pipeline runner list/get/create/update/delete` | `GET/POST/PUT/DELETE .../pipelines-config/runners[/{uuid}]` | C |
| `bk workspace runner list/get/create/update/delete` | `GET/POST/PUT/DELETE /workspaces/{w}/pipelines-config/runners[/{uuid}]` | C |
| `bk pipeline ssh-key get/set/delete` | `GET/PUT/DELETE .../pipelines_config/ssh/key_pair` | C |
| `bk pipeline known-host list/get/add/update/delete` | `GET/POST/PUT/DELETE .../pipelines_config/ssh/known_hosts[/{uuid}]` | C |
| `bk pipeline test-report` | `GET .../pipelines/{uuid}/steps/{step}/test_reports[/test_cases[/{case}/test_case_reasons]]` | C |
| `bk workspace oidc [--keys]` | `GET /workspaces/{w}/pipelines-config/identity/oidc/.well-known/openid-configuration` e `/keys.json` | C |
| `bk workspace project view/create/edit/delete` | `GET/POST/PUT/DELETE /workspaces/{w}/projects[/{key}]` | C |
| `bk workspace project permission list/set/remove` | `GET/PUT/DELETE /workspaces/{w}/projects/{key}/permissions-config/{users|groups}[/{id}]` | C |
| `bk repo watchers` | `GET .../repositories/{w}/{s}/watchers` | C |
| `bk repo forks` | `GET .../repositories/{w}/{s}/forks` | C |

## Data Center: pull requests e build statuses

| Comando | Endpoint | Host |
| --- | --- | --- |
| `bk pr list` | `GET /projects/{k}/repos/{s}/pull-requests` (`direction`, `state`; filtros `q` aplicados no cliente) | DC |
| `bk pr view` | `GET .../pull-requests/{id}` | DC |
| `bk pr create` | `POST .../pull-requests` (`fromRef`, `toRef`, `reviewers[].user.name`) | DC |
| `bk pr edit` / `ready` | `GET` version + `PUT .../pull-requests/{id}` | DC |
| `bk pr merge` | `GET` version + `POST .../pull-requests/{id}/merge?version=N` (`message`, `strategyId`) | DC |
| `bk pr decline` / `reopen` | `POST .../decline?version=N` / `.../reopen?version=N` | DC |
| `bk pr approve` / `unapprove` | `POST`/`DELETE .../approve?version=N` | DC |
| `bk pr comments` / `comment` | `GET .../activities` (comentários) e `POST .../comments` (`text`, `parent.id`) | DC |
| `bk pr diff` / `commits` | `GET .../pull-requests/{id}/diff` e `/commits` | DC |
| `bk repo` default branch | `GET .../branches/default` | DC |
| `bk commit status list/create` | `GET/POST /rest/build-status/1.0/commits/{hash}` | DC |

## Busca, API crua e locais

| Comando | Endpoint | Host |
| --- | --- | --- |
| `bk search code` | `GET /workspaces/{w}/search/code` | C |
| `bk api` | qualquer caminho sob a base REST (`--jq`, `--paginate`, `--include`) | C/DC |
| `bk config` | local | C/DC |
| `bk alias` | local | C/DC |
| `bk completion` | local | C/DC |
| `bk version` | local | C/DC |

## Ainda não mapeado

Cloud:

- `repo sync`/espelhamento e operações de fork além da listagem.
- Comentários inline em PRs e tarefas de PR.
- Criação/publicação automática de tap Homebrew/bucket Scoop/warehouse Winget
  (os manifests são gerados nos assets do release).
- `pr comment` em comentários inline (apenas comentários gerais).
- Permissões de workspace (projeto e repositório já cobertos).

Data Center:

- Atividades/tarefas e estratégias avançadas de merge de PRs (merge básico funciona).
- Issues e Wikis.
- Tags e operações de criação/edição de commits no DC (leitura já funciona).
- Usuários, grupos, permissões de projeto/repositório.
- Default reviewers e branch model.
- Criação de branch aceita commit/ref via branch-utils; edição de source no DC
  não é suportada (somente leitura).

Enquanto um item não é mapeado, use `bk api` com o caminho relativo à base do
host. Exemplo:

```sh
bk api /projects/PROJ/repos/api/pull-requests
bk api /repositories/minha-workspace/api/deployments
```

## Depreciações da Atlassian

- Issues e Wikis do Cloud: removidos em 20/08/2026.
- App passwords: removidas em julho/2026.
- Code search do Cloud: depreciação anunciada para novembro/2026.
