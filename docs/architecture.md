# Arquitetura

## Objetivos

- Uma CLI fina e previsível sobre a API do Bitbucket, com a ergonomia do `gh`:
  `-R`, descoberta pelo remote, `--json`, aliases, completion e códigos de saída
  estáveis.
- Cloud primeiro, com a camada de host preparada para Data Center sem fingir
  suporte: endpoints não mapeados falham com mensagem clara.
- Nenhum token em arquivo de configuração; nenhum teste com credencial real.

## Não-objetivos da 0.1

- Paridade 1:1 com o `gh` (issues no Cloud não existem mais).
- Reimplementar o `git`; o `bk` chama o binário `git` para clone, fetch e
  checkout.
- Renderizar Markdown, paginar saída ou rodar extensões de terceiros.

## Camadas

```
cmd/bk/main.go
  -> pkg/cmd/root (Cobra, --hostname, aliases)
      -> pkg/cmd/<grupo> (repos, prs, pipelines, ...)
          -> internal/cmdutil.Factory.App()
              -> internal/config (config.yml + env)
              -> internal/auth  (keyring / credentials.json)
              -> internal/bitbucket.Client (HTTP, auth, retry, paginação)
                  -> api.bitbucket.org/2.0  ou  host/rest/api/1.0
          -> internal/git (remote, branch, clone/fetch/checkout)
          -> internal/iostreams + tableprinter (TTY, cor, tabelas)
```

| Pacote | Responsabilidade |
| --- | --- |
| `cmd/bk` | processo, aliases, impressão de erro, exit code |
| `pkg/cmd/root` | árvore Cobra e flags globais |
| `pkg/cmd/<grupo>` | parsing de flags, orquestração, apresentação |
| `internal/cmdutil` | `Factory`, `App`, `--json`, prompts, `ExitError` |
| `internal/config` | schema, normalização de host, merge com env |
| `internal/auth` | keyring, fallback `0600`, precedência |
| `internal/bitbucket` | caminhos por host, tipos, paginação, erros |
| `internal/git` | remotes, branch atual, clone/fetch/checkout |
| `internal/tableprinter` | tabela alinhada em TTY, TSV fora de TTY |
| `internal/iostreams` | streams, detecção de TTY, cores |
| `internal/text` | truncamento, datas relativas, indentação |

## Ciclo de uma execução

1. `main` carrega aliases do `config.yml` e expande o primeiro argumento;
   instala `signal.NotifyContext` para `SIGINT`/`SIGTERM`.
2. O comando raiz é executado; `PersistentPreRunE` guarda `--hostname` em
   `Factory.HostOverride` (sem mutar o ambiente do processo).
3. O comando chama `f.App()` (ou `f.AppNoAuth()` para `browse`):
   - carrega `config.yml` e resolve host/kind/API URL (`--hostname` > env >
     config);
   - busca o token em `BK_TOKEN`, keyring e `credentials.json`;
   - valida que Basic tem usuário e cria o `bitbucket.Client`.
4. O comando resolve o repositório (`-R`, `BK_REPO`, remote do git).
5. O cliente monta o caminho conforme o kind, assina a requisição, aplica
   retry e decodifica o JSON em tipos.
6. O comando imprime tabela, JSON/template ou conteúdo bruto (diff, log, `api`).

## Abstração Cloud x Data Center

`Client.Kind` é `cloud` ou `dc`. A diferença fica concentrada em:

- `RepoPath`: `/repositories/{workspace}/{slug}` vs
  `/projects/{key}/repos/{slug}`.
- Coleções: `/pullrequests` vs `/pull-requests`, `/refs/branches` vs
  `/branches`.
- Paginação: cursor `next` absoluto vs `nextPageStart` com `start`.
- JSON: snake_case vs camelCase (tipos tolerantes cobrem os campos usados).

Operações ainda não mapeadas retornam `bitbucket.UnsupportedError`, que vira a
mensagem "operation not supported on Data Center hosts yet". O `bk api` cobre
esses casos manualmente.

Não há interface por endpoint: os comandos compartilham os mesmos métodos
tipados e os guards de host. Isso evita uma abstração prematura que esconderia
diferenças de payload.

## Paginação

`GetAll[T]` segue páginas até `limit` (0 = todas):

- Cloud: usa `next` absoluto quando presente; senão encerra. A URL `next` já
  carrega os parâmetros e não recebe `pagelen` adicional.
- Data Center: usa `nextPageStart` até `isLastPage`.
- Tamanho de página: até 100; segurança de 1000 páginas por chamada.
- `--limit` é respeitado mesmo quando o servidor devolve páginas menores que o
  pedido (o limite não é aplicado quebrando a query da página seguinte).

Os comandos expõem `--limit` com default 30 (ou 100 em listas de comentários e
status), e `0` para todas. `pipeline watch/logs` numeram builds procurando em
todas as páginas, não só nas 100 últimas.

## Erros e retry

- `HTTPError` guarda status, método, URL, mensagem/detalhe e request id.
- O envelope do Cloud (`{"error":{...}}`) e o do Data Center (`{"errors":[...]}`)
  são lidos; se não houver envelope, um trecho do corpo é preservado.
- `Hint()` traduz 401/403/404 em ação (token, escopo, recurso).
- Retry com backoff e jitter em 429/502/503/504 apenas para métodos
  idempotentes (`GET`, `HEAD`, `OPTIONS`, `PUT`, `DELETE`, `TRACE`), até 3
  tentativas; `POST`/`PATCH` não são repetidos. `Retry-After` é limitado a 30s
  e as esperas observam o cancelamento do contexto.
- Respostas JSON têm teto de 64 MiB (erro explícito); `GetRaw` (bufferizado)
  tem teto de 256 MiB; nunca truncam em silêncio.
- Conteúdo bruto (`pr diff`, `pipeline logs`, downloads, arquivos de snippet)
  usa `GetRawTo`/`GetRaw`: enviam `Accept: text/plain` (ou `*/*`), seguem
  redirects sem repassar `Authorization` e tentam `Accept: */*` em 406. O
  streaming vai direto para o `io.Writer`, sem carregar tudo em memória e sem
  o timeout total de 60s (que vale para JSON/uploads; streaming depende do
  contexto). `pipeline logs --follow` usa offset e descarta bytes já escritos
  em streaming a cada polling; `pr diff --name-only` faz parsing em streaming.
- `Authorization` fornecido explicitamente (`api -H`) tem precedência sobre a
  credencial armazenada. URLs absolutas só são seguidas com mesmo host e
  mesmo esquema (evita downgrade HTTPS→HTTP).
- `ExitError` permite código de saída específico: `pr checks` usa 1
  (`FAILED`), 8 (pendentes) e `pipeline watch` usa 1 para pipelines que não
  terminaram com `SUCCESSFUL`; cancelamento sai com 130.

## Credenciais

- `BK_TOKEN` tem precedência e não é persistido.
- Keyring do SO é o padrão; o arquivo `credentials.json` é fallback com `0600`.
- `auth login --insecure-storage` grava no arquivo e limpa eventual entrada
  antiga do keyring; `auth logout` remove dos dois backends e falha se o
  keyring não puder ser limpo.
- `auth setup-git` registra `bk auth git-credential` como helper HTTPS; o
  helper lê o protocolo `git-credential` de stdin e responde
  `username`/`password` (Bearer usa `x-token-auth`).
- `auth switch` troca `active_host`; `auth status --skip-verify` evita rede.
- O `config.yml` guarda apenas metadados (usuário, método, defaults,
  `git_protocol`, `editor`, `pager`).
- `BK_API_URL` é override efetivo e **não** é gravado no config pelo login.
- Login com `http://` fora de loopback emite aviso no stderr.

## OAuth 2.0 e refresh

`bk auth login --web` executa o authorization code flow em
`internal/auth/oauth.go`: sobe um listener loopback em `127.0.0.1`, gera
`state` aleatório, abre a URL de autorização, valida o callback e troca o code
no token endpoint (Basic auth do consumer quando há secret). O credencial
armazenado carrega `refresh_token`, `expires_at`, `scopes`, `client_id` e
`client_secret`. Em `cmdutil.Factory.setup`, credenciais OAuth a até 2 minutos
da expiração são renovadas com `grant_type=refresh_token` antes de criar o
cliente HTTP e o novo par é persistido; se o refresh falhar com o token já
expirado o comando falha com instrução para refazer `bk auth login --web`.
`bk auth refresh` força a renovação e `bk auth status/token` também renovam.
Endpoints podem ser sobrescritos por `BK_OAUTH_AUTHORIZE_URL` e
`BK_OAUTH_TOKEN_URL` (usado nos testes).

## Extensões, MCP e upgrade

- **Extensões** (`internal/cmdutil/extensions.go`): repositórios git em
  `<config>/extensions/bk-<nome>` com executável `bk-<nome>` na raiz. O `main`
  faz dispatch antes do Cobra para qualquer primeiro argumento que não seja
  builtin e exista como extensão instalada ou `bk-<nome>` no `PATH`, passando
  `BK_EXTENSION_NAME`/`BK_EXTENSION_DIR` e propagando o exit code.
- **MCP** (`internal/mcp`): servidor JSON-RPC 2.0 sobre stdio com
  `initialize`, `ping`, `tools/list`, `tools/call`; cada ferramenta monta
  argumentos `bk` e um `Runner` injetável executa o próprio binário
  (`pkg/cmd/mcp`), herdando env/credenciais e isolando falhas. `--read-only`
  filtra ferramentas mutantes; ferramentas mutantes retornam erro explícito.
- **Upgrade** (`internal/update`): consulta a API de releases do GitHub,
  compara versões semver, baixa o asset da plataforma, exige `checksums.txt` e
  valida SHA256 antes de extrair o binário (tar.gz/zip) e substituir
  atomicamente o executável. `--verify-signature` executa `cosign verify-blob`
  contra `checksums.txt.sig`/`checksums.txt.pem` com identidade restrita ao
  workflow GitHub Actions do repositório. O workflow de release gera SBOM SPDX,
  assina o checksums, empacota `.deb`/`.rpm` com nfpm e gera manifests
  Homebrew/Scoop/Winget via `internal/release`.

## Cloud restante e Data Center

- Extras Cloud vivem em `internal/bitbucket/cloud_extras.go` e
  `cloud_extras2.go` (source, tags, commits, commit comments, reports e
  annotations, deployments/environments, variáveis de ambiente e workspace,
  branching model, default reviewers, permissões de repositório e projeto,
  merge queues, schedules, caches, runners repo/workspace, SSH key/known hosts,
  OIDC, test reports, projetos, watchers/forks e edição/resolução de
  comentários de PR).
- Pull requests no Data Center passam por `dc_pullrequest.go`, que converte o
  JSON camelCase REST 1.0 (`fromRef`/`toRef`, `version`, `createdDate` ms,
  `reviewers`/`participants`, atividades) para os tipos internos; operações
  mutantes consultam a `version` atual antes de PUT/merge/decline/reopen/approve.
  Filtros `q` do comando `pr list` são interpretados no cliente para
  `state`, branches, título, autor e reviewer. Build statuses usam o REST
  `/rest/build-status/1.0` do mesmo host; branches usam `/rest/branch-utils/1.0`,
  commits usam `commits?until=` e source usa `browse`/`raw`/`diff` REST 1.0.
- Extras Cloud/Diferenciais: `source` transmite arquivos e diffs em streaming;
  `pr merge` trata 202 da merge queue como PR enfileirado; schedules usam
  `pipeline_schedule_*` (7 campos de cron).

## Resolução de repositório

`-R OWNER/REPO` (ou posicional) > `BK_REPO` > remotes do git. O remote `origin`
é preferido; os demais são testados na ordem. URLs aceitas incluem HTTPS,
`git@host:owner/repo`, `ssh://`, `/scm/PROJ/repo` e `/projects/PROJ/repos/repo`,
inclusive com path de contexto (`/bitbucket/projects/...`). A comparação de
host ignora portas (SSH 7999 de Data Center casa com o host configurado sem
porta). `CloneURL` aceita os links `http`/`ssh` do Data Center.

`App.ResolveWorkspace` resolve workspace/projeto para `snippet`, `workspace`,
`search` e `repo list` a partir de `--workspace`, defaults ou do owner do
repositório/remote atual. `browse` usa `AppNoAuth`, portanto funciona sem
login; URLs web respeitam `/browse/` e `/pull-requests/{id}/overview` no Data
Center e fazem escape por segmento de branch/path (preservando `/` em branches
como `feature/x`). Comparação de host ignora portas e normaliza IPv6.

## Saída

- TTY: tabela alinhada com cabeçalho, truncada pela largura do terminal
  (largura de células Unicode via `runewidth`); células com abas/quebras são
  saneadas.
- Não-TTY: TSV sem cabeçalho, para scripts.
- `--json` valida campos desconhecidos (lista os disponíveis), aceita caminhos
  aninhados (`author.display_name`), preserva ordem/tipos e números grandes.
  Comandos anunciam os campos em `--help`.
- `--jq` executa expressões jq via gojq; `--template` expande com funções
  `join`, `json`, `timeago`, `truncate`, `indent`, `tablerow`. Ambos são
  exclusivos entre si.
- Listas vazias imprimem mensagem amigável; pager é usado quando stdout é TTY
  e `pager`/`BK_PAGER`/`PAGER` está configurado (`pr view`, `pr diff`,
  `pipeline logs`).
- Conteúdo bruto (`pr diff`, `pipeline logs`, `download get`, `api` textual)
  vai direto para stdout em streaming quando possível.
- `--editor` em `pr create/edit/comment`, `pr edit`, `comment` usa
  `editor`/`BK_EDITOR`/`VISUAL`/`EDITOR` (comentários `#` não são removidos).

## Entrega

- `.github/workflows/ci.yml` roda formatação, `go vet`, testes e testes com
  `-race` em push/PR.
- `.github/workflows/build.yml` compila com `CGO_ENABLED=0` para
  `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64` e
  `windows/amd64`, empacota em `.tar.gz`/`.zip` e publica um artifact por alvo.
- Em push na `main`, o job `snapshot` junta os alvos em `bk-snapshot` com
  `checksums.txt`.
- Em tag `v*`, o job `release` cria (ou atualiza) a release com todos os
  binários e checksums via `gh release`.
- Versão, commit e data entram por `-ldflags` em
  `internal/build`.

## Testes

- Unitários: cliente/paginação (inclusive `--limit` entre páginas), erros,
  retry/cancelamento, streaming, config/normalização, git/remotes, aliases,
  output (`--json`/`--jq`/template), editor, keyring/arquivo, multipart.
- Integração: comandos reais via `pkg/cmd/root` contra `httptest`, verificando
  método, caminho, query, header de auth e corpo JSON, cobrindo PR (incluindo
  edit/status/checks/reply/editor), pipeline (watch/follow), download get,
  webhook edit, branch create/delete, commit status, workspace projects, auth
  (login/switch/git-credential/setup-git/skip-verify), browse sem auth e Data
  Center.
- E2E: `test/e2e_test.go` compila `bin/bk` e executa contra a API falsa,
  incluindo exit code.
- Docs: um teste falha se um comando novo não estiver em `docs/commands.md`
  (regenere com `make docs`).
- Nenhum teste acessa o Bitbucket real. Smoke com credencial é um passo
  autorizado à parte.

## Como adicionar um comando

1. Método tipado em `internal/bitbucket`, com guarda de host e paginação via
   `GetAll`.
2. Comando Cobra em `pkg/cmd/<grupo>` usando `Factory`, `ResolveRepo`,
   `AddOutputFlags` e `tableprinter`.
3. Registro em `pkg/cmd/root/root.go`.
4. Teste de integração em `test/integration_test.go` (texto + ao menos um
   `--json`).
5. `make docs`; atualize `README.md`, `docs/api-coverage.md` e
   `docs/roadmap.md` se a cobertura mudou.

## Decisões registradas

- **Não fazer fork do `gh`**: o `gh` é acoplado a endpoints e esquemas do
  GitHub; um fork criaria um diff permanente e frágil.
- **Cloud primeiro**: é o alvo com mais usuários e a API 2.0 tem OpenAPI
  estável; Data Center entra por adapters.
- **Sem comando `issue` no Cloud**: a Atlassian removeu Issues e Wikis em
  20/08/2026.
- **Sem app passwords**: removidas em julho/2026.
- **`bk api` desde a 0.1**: cobre qualquer endpoint ainda não tipado e reduz a
  pressão por paridade imediata.
- **`pr create` consulta PR aberto antes do POST**: o Bitbucket Cloud responde
  a um POST duplicado atualizando o PR em vez de recusar. O comando falha por
  padrão e `--update` faz o PUT explícito.
- **Pipelines de PR**: `target.ref_name` é nulo; a branch de origem está em
  `target.source` e a de destino em `target.destination`.
