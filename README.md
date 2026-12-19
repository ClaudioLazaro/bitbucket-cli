# bk - Bitbucket CLI

[![CI](https://github.com/ClaudioLazaro/bitbucket-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/ClaudioLazaro/bitbucket-cli/actions/workflows/ci.yml)
[![Build](https://github.com/ClaudioLazaro/bitbucket-cli/actions/workflows/build.yml/badge.svg)](https://github.com/ClaudioLazaro/bitbucket-cli/actions/workflows/build.yml)

`bk` é uma interface de linha de comando para o Bitbucket, escrita em Go e
inspirada na ergonomia do GitHub CLI (`gh`): `-R OWNER/REPO`, detecção do
repositório pelo remote do git, saída `--json`, aliases, completion e
autenticação por host.

O foco da versão 0.1 é **Bitbucket Cloud**. A camada de API já é plugável e o
Data Center funciona para autenticação, repositórios e o escape hatch `bk api`;
os demais comandos retornam um erro explícito de "não suportado" nesse tipo de
host.

Este projeto é independente do `cli/cli` e não é um fork do `gh`. O `gh` é
acoplado aos endpoints e esquemas do GitHub; o `bk` tem cliente HTTP, tipos e
paginação próprios para a API 2.0 do Bitbucket.

## Instalação

Requisitos: Go 1.26 ou superior e `git`.

```sh
git clone https://github.com/ClaudioLazaro/bitbucket-cli.git
cd bitbucket-cli
make build
./bin/bk version
```

Ou, sem clonar:

```sh
go install github.com/ClaudioLazaro/bitbucket-cli/cmd/bk@latest
```

Ou baixe o binário publicado na release mais recente:

```sh
gh release download --repo ClaudioLazaro/bitbucket-cli --pattern 'bk_linux_amd64.tar.gz'
tar -xzf bk_linux_amd64.tar.gz
sudo install bk /usr/local/bin/bk
```

Troque o `--pattern` para `bk_linux_arm64.tar.gz`, `bk_darwin_amd64.tar.gz`,
`bk_darwin_arm64.tar.gz` ou `bk_windows_amd64.zip`. Os checksums estão em
`checksums.txt` na mesma release.

O `make build` injeta versão, commit e data via `-ldflags`.

### Build e releases

- `make build` gera `bin/bk` localmente.
- `.github/workflows/ci.yml` roda `gofmt`, `go vet` e a suíte de testes.
- `.github/workflows/build.yml` compila para `linux/amd64`, `linux/arm64`,
  `darwin/amd64`, `darwin/arm64` e `windows/amd64`, empacota em `.tar.gz`/`.zip`
  e publica:
  - `bk-snapshot` como artifact em cada push na `main`;
  - uma release com todos os binários e `checksums.txt` quando uma tag `v*` é
    enviada.

Para baixar o snapshot mais recente:

```sh
gh run download --repo ClaudioLazaro/bitbucket-cli --name bk-snapshot
```

Para publicar uma release:

```sh
git tag v0.2.0
git push origin v0.2.0
```

## Autenticação

O Bitbucket Cloud **removeu as app passwords em julho de 2026**. Hoje existem
três caminhos:

### API token (recomendado para pessoas e scripts)

1. Abra Atlassian account -> Security -> **Create API token with scopes**.
2. Escolha o app **Bitbucket** e conceda os escopos necessários (por exemplo
   `Account: Read`, `Repositories: Read/Write`, `Pull requests: Read/Write`,
   `Pipelines`, `Webhooks`).
3. Faça login usando o **e-mail da conta Atlassian** e o token:

```sh
bk auth login --hostname bitbucket.org --username voce@empresa.com --with-token < token.txt
bk auth status
```

### Access token (repositório, projeto ou workspace)

Tokens de acesso pertencem ao recurso, não a um usuário, e usam Bearer:

```sh
bk auth login --hostname bitbucket.org --access-token --with-token < access-token.txt
```

### Bitbucket Data Center (PAT)

```sh
bk auth login --hostname https://bitbucket.example.com --with-token < pat.txt
```

O padrão no Data Center é Bearer. Se você informar `--username`, o `bk` usa
Basic auth; também é possível forçar com `--auth-method basic|bearer`.

### Onde a credencial fica

O token vai para o keyring do sistema (Secret Service/KWallet, macOS Keychain,
Windows Credential Manager). Sem keyring, o `bk` grava
`$XDG_CONFIG_HOME/bk/credentials.json` com permissão `0600` e avisa no login.
Para forçar o arquivo:

```sh
BK_FORCE_FILE_STORE=1 bk auth login ...
```

Nenhum token é gravado no `config.yml`.

### CI e containers

```sh
export BK_HOST=https://bitbucket.example.com
export BK_TOKEN="$BITBUCKET_PAT"
export BK_PROJECT=ABC
export BK_REPO=meu-servico
bk pr list
```

Cloud com API token:

```sh
export BK_HOST=bitbucket.org
export BK_TOKEN="$API_TOKEN"
export BK_USERNAME=voce@empresa.com
export BK_AUTH_METHOD=basic
```

## Uso rápido

```sh
# Repositórios
bk repo list minha-workspace
bk repo view -R minha-workspace/api
bk repo create minha-workspace/novo-servico --description "Serviço novo" --clone
bk repo clone minha-workspace/api ./api

# Pull requests
bk pr list --state open --author @me
bk pr view 42 --comments
bk pr create --title "feat: cache" --body "Adiciona cache" --reviewer colega
# Se já existe PR aberto para a mesma origem/destino, use --update:
bk pr create --update --title "feat: cache" --body "Adiciona cache"
bk pr checkout 42
bk pr checks 42
bk pr merge 42 --strategy squash --close-source-branch

# Pipelines
bk pipeline list --branch main
bk pipeline run --branch main --var DEPLOY_ENV=staging
bk pipeline logs 128 --step Build
bk pipeline variable set API_URL https://api.example.com

# Escape hatch para qualquer endpoint
bk api /repositories/minha-workspace/api/pullrequests -f state=OPEN
```

## Documentação

| Documento | Conteúdo |
| --- | --- |
| [docs/commands.md](docs/commands.md) | referência de todos os comandos e flags (gerada por `make docs`) |
| [docs/configuration.md](docs/configuration.md) | `config.yml`, credenciais, precedência, env e defaults |
| [docs/troubleshooting.md](docs/troubleshooting.md) | 401/403/404, keyring, Data Center, proxy e depuração |
| [docs/architecture.md](docs/architecture.md) | camadas, fluxo de request, paginação, erros e testes |
| [docs/api-coverage.md](docs/api-coverage.md) | comando -> endpoint, cobertura Cloud/DC e lacunas |
| [docs/roadmap.md](docs/roadmap.md) | próximas fases e fora de escopo |
| [CONTRIBUTING.md](CONTRIBUTING.md) | build, testes, estilo e como adicionar um comando |
| [CHANGELOG.md](CHANGELOG.md) | mudanças por versão |
| [SECURITY.md](SECURITY.md) | reporte privado de vulnerabilidades |

A referência de comandos é gerada a partir da árvore Cobra:

```sh
make docs
```

Um teste falha quando um comando novo não aparece nela.

## Comandos

| Grupo | Comandos |
| --- | --- |
| `auth` | `login` (token ou `--web` OAuth), `logout`, `status`, `token`, `refresh`, `switch`, `setup-git` |
| `repo` | `list`, `view`, `create`, `clone`, `fork`, `edit`, `delete`, `default-reviewer list/add/remove`, `permission list/set/remove`, `watchers`, `forks` |
| `pr` | `list`, `view`, `status`, `create`, `edit`, `ready`, `checkout`, `merge`, `decline` (`close`), `reopen`, `approve`, `unapprove`, `request-changes`, `comment` (create/edit/delete/resolve/unresolve), `comments`, `diff`, `checks`, `commits`, `queue list/items/remove` |
| `pipeline` | `list`, `view`, `run`, `stop`, `watch`, `logs`, `variable list/set/delete`, `schedule list/create/enable/disable/delete`, `cache list/delete`, `runner list/get/create/update/delete`, `ssh-key get/set/delete`, `known-host list/get/add/update/delete`, `test-report` |
| `workspace` | `list`, `view`, `members`, `project list/view/create/edit/delete/permission list/set/remove`, `variable list/set/delete`, `oidc`, `runner list/get/create/update/delete` |
| `snippet` | `list`, `view`, `create`, `clone`, `delete` |
| `download` | `list`, `get`, `upload`, `delete` |
| `webhook` | `list`, `view`, `create`, `edit`, `delete` |
| `branch` | `list`, `create`, `delete`, `model`, `restriction list/create/delete` |
| `commit` | `list`, `view`, `status list/create`, `comment list/add/edit/delete`, `report list/view/set/delete`, `annotation list/set/delete` |
| `source` | `list`, `cat`, `diff`, `patch` |
| `tag` | `list`, `view`, `create`, `delete` |
| `deployment` | `list`, `view`, `environment list/create/delete`, `variable list/set/delete` |
| `ssh-key` | `list`, `add`, `delete` |
| `gpg-key` | `list`, `add`, `delete` |
| `search` | `code` |
| `api` | requisição REST crua, com `--paginate` |
| `browse` | abre repositório, arquivo, PR, commit ou pipeline |
| `config` | `list`, `get`, `set` |
| `alias` | `list`, `set`, `delete` |
| `extension` (`ext`) | `list`, `install`, `upgrade`, `remove` |
| `mcp` | `serve` (servidor MCP stdio, opcionalmente `--read-only`) |
| `upgrade` | atualização via GitHub releases com verificação de checksum |
| `completion` | `bash`, `zsh`, `fish`, `powershell` |
| `version` | versão, commit, data e runtime |

Todos os comandos que aceitam um repositório aceitam `-R OWNER/REPO` (ou
`HOST/OWNER/REPO`). Dentro de um clone, o repositório é inferido do remote
`origin` (ou de outro remote que aponte para o host configurado).

## Saída para scripts

- `--json` imprime o objeto/lista completo; campos desconhecidos em
  `--json=campos` retornam erro com a lista de campos disponíveis.
- `--json=slug,is_private` filtra campos de topo; caminhos aninhados são
  aceitos com ponto (`--json=author.display_name`).
- `--jq '.[] | .slug'` aplica uma expressão `jq` sobre o JSON.
- `--template '{{.slug}}'` renderiza um template Go com funções extras
  (`timeago`, `truncate`, `indent`, `tablerow`, `join`, `json`).
- Sem TTY, tabelas viram linhas separadas por tabulação, sem cabeçalho.
- Listas vazias mostram uma mensagem amigável em vez de só o cabeçalho.
- `bk pr checks` sai com código 8 para checks pendentes e 1 se algum status
  estiver `FAILED` (como o `gh`); `--watch` espera os checks terminarem.
- Quando o stdout é um terminal e `pager`/`PAGER` está configurado, `pr view`,
  `pr diff` e `pipeline logs` usam o pager configurado.

```sh
bk repo list minha-workspace --json --jq '.[].slug'
bk pr list -R minha-workspace/api --json=id,title,author.display_name
bk pr view 42 -R minha-workspace/api --template '{{.title}} ({{timeago .updated_on}})'
```

## Configuração e aliases

Arquivo: `$XDG_CONFIG_HOME/bk/config.yml` (ou `$BK_CONFIG_DIR/config.yml`).

```yaml
version: 1
active_host: bitbucket.org
hosts:
  bitbucket.org:
    kind: cloud
    user: voce@empresa.com
    auth_method: basic
    workspace: minha-workspace
    api_url: https://api.bitbucket.org/2.0
aliases:
  pl: pr list
  pv: pr view
```

```sh
bk config list
bk config set workspace minha-workspace
bk config get workspace
bk alias set pl "pr list"
bk alias list
```

## Variáveis de ambiente

| Variável | Efeito |
| --- | --- |
| `BK_HOST` | Host ativo (nome ou URL, Cloud ou Data Center) |
| `BK_TOKEN` | Token da requisição; tem precedência sobre keyring/arquivo |
| `BK_USERNAME` | Usuário do Basic auth (e-mail Atlassian no Cloud) |
| `BK_AUTH_METHOD` | `basic` ou `bearer` |
| `BK_API_URL` | Sobrescreve a base REST (útil para proxy, testes e GHES-like) |
| `BK_WORKSPACE` | Workspace padrão no Cloud |
| `BK_PROJECT` | Projeto padrão no Data Center |
| `BK_REPO` | Repositório padrão (`OWNER/REPO`) |
| `BK_CONFIG_DIR` | Diretório de configuração |
| `BK_FORCE_FILE_STORE` | Usa o arquivo `0600` em vez do keyring |
| `BK_HTTP_DEBUG` | Imprime método, URL e status de cada requisição |
| `BK_HTTP_TIMEOUT` | Timeout HTTP (duração Go ou segundos; padrão `60s`) |
| `BK_CLIENT_ID` / `BK_CLIENT_SECRET` | Consumer OAuth 2.0 do Bitbucket Cloud |
| `BK_OAUTH_AUTHORIZE_URL` / `BK_OAUTH_TOKEN_URL` | Sobrescreve endpoints OAuth |
| `BK_RELEASE_REPO` / `BK_UPGRADE_API_URL` | Repositório/endpoint de releases para `bk upgrade` |
| `BK_GIT_PROTOCOL` | Protocolo padrão de clone: `https` ou `ssh` |
| `BK_EDITOR` | Editor usado por `--editor` (senão `VISUAL`/`EDITOR`) |
| `BK_PAGER` | Pager usado por `pr view`, `pr diff` e `pipeline logs` (senão `PAGER`) |

## OAuth 2.0 (Bitbucket Cloud)

```sh
export BK_CLIENT_ID=seu_consumer_key
export BK_CLIENT_SECRET=seu_consumer_secret
bk auth login --web --hostname bitbucket.org
bk auth refresh          # força renovação do access token
```

`bk auth login --web` inicia um callback local em `127.0.0.1` (use
`--callback-port` se o consumer exigir porta fixa), abre o navegador, troca o
código por tokens e guarda access token, refresh token, validade e consumer no
keyring/arquivo. Access tokens expirados são renovados automaticamente antes
das requisições; use `bk auth login --web` novamente se o refresh token for
revogado. Os endpoints padrão são `bitbucket.org/site/oauth2/*` e podem ser
sobrescritos por `BK_OAUTH_AUTHORIZE_URL` / `BK_OAUTH_TOKEN_URL`.

## Extensões, MCP e atualização

```sh
bk extension install owner/repo        # ou URL git completa
bk extension list
bk extension upgrade --all
bk extension remove repo --yes

bk mcp serve --read-only               # ferramentas MCP em stdio

bk upgrade --check
bk upgrade
bk upgrade --verify-signature     # exige cosign e valida o checksums assinado
```

Extensões são repositórios git com um executável `bk-<nome>` na raiz;
`bk <nome>` executa a extensão (também busca `bk-<nome>` no `PATH`). O servidor
MCP expõe repositórios, PRs, pipelines, status e `api` como ferramentas; cada
chamada executa o próprio binário `bk`, herdando configuração e credenciais.
`bk upgrade` baixa o release do GitHub, valida o SHA256 em `checksums.txt` e
substitui o binário atomicamente; `--verify-signature` valida também a
assinatura keyless do checksums com `cosign` (identidade do workflow GitHub
Actions do repositório). Releases publicados incluem `.tar.gz`/`.zip`,
`.deb`/`.rpm` (Linux amd64/arm64), `checksums.txt`, SBOM SPDX
(`bk.spdx.json`), assinatura keyless (`checksums.txt.sig`/`.pem`) e manifests
para Homebrew (`bk.rb`), Scoop (`bk.json`) e Winget (`bk.yaml`). A skill para
agentes está em [`skills/bk/SKILL.md`](skills/bk/SKILL.md).

## Bitbucket Cloud x Data Center

| Área | Cloud | Data Center |
| --- | --- | --- |
| Auth (API token, access token, PAT, OAuth `--web`) | sim | token/PAT (`--web` só Cloud) |
| `repo list/view/create/clone/edit` + `branch list` | sim | sim |
| `pr list/view/create/edit/merge/decline/reopen/approve/comments/diff/commits` | sim | sim (com adapters REST 1.0) |
| `commit status`, `commit list/view` | sim | status sim; demais Cloud |
| `pipeline`, `snippet`, `download`, `webhook`, `branch create/delete/restriction`, `ssh-key`, `gpg-key`, `search` | sim | ainda não |
| `api`, `browse`, `config`, `alias`, `completion`, `extension`, `mcp`, `upgrade` | sim | `api`/`browse`/configuração/extension/mcp/upgrade sim |

Comandos indisponíveis no Data Center retornam um erro claro em vez de chamar
um endpoint errado.

## Limitações conhecidas

- **Issues e Wikis do Cloud foram removidos pela Atlassian em 20/08/2026.**
  Não existe comando `issue` para Cloud; use Jira/Confluence. O Data Center
  ainda tem esses recursos na API e eles estão no roadmap.
- **Data Center**: pull requests, branches, commits, source, build statuses e
  default branch têm adapters próprios; pipelines não existem como produto no
  Data Center, e tags, usuários/grupos, permissões, issues/wiki, default
  reviewers e branch model ainda não foram mapeados. O `bk api` cobre esses
  endpoints manualmente.
- **Distribuição**: o release gera checksums, SBOM SPDX, assinatura cosign,
  pacotes `.deb`/`.rpm` e manifests Homebrew/Scoop/Winget; a publicação
  automática em taps/buckets/warehouses externos ainda é manual.
- **Data Center**: tags, branch model, default reviewers, usuários/grupos,
  permissões e issues/wiki continuam sem adapter dedicado (use `bk api`).
- **Code search** do Cloud foi anunciado para depreciação em novembro/2026; o
  comando avisa no stderr.
- `bk download upload` monta o multipart em arquivo temporário para enviar
  `Content-Length`; não é streaming puro de memória.
- A renderização Markdown no terminal cobre um subconjunto (títulos, código,
  negrito/itálico, links, listas e citações); tabelas e HTML não são
  renderizados. O pager funciona quando configurado em
  `pager`/`BK_PAGER`/`PAGER`.
- `bk mcp serve` executa o próprio binário `bk` por chamada de ferramenta, o
  que isola falhas mas tem overhead de processo por chamada.
- `bk source`, `deployment`, `pipeline schedule`, `pr queue` e relatórios são
  somente Bitbucket Cloud.
- O texto de ajuda é em inglês (como no `gh`); esta documentação é em português.

## Arquitetura

```
cmd/bk/                 entrada do processo, aliases e códigos de saída
internal/bitbucket/     cliente REST, paginação, erros, tipos e endpoints
internal/config/        config.yml + resolução de host/env
internal/auth/          keyring/arquivo + OAuth 2.0 (authorize, exchange, refresh)
internal/cmdutil/       factory, output --json, prompts, editor, pager, extensions
internal/update/        upgrade: versão, releases, checksum, extração de binário
internal/mcp/           servidor MCP stdio (JSON-RPC) e ferramentas
internal/git/           remotes, branch atual, clone/fetch/checkout
internal/iostreams/     streams, TTY, cor
internal/tableprinter/  tabelas alinhadas ou TSV
pkg/cmd/<grupo>/        comandos Cobra por família
test/                   integração com API falsa + e2e do binário
skills/bk/              skill de agente para usar bk e o MCP server
```

Decisões relevantes:

- O cliente monta caminhos por tipo de host (`/repositories/...` no Cloud,
  `/projects/{key}/repos/...` no Data Center).
- Paginação trata o cursor `next` do Cloud e `nextPageStart` do Data Center.
- Erros 401/403/404 trazem dica acionável e o `x-request-id` quando presente.
- Requisições idempotentes têm retry com backoff e jitter para
  429/502/503/504, respeitam `Retry-After` (limitado a 30s) e o contexto de
  cancelamento; POST/PATCH não são repetidos.
- OAuth 2.0 renova access tokens expirados automaticamente antes de montar o
  cliente HTTP e persiste o novo par no backend de credenciais.
- Comandos novos: OAuth web, extensões (`bk <nome>`/`bk extension`), MCP stdio
  (`bk mcp serve`), `upgrade` com checksum/assinatura cosign, Deployments,
  merge queues, reports e annotations, source/tags/commits, schedules, caches,
  runners, SSH key/known hosts, test reports, OIDC, variáveis de workspace,
  projetos e permissões de projeto, default reviewers, permissões, branching
  model, watchers/forks e edição/resolução de comentários de PR.
- Logs, diffs e downloads são transmitidos em streaming, sem corte artificial
  de tamanho; respostas JSON têm teto de 64 MiB.
- `--json` valida campos, preserva tipos/ordem e aceita caminhos aninhados;
  `--jq` usa o motor gojq.

## Testes

```sh
make test
make lint
```

A suíte cobre configuração, normalização de hosts, autenticação Basic/Bearer,
paginação dos dois tipos de host (inclusive com `--limit` entre páginas),
política de retry idempotente, streaming de respostas cruas, erros, parsing de
remotes (inclusive Data Center com path de contexto e porta SSH), aliases,
armazenamento de credenciais, saída `--json`/`--jq`/`--template`, editor e
comandos de repo, PR, pipeline, commit status, API, auth, browse, config e
workspace. `test/e2e_test.go` compila o binário de verdade e o executa contra
uma API Bitbucket falsa, incluindo códigos de saída. O CI roda `go vet` e
testes com `-race`.

Os testes **não usam credenciais reais** nem acessam o Bitbucket.

## Roadmap

Veja [docs/roadmap.md](docs/roadmap.md). Entregues nesta rodada: OAuth web,
extensões, MCP server/skill, `upgrade` com assinatura/SBOM, deployments,
merge queues, reports/annotations, source/tags/commits, schedules, variáveis
de workspace, default reviewers, permissões, branching model e PRs no Data
Center. Próximas fases: usuários/grupos/permissões e issues/wiki no Data
Center, pipelines caches/runners/OIDC, pacotes nativos/gerenciadores de pacote
e copilot; renderização Markdown e `--editor` em `repo edit`/`webhook edit` já
foram entregues.

## Licença

MIT. Veja [LICENSE](LICENSE).
