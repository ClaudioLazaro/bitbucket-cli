# Configuração e credenciais

## Onde ficam os arquivos

| Arquivo | Papel | Permissão |
| --- | --- | --- |
| `$XDG_CONFIG_HOME/bk/config.yml` | hosts, defaults, aliases | `0600` |
| `$XDG_CONFIG_HOME/bk/credentials.json` | fallback de tokens quando não há keyring | `0600` |
| keyring do sistema | tokens (Secret Service/KWallet, macOS Keychain, Windows Credential Manager) | gerenciada pelo SO |

`BK_CONFIG_DIR` troca o diretório base. O `config.yml` **nunca** contém tokens:
credenciais ficam no keyring ou no `credentials.json`.

## Precedência

O valor efetivo de cada ajuste é resolvido nesta ordem:

1. Flag do comando.
2. Variável `BK_*` correspondente.
3. Entrada do host no `config.yml`.
4. Default derivado (por exemplo `https://api.bitbucket.org/2.0` no Cloud).

Para o token especificamente:

1. `BK_TOKEN`.
2. Keyring do host.
3. `credentials.json` do host.
4. Erro "not logged in".

`BK_API_URL` é sempre um override efetivo: ele vale para a execução atual e não
é gravado no `config.yml`.

## Seleção de host

Ordem: `--hostname` > `BK_HOST` > `active_host` > único host configurado.

```sh
bk --hostname bitbucket.org repo list minha-workspace
BK_HOST=https://bitbucket.example.com bk repo list PROJ
```

`--hostname` é uma flag global persistente e funciona antes ou depois do
subcomando em todos os comandos (inclusive `auth`). `bk auth token --hostname
outro` retorna o token armazenado daquele host; `BK_TOKEN` só é impresso para o
host ativo configurado (`BK_HOST`/`active_host`).

## config.yml

```yaml
version: 1
active_host: bitbucket.org
hosts:
  bitbucket.org:
    kind: cloud
    user: voce@empresa.com
    auth_method: basic
    workspace: minha-workspace
    project: ""
    api_url: https://api.bitbucket.org/2.0
  bitbucket.example.com:
    kind: dc
    user: ""
    auth_method: bearer
    workspace: ""
    project: PROJ
    api_url: https://bitbucket.example.com/bitbucket/rest/api/1.0
aliases:
  pl: pr list
  pv: pr view
```

| Campo | Valores | Observação |
| --- | --- | --- |
| `version` | `1` | reservado para migração |
| `active_host` | hostname | usado quando não há `BK_HOST` nem `--hostname` |
| `hosts.<hostname>.kind` | `cloud` ou `dc` | define caminhos e paginação |
| `hosts.<hostname>.user` | e-mail/usuário | necessário para Basic |
| `hosts.<hostname>.auth_method` | `basic` ou `bearer` | Bearer não usa usuário |
| `hosts.<hostname>.workspace` | slug | default do Cloud |
| `hosts.<hostname>.project` | chave | default do Data Center |
| `hosts.<hostname>.api_url` | URL | base REST completa, inclusive path de contexto |
| `hosts.<hostname>.git_protocol` | `https` ou `ssh` | protocolo padrão de clone |
| `hosts.<hostname>.editor` | comando | editor usado por `--editor` |
| `hosts.<hostname>.pager` | comando | pager de `pr view`, `pr diff` e `pipeline logs` |
| `aliases.<nome>` | expansão | palavras separadas por espaço |

Comandos de leitura/escrita:

```sh
bk config list
bk config get active_host
bk config get workspace
bk config set active_host bitbucket.org
bk config set workspace minha-workspace
bk config set project PROJ
bk config set git_protocol ssh
bk config set editor "code --wait"
bk config set pager "less -FRX"
```

## Normalização de host

| Entrada | Kind | Base REST |
| --- | --- | --- |
| `bitbucket.org` | cloud | `https://api.bitbucket.org/2.0` |
| `https://bitbucket.org/` | cloud | `https://api.bitbucket.org/2.0` |
| `api.bitbucket.org` | cloud | `https://api.bitbucket.org/2.0` |
| `https://bitbucket.example.com` | dc | `https://bitbucket.example.com/rest/api/1.0` |
| `https://bitbucket.example.com/bitbucket` | dc | `https://bitbucket.example.com/bitbucket/rest/api/1.0` |
| `https://bitbucket.example.com/rest/api/1.0` | dc | idem (sufixo não duplicado) |

O hostname canônico é `host[:porta]`; o path de contexto fica em `api_url`.
Consequência: **um contexto por host:porta** no `config.yml`. Para alternar
entre contextos no mesmo host, use `BK_API_URL` na execução.

## Credenciais

### Keyring

O `bk` usa o serviço `bk` e o hostname como chave. No Linux ele só tenta o
keyring quando existe sessão D-Bus (`DBUS_SESSION_BUS_ADDRESS` ou
`XDG_RUNTIME_DIR`); em macOS e Windows sempre tenta. Se o keyring falhar, cai no
arquivo e avisa no login.

### Arquivo de fallback

`credentials.json` é um objeto JSON indexado por hostname:

```json
{
  "bitbucket.org": {
    "token": "***",
    "username": "voce@empresa.com",
    "method": "basic"
  },
  "bitbucket.example.com": {
    "token": "***",
    "method": "bearer"
  }
}
```

- Gravado com `0600`; o diretório é `0700`.
- `BK_FORCE_FILE_STORE=1` ignora o keyring (CI, containers, keyring travado).
- `bk auth logout` remove a entrada dos dois backends e falha se não conseguir
  remover do keyring (para não fingir sucesso com o token ainda ativo).
- `bk auth token` imprime o token cru; trate como segredo.
- `bk auth login --insecure-storage` grava intencionalmente no arquivo e limpa
  uma eventual entrada antiga do keyring.
- `bk auth switch HOST` troca o `active_host`.
- `bk auth status --skip-verify` mostra quais hosts têm token sem chamar a API.
- `bk auth setup-git` registra `bk auth git-credential` como credential helper
  do git para o host (HTTPS), permitindo `git push`/`git pull` com o token
  armazenado. Para tokens Bearer, o usuário do git é `x-token-auth`.

### OAuth 2.0 (Bitbucket Cloud)

`bk auth login --web` executa o fluxo authorization code com callback local em
`127.0.0.1` e state aleatório:

```sh
export BK_CLIENT_ID=consumer_key
export BK_CLIENT_SECRET=consumer_secret
bk auth login --web --hostname bitbucket.org --scopes "account repository pullrequest pipeline"
```

- `--client-id`/`--client-secret` (ou `BK_CLIENT_ID`/`BK_CLIENT_SECRET`) vêm do
  OAuth consumer registrado no workspace; o secret é enviado ao token endpoint
  via Basic auth.
- `--callback-port` fixa a porta do callback (padrão: porta livre); o endereço
  é `http://127.0.0.1:<porta>/callback`.
- `--scopes` aceita escopos separados por vírgula ou espaço; o padrão cobre
  leitura/escrita de account/repository/pullrequest/pipeline/webhook/snippet.
- Endpoints padrão: `https://bitbucket.org/site/oauth2/authorize` e
  `https://bitbucket.org/site/oauth2/access_token`; podem ser alterados por
  `BK_OAUTH_AUTHORIZE_URL`/`BK_OAUTH_TOKEN_URL`.
- O credencial armazenado inclui `access_token`, `refresh_token`, `expires_at`,
  `scopes`, `client_id` e `client_secret` no keyring ou no arquivo `0600`.
- Access tokens a até 2 minutos de expirar são renovados automaticamente com
  `grant_type=refresh_token` antes de cada comando; o novo par é persistido.
  `bk auth refresh` força a renovação; `bk auth token` também renova se
  necessário.
- Em fluxos de CI prefira API tokens/PATs (`--with-token`); `--web` requere um
  navegador e é somente Bitbucket Cloud.

### Métodos

| Cenário | Método | Header |
| --- | --- | --- |
| Cloud, API token de usuário | `basic` | `Authorization: Basic base64(email:token)` |
| Cloud, access token de repo/projeto/workspace | `bearer` | `Authorization: Bearer token` |
| Cloud, OAuth 2.0 (`--web`) | `bearer` | `Authorization: Bearer access_token` |
| Data Center, PAT | `bearer` (default) | idem |
| Data Center, usuário e senha | `basic` | Basic |

App passwords não são suportadas: a Atlassian as removeu em julho de 2026.

## Variáveis de ambiente

| Variável | Efeito | Exemplo |
| --- | --- | --- |
| `BK_HOST` | host ativo (nome ou URL) | `bitbucket.org` |
| `BK_TOKEN` | token da execução; ignora keyring/arquivo | `ATATT...` |
| `BK_USERNAME` | usuário do Basic | `voce@empresa.com` |
| `BK_AUTH_METHOD` | `basic` ou `bearer` | `bearer` |
| `BK_API_URL` | base REST efetiva | `http://127.0.0.1:8080/2.0` |
| `BK_WORKSPACE` | workspace default | `minha-workspace` |
| `BK_PROJECT` | projeto default (DC) | `PROJ` |
| `BK_REPO` | repositório default | `minha-workspace/api` |
| `BK_CONFIG_DIR` | diretório de configuração | `/tmp/bk-ci` |
| `BK_FORCE_FILE_STORE` | força `credentials.json` | `1` |
| `BK_HTTP_DEBUG` | loga método, URL e status | `1` |
| `BK_HTTP_TIMEOUT` | timeout HTTP (Go duration ou segundos) | `30s`, `90` |
| `BK_CLIENT_ID` / `BK_CLIENT_SECRET` | consumer OAuth 2.0 (Cloud) | `key` / `secret` |
| `BK_OAUTH_AUTHORIZE_URL` / `BK_OAUTH_TOKEN_URL` | sobrescreve endpoints OAuth | `http://127.0.0.1:...` |
| `BK_RELEASE_REPO` | repositório GitHub usado por `bk upgrade` | `dono/repo` |
| `BK_UPGRADE_API_URL` | endpoint da API de releases | `https://.../releases/latest` |
| `BK_GIT_PROTOCOL` | protocolo padrão de clone | `ssh` |
| `BK_EDITOR` | editor de `--editor` | `code --wait` |
| `BK_PAGER` | pager de saída longa | `less -FRX` |
| `HTTPS_PROXY` / `NO_PROXY` | proxy HTTP do runtime Go | padrão do ambiente |

## Defaults de repositório

Ordem: `-R OWNER/REPO` (ou posicional) > `BK_REPO` > remote do git.

Remotes aceitos:

- `https://bitbucket.org/OWNER/REPO.git`
- `git@bitbucket.org:OWNER/REPO.git`
- `ssh://git@bitbucket.org/OWNER/REPO.git`
- Data Center: `/scm/PROJ/repo.git`, `/projects/PROJ/repos/repo`,
  `ssh://git@host:7999/PROJ/repo.git`

O remote `origin` tem preferência; se ele não apontar para o host ativo, os
outros remotes são testados. Fora de um clone, sempre passe `-R`.

## Aliases

```sh
bk alias set pl "pr list"
bk alias set pv "pr view"
bk alias list
bk alias delete pv
```

A expansão usa separação simples por espaços: não há aspas, pipes ou variáveis.
Nomes de comandos embutidos não podem virar alias. Exemplo de uso:

```sh
bk pl --state open
```

## Saída para scripts

| Recurso | Efeito |
| --- | --- |
| `--json` | objeto/lista completa em JSON |
| `--json=slug,is_private` | filtra campos de topo (valida campos desconhecidos) |
| `--json=author.display_name` | aceita caminhos aninhados com ponto |
| `--jq '.[] \| .slug'` | filtro jq (gojq) sobre o JSON |
| `--template '{{.slug}}'` | template Go sobre o JSON |
| stdout não-TTY | tabelas viram linhas TSV (abas/quebras sanitizadas) |
| `bk pr checks` | exit 1 se algum status for `FAILED`; exit 8 se houver pendentes |

`--template` inclui as funções `join`, `json`, `timeago`, `truncate`, `indent` e
`tablerow`. `--jq` e `--template` são mutuamente exclusivos. O `--json` valida
os nomes de campos contra a lista exibida no `--help`; listas vazias ainda
validam os campos conhecidos, e campos conhecidos ausentes por `omitempty` saem
como `null`. Números grandes são preservados sem passar por `float64`.

## Códigos de saída

| Código | Significado |
| --- | --- |
| `0` | comando concluído |
| `1` | erro de validação, HTTP, autenticação, `pr checks` com `FAILED` ou `pipeline watch` com falha |
| `8` | `pr checks` com checks ainda pendentes (`INPROGRESS`/`PENDING`) |
| `130` | comando interrompido (Ctrl-C/SIGTERM) |

O contexto é cancelado em `SIGINT`/`SIGTERM`, incluindo requisições HTTP,
esperas de retry e polling de `--watch`/`--follow`.

## Completion

```sh
# bash
bk completion bash > ~/.local/share/bash-completion/completions/bk

# zsh (com fpath configurado)
bk completion zsh > "${fpath[1]}/_bk"

# fish
bk completion fish | source

# PowerShell
bk completion powershell | Out-String | Invoke-Expression
```

Use `--no-descriptions` para shells que não exibem descrições.

## Debug, retry e streaming

```sh
BK_HTTP_DEBUG=1 bk repo list minha-workspace
```

Imprime `> GET URL`, `< 200 URL` e tentativas de retry no stderr. Tokens não
aparecem no log. Para diagnosticar erros HTTP, o `bk` também mostra o
`x-request-id` do Bitbucket quando presente.

Retry com backoff exponencial e jitter ocorre apenas em métodos idempotentes
(`GET`, `HEAD`, `OPTIONS`, `PUT`, `DELETE`, `TRACE`) para `429`, `502`, `503` e
`504`; `POST`/`PATCH` não são repetidos para evitar duplicidade. `Retry-After`
é respeitado até o limite de 30s e a espera observa o cancelamento do
contexto. Logs de pipeline, diffs e downloads são transmitidos em streaming;
respostas JSON têm teto de 64 MiB (buffer de `GetRaw`: 256 MiB). O timeout
HTTP padrão é 60s para requisições JSON/uploads e pode ser ajustado com
`BK_HTTP_TIMEOUT`; streams longos usam o contexto (Ctrl-C/SIGTERM) e não são
abortados pelo timeout total.

Downloads e operações lentas se beneficiam de um timeout maior:

```sh
BK_HTTP_TIMEOUT=5m bk pipeline logs 123 --follow
```

Se o host usar `http://` fora de loopback, o login avisa que o token trafega
sem criptografia; prefira HTTPS.

## Exemplos de CI

Data Center:

```sh
export BK_HOST=https://bitbucket.example.com
export BK_TOKEN="$PAT"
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
export BK_WORKSPACE=minha-workspace
bk pipeline run --branch main
```

Cloud com access token de repositório:

```sh
export BK_HOST=bitbucket.org
export BK_TOKEN="$REPO_ACCESS_TOKEN"
export BK_AUTH_METHOD=bearer
export BK_REPO=minha-workspace/api
bk repo view
```

## Upgrade e verificação de assinatura

`bk upgrade --verify-signature` exige `cosign` no `PATH` (ou `BK_COSIGN`) e
verifica a assinatura keyless de `checksums.txt` usando
`checksums.txt.sig`/`checksums.txt.pem` anexados ao release. A identidade
esperada é o workflow GitHub Actions de `BK_RELEASE_REPO` (padrão
`ClaudioLazaro/bitbucket-cli`) emitida por
`https://token.actions.githubusercontent.com`. Sem a flag, o upgrade valida
apenas o SHA256 do arquivo contra `checksums.txt`; a assinatura continua
verificável manualmente com `cosign verify-blob`.

Os manifests de Homebrew, Scoop e Winget são gerados em `dist/packaging/` no
job de release por `go run ./script/gen-packaging` e publicados como assets
(`bk.rb`, `bk.json`, `bk.yaml`), junto com `.deb`/`.rpm` e `bk.spdx.json`.
