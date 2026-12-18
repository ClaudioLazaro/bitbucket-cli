# Referência de comandos

Gerado a partir da árvore Cobra por `make docs`. Não edite à mão.
A saída de `bk <comando> --help` é a fonte para a versão instalada.

## Flags globais

- `--hostname string` - Bitbucket host to use for this command
- `-h, --help` - help for bk
- `-v, --version` - version for bk

## bk alias

Create and manage command aliases

**Uso:** `bk alias <subcomando> [flags]`

## bk alias delete

Delete an alias

**Uso:** `bk alias delete NAME [flags]`

## bk alias list

List aliases

**Uso:** `bk alias list [flags]`

## bk alias set

Create an alias

**Uso:** `bk alias set NAME EXPANSION... [flags]`

## bk api

Make a raw Bitbucket REST API request

Send an authenticated request to the Bitbucket REST API.

The path is relative to the configured API base (/2.0 on Cloud,
/rest/api/1.0 on Data Center). Use this command for endpoints bk does not wrap.

Examples:
  bk api /user
  bk api /repositories/myteam/myrepo/pullrequests -f state=OPEN
  bk api POST /repositories/myteam/myrepo/commit/abc123/statuses/build \
    -f key=CI -f state=SUCCESSFUL -f url=https://ci.example.com/1
  bk api /repositories/myteam/myrepo/pullrequests --paginate

**Uso:** `bk api [METHOD] PATH [flags]`

**Flags:**

- `-f, --field stringArray` - Add a string field (KEY=VALUE, repeatable)
- `-H, --header stringArray` - Add a request header (repeatable)
- `--include` - Print the response status and headers
- `-i, --input string` - Read the request body from a file (- for stdin)
- `--jq string` - Filter the JSON response with a jq expression
- `-X, --method string` - HTTP method
- `--paginate` - Follow pagination and print all results as a JSON array
- `-F, --raw-field stringArray` - Add a typed JSON field (KEY=JSON, repeatable)
- `--silent` - Do not print the response body

## bk auth

Authenticate with a Bitbucket host

Log in, log out, switch hosts, and inspect the credentials bk uses for each Bitbucket host.

**Uso:** `bk auth <subcomando> [flags]`

## bk auth login

Log in to Bitbucket

Store a credential for a Bitbucket host.

Bitbucket Cloud removed app passwords in July 2026. Use an Atlassian API token
created with Bitbucket scopes: the username is your Atlassian account email and
the password is the token. Repository, project, and workspace access tokens use
Bearer authentication and need no username.

Data Center personal access tokens use Bearer authentication by default.

With --web, bk runs the Bitbucket Cloud OAuth 2.0 authorization code flow with
a loopback callback, stores the refresh token, and refreshes expired access
tokens automatically. Register an OAuth consumer and provide its key and
secret with --client-id/--client-secret or BK_CLIENT_ID/BK_CLIENT_SECRET.

**Uso:** `bk auth login [flags]`

**Flags:**

- `--access-token` - Treat the token as a Bearer access token
- `--auth-method string` - Authentication method: basic or bearer
- `--callback-port int` - Loopback port for the OAuth callback (0 picks a free port)
- `--client-id string` - OAuth consumer key (or BK_CLIENT_ID)
- `--client-secret string` - OAuth consumer secret (or BK_CLIENT_SECRET)
- `--insecure-storage` - Store the token in the plain-text credentials file instead of the keyring
- `--no-verify` - Do not validate the credential against the host
- `-p, --project string` - Default Data Center project key
- `--scopes string` - Comma or space separated OAuth scopes (default: common read/write scopes)
- `-u, --username string` - Atlassian account email for API tokens
- `--web` - Log in with browser-based OAuth 2.0 (Bitbucket Cloud)
- `--with-token` - Read the token from standard input
- `-w, --workspace string` - Default Cloud workspace

## bk auth logout

Remove the stored credential for a host

**Uso:** `bk auth logout [flags]`

## bk auth refresh

Refresh an OAuth access token

Use the stored refresh token to obtain a new OAuth access token and persist it.

**Uso:** `bk auth refresh [flags]`

## bk auth setup-git

Configure git to use bk as a credential helper

Configure git's credential helper to read tokens stored by bk for the selected host.

**Uso:** `bk auth setup-git [flags]`

## bk auth status

Show authentication status for configured hosts

**Uso:** `bk auth status [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: host, kind, user, auth, token_source, active, status)
- `--skip-verify` - Do not validate credentials against the host
- `--template string` - Format output with a Go template

## bk auth switch

Switch the active Bitbucket host

Set the host bk uses when neither --hostname nor BK_HOST is given.

**Uso:** `bk auth switch [HOST] [flags]`

## bk auth token

Print the stored token for a host

Print the token exactly as stored so scripts can reuse it. Treat the output as a secret.

**Uso:** `bk auth token [flags]`

## bk branch

Work with branches and branch restrictions

**Uso:** `bk branch <subcomando> [flags]`

## bk branch create

Create a branch

Create a branch from a commit hash or from another branch (default: the repository default branch).

**Uso:** `bk branch create NAME [flags]`

**Flags:**

- `--from string` - Branch to create the new branch from (default: repository default branch)
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: name, displayId, id, isDefault, default_merge_strategy, merge_strategies, target, latestCommit)
- `-R, --repo string` - Repository as OWNER/REPO
- `--target string` - Commit hash to point the new branch at
- `--template string` - Format output with a Go template

## bk branch delete

Delete a branch

**Uso:** `bk branch delete NAME [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk branch list

List branches

**Uso:** `bk branch list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: name, displayId, id, isDefault, default_merge_strategy, merge_strategies, target, latestCommit)
- `-L, --limit int (default 30)` - Maximum number of branches (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk branch model

Show the repository branching model

Show the branching model (branch types, development and production branches). Use --settings for the raw settings or --effective for the effective model.

**Uso:** `bk branch model [flags]`

**Flags:**

- `--effective` - Show the effective branching model
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: branch_types, development, production)
- `-R, --repo string` - Repository as OWNER/REPO
- `--settings` - Show the raw branching model settings
- `--template string` - Format output with a Go template

## bk branch restriction

Manage branch restrictions

**Uso:** `bk branch restriction <subcomando> [flags]`

## bk branch restriction create

Create a branch restriction

Create a branch restriction. Common kinds: push, delete, force, restrict_merges, require_approvals_to_merge, require_passing_builds_to_merge.

**Uso:** `bk branch restriction create [flags]`

**Flags:**

- `--group stringArray` - Group slug allowed or required by the rule (repeatable)
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, kind, pattern, branch_match_kind, value, users, groups, links)
- `--kind string` - Restriction kind
- `--match string (default glob)` - Pattern match kind: glob, regex, branching_model
- `--pattern string` - Branch pattern
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template
- `--user stringArray` - User allowed or required by the rule (repeatable)
- `--value int` - Numeric value for the restriction (e.g. approvals required)

## bk branch restriction delete

Delete a branch restriction

**Uso:** `bk branch restriction delete ID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk branch restriction list

List branch restrictions

**Uso:** `bk branch restriction list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, kind, pattern, branch_match_kind, value, users, groups, links)
- `-L, --limit int (default 100)` - Maximum number of rules (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk browse

Open a repository, file, pull request, or pipeline in a browser

**Uso:** `bk browse [PATH] [flags]`

**Flags:**

- `-b, --branch string` - Branch to browse (default current branch)
- `--commit string` - Commit hash to browse
- `--no-open` - Print the URL instead of opening a browser
- `--pipeline int` - Pipeline build number to browse
- `--pr int` - Pull request ID to browse
- `-R, --repo string` - Repository as OWNER/REPO

## bk commit

Work with commits and commit statuses

**Uso:** `bk commit <subcomando> [flags]`

## bk commit annotation

Manage report annotations

**Uso:** `bk commit annotation <subcomando> [flags]`

## bk commit annotation delete

Delete a report annotation

**Uso:** `bk commit annotation delete COMMIT REPORT_ID ANNOTATION_ID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk commit annotation list

List annotations for a report

**Uso:** `bk commit annotation list COMMIT REPORT_ID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, external_id, annotation_type, path, line, summary, details, result, severity, link, created_on, updated_on)
- `-L, --limit int (default 100)` - Maximum number of annotations (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk commit annotation set

Create or update a report annotation

Annotation types: VULNERABILITY, CODE_SMELL, BUG. Results: PASSED, FAILED, SKIPPED, IGNORED. Severities: CRITICAL, HIGH, MEDIUM, LOW.

**Uso:** `bk commit annotation set COMMIT REPORT_ID ANNOTATION_ID [flags]`

**Flags:**

- `--annotation-type string` - VULNERABILITY, CODE_SMELL, or BUG
- `--details string` - Longer details
- `--external-id string` - External annotation ID
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, external_id, annotation_type, path, line, summary, details, result, severity, link, created_on, updated_on)
- `--line int` - Line number
- `--link string` - URL linking to the annotation details
- `--path string` - Repository relative file path
- `-R, --repo string` - Repository as OWNER/REPO
- `--result string` - PASSED, FAILED, SKIPPED, or IGNORED
- `--severity string` - CRITICAL, HIGH, MEDIUM, or LOW
- `--summary string` - Short summary shown to users
- `--template string` - Format output with a Go template

## bk commit comment

Manage comments on commits

**Uso:** `bk commit comment <subcomando> [flags]`

## bk commit comment add

Comment on a commit

**Uso:** `bk commit comment add COMMIT [flags]`

**Flags:**

- `-b, --body string` - Comment body
- `-F, --body-file string` - Read the comment from a file (- for stdin)
- `-R, --repo string` - Repository as OWNER/REPO

## bk commit comment delete

Delete a commit comment

**Uso:** `bk commit comment delete COMMIT COMMENT_ID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk commit comment edit

Edit a commit comment

**Uso:** `bk commit comment edit COMMIT COMMENT_ID [flags]`

**Flags:**

- `-b, --body string` - Comment body
- `-F, --body-file string` - Read the comment from a file (- for stdin)
- `-R, --repo string` - Repository as OWNER/REPO

## bk commit comment list

List commit comments

**Uso:** `bk commit comment list COMMIT [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, content, user, created_on, updated_on, deleted, parent, inline, links)
- `-L, --limit int (default 100)` - Maximum number of comments (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk commit list

List commits

**Uso:** `bk commit list [REF] [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, hash, message, date, author, links)
- `-L, --limit int (default 30)` - Maximum number of commits (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk commit report

Manage commit reports

**Uso:** `bk commit report <subcomando> [flags]`

## bk commit report delete

Delete a commit report

**Uso:** `bk commit report delete COMMIT REPORT_ID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk commit report list

List reports for a commit

**Uso:** `bk commit report list COMMIT [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, title, details, external_id, reporter, link, logo_url, report_type, result, data, created_on, updated_on)
- `-L, --limit int (default 100)` - Maximum number of reports (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk commit report set

Create or update a commit report

Create or update a report identified by REPORT_ID (its external id). Report types: SECURITY, COVERAGE, TEST, BUG. Results: PASSED, FAILED, PENDING.

**Uso:** `bk commit report set COMMIT REPORT_ID [flags]`

**Flags:**

- `--data stringArray` - Report data KEY=VALUE (repeatable)
- `--details string` - Report details
- `--external-id string` - External report ID
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, title, details, external_id, reporter, link, logo_url, report_type, result, data, created_on, updated_on)
- `--link string` - URL with report details
- `--logo-url string` - URL of the report logo
- `-R, --repo string` - Repository as OWNER/REPO
- `--report-type string` - Report type: SECURITY, COVERAGE, TEST, BUG
- `--reporter string` - Reporter name
- `--result string` - Report result: PASSED, FAILED, PENDING
- `--template string` - Format output with a Go template
- `-t, --title string` - Report title (required)

## bk commit report view

View a commit report

**Uso:** `bk commit report view COMMIT REPORT_ID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, title, details, external_id, reporter, link, logo_url, report_type, result, data, created_on, updated_on)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk commit status

Manage build statuses for a commit

**Uso:** `bk commit status <subcomando> [flags]`

## bk commit status create

Create a build status for a commit

Report a build status for a commit. Valid states: SUCCESSFUL, FAILED, INPROGRESS, STOPPED.

**Uso:** `bk commit status create COMMIT [flags]`

**Flags:**

- `--description string` - Status description
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, key, refname, url, state, name, description, created_on, updated_on, links)
- `--key string` - Unique status key
- `--name string` - Status name
- `-R, --repo string` - Repository as OWNER/REPO
- `--state string` - Status state: SUCCESSFUL, FAILED, INPROGRESS, STOPPED
- `--template string` - Format output with a Go template
- `--url string` - URL with details

## bk commit status list

List build statuses for a commit

**Uso:** `bk commit status list COMMIT [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, key, refname, url, state, name, description, created_on, updated_on, links)
- `-L, --limit int (default 100)` - Maximum number of statuses (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk commit view

View a commit

**Uso:** `bk commit view COMMIT [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, hash, message, date, author, links)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk completion

Generate shell completion scripts

**Uso:** `bk completion [bash|zsh|fish|powershell] [flags]`

**Flags:**

- `--no-descriptions` - Disable completion descriptions

## bk config

Manage bk configuration

Read and write the configuration file. Credentials are never stored here.

**Uso:** `bk config <subcomando> [flags]`

## bk config get

Print a configuration value

Valid keys: active_host, host, workspace, project, user, kind, api_url, git_protocol, editor, pager.

**Uso:** `bk config get KEY [flags]`

## bk config list

Print the configuration file

**Uso:** `bk config list [flags]`

## bk config set

Set a configuration value

Valid keys: active_host, workspace, project, user, api_url, git_protocol, editor, pager. Host keys apply to the active host.

**Uso:** `bk config set KEY VALUE [flags]`

## bk deployment

Work with Bitbucket Deployments

List deployments, manage deployment environments, and manage environment variables (Bitbucket Cloud).

**Uso:** `bk deployment <subcomando> [flags]`

## bk deployment environment

Manage deployment environments

**Uso:** `bk deployment environment <subcomando> [flags]`

## bk deployment environment create

Create a deployment environment

**Uso:** `bk deployment environment create NAME [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, name)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk deployment environment delete

Delete a deployment environment

**Uso:** `bk deployment environment delete UUID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk deployment environment list

List deployment environments

**Uso:** `bk deployment environment list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, name)
- `-L, --limit int (default 30)` - Maximum number of environments (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk deployment list

List deployments

**Uso:** `bk deployment list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, state, environment, release)
- `-L, --limit int (default 30)` - Maximum number of deployments (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk deployment variable

Manage deployment environment variables

**Uso:** `bk deployment variable <subcomando> [flags]`

## bk deployment variable delete

Delete an environment variable

**Uso:** `bk deployment variable delete KEY_OR_UUID [flags]`

**Flags:**

- `-e, --environment string` - Environment UUID
- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk deployment variable list

List variables for an environment

**Uso:** `bk deployment variable list [flags]`

**Flags:**

- `-e, --environment string` - Environment UUID
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, key, value, secured)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk deployment variable set

Create or update an environment variable

**Uso:** `bk deployment variable set KEY VALUE [flags]`

**Flags:**

- `-e, --environment string` - Environment UUID
- `-R, --repo string` - Repository as OWNER/REPO
- `--secured` - Mark the variable as secured

## bk deployment view

View a deployment

**Uso:** `bk deployment view UUID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, state, environment, release)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk download

Manage repository download files

List, upload, and delete files in the repository downloads directory.

**Uso:** `bk download <subcomando> [flags]`

## bk download delete

Delete a download file

**Uso:** `bk download delete NAME [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk download get

Download a file from the downloads directory

**Uso:** `bk download get NAME [flags]`

**Flags:**

- `-o, --output string` - Write the file to this path (default stdout)
- `-R, --repo string` - Repository as OWNER/REPO

## bk download list

List download files

**Uso:** `bk download list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: name, size, links)
- `-L, --limit int (default 30)` - Maximum number of files (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk download upload

Upload a file to the downloads directory

**Uso:** `bk download upload FILE [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: name, size, links)
- `--name string` - Remote file name (default: base name of FILE)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk extension

Manage bk extensions

Install, list, upgrade, and remove extensions. An extension is a git repository with an executable named bk-<name> at its root; `bk <name>` runs it, and PATH is searched as a fallback.

**Uso:** `bk extension <subcomando> [flags]`

## bk extension install

Install an extension

Clone an extension repository into the bk extensions directory. REPOSITORY can be a git URL, OWNER/REPO (Bitbucket Cloud), or HOST/OWNER/REPO.

**Uso:** `bk extension install REPOSITORY [flags]`

**Flags:**

- `--force` - Replace an installed extension
- `--name string` - Extension name (default: repository name)

## bk extension list

List installed extensions

**Uso:** `bk extension list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: name, path, dir, url)
- `--template string` - Format output with a Go template

## bk extension remove

Remove an installed extension

**Uso:** `bk extension remove NAME [flags]`

**Flags:**

- `-y, --yes` - Confirm removal

## bk extension upgrade

Upgrade installed extensions

**Uso:** `bk extension upgrade [NAME] [flags]`

**Flags:**

- `--all` - Upgrade every installed extension

## bk gpg-key

Manage GPG keys on your account

**Uso:** `bk gpg-key <subcomando> [flags]`

## bk gpg-key add

Add a GPG key

**Uso:** `bk gpg-key add [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, fingerprint, key_id, key, name, emails, created_on, expires_on, links)
- `--key-file string` - ASCII-armored public key file
- `--template string` - Format output with a Go template

## bk gpg-key delete

Delete a GPG key

**Uso:** `bk gpg-key delete FINGERPRINT [flags]`

**Flags:**

- `-y, --yes` - Confirm deletion

## bk gpg-key list

List GPG keys

**Uso:** `bk gpg-key list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, fingerprint, key_id, key, name, emails, created_on, expires_on, links)
- `--template string` - Format output with a Go template

## bk mcp

Model Context Protocol integration

**Uso:** `bk mcp <subcomando> [flags]`

## bk mcp serve

Serve bk tools over MCP on standard input/output

Run a Model Context Protocol (MCP) server on stdio.

Each tool invocation runs the bk binary with the corresponding command, so it
uses the same configuration, credentials, and flags. Use --read-only to expose
only tools that do not change remote state.

**Uso:** `bk mcp serve [flags]`

**Flags:**

- `--read-only` - Expose only read-only tools

## bk pipeline

Work with Bitbucket Pipelines

List, inspect, run, stop, and read logs from Bitbucket Pipelines, and manage pipeline variables.

**Uso:** `bk pipeline <subcomando> [flags]`

## bk pipeline cache

Manage Pipelines caches

**Uso:** `bk pipeline cache <subcomando> [flags]`

## bk pipeline cache delete

Delete Pipelines caches

Delete caches by UUID, or every cache matching NAME (the API's name filter).

**Uso:** `bk pipeline cache delete NAME_OR_UUID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk pipeline cache list

List Pipelines caches

**Uso:** `bk pipeline cache list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, pipeline_uuid, step_uuid, name, key_hash, path, file_size_bytes, created_on)
- `-L, --limit int (default 100)` - Maximum number of caches (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline known-host

Manage Pipelines known hosts

**Uso:** `bk pipeline known-host <subcomando> [flags]`

## bk pipeline known-host add

Add a known host

**Uso:** `bk pipeline known-host add [flags]`

**Flags:**

- `--hostname string` - Known host hostname
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, hostname, public_key)
- `--key string` - Base64 public key
- `--key-type string` - Public key type (for example ssh-rsa)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline known-host delete

Delete a known host

**Uso:** `bk pipeline known-host delete UUID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk pipeline known-host get

Show a known host

**Uso:** `bk pipeline known-host get UUID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, hostname, public_key)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline known-host list

List known hosts

**Uso:** `bk pipeline known-host list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, hostname, public_key)
- `-L, --limit int (default 30)` - Maximum number of hosts (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline known-host update

Update a known host

**Uso:** `bk pipeline known-host update UUID [flags]`

**Flags:**

- `--hostname string` - New hostname
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, hostname, public_key)
- `--key string` - New base64 public key
- `--key-type string` - New public key type
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline list

List pipeline runs

**Uso:** `bk pipeline list [flags]`

**Flags:**

- `-b, --branch string` - Filter by branch
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, build_number, creator, repository, target, trigger, state, variables, created_on, completed_on, build_seconds_used, links)
- `-L, --limit int (default 30)` - Maximum number of pipelines (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--status string` - Filter by status (SUCCESSFUL, FAILED, IN_PROGRESS, ...)
- `--template string` - Format output with a Go template

## bk pipeline logs

Print pipeline step logs

**Uso:** `bk pipeline logs UUID|BUILD [flags]`

**Flags:**

- `-f, --follow` - Stream new log output until the pipeline finishes
- `--interval duration (default 5s)` - Polling interval for --follow
- `-R, --repo string` - Repository as OWNER/REPO
- `--step string` - Step to print: 1-based index, name, or UUID

## bk pipeline run

Run a pipeline

**Uso:** `bk pipeline run [flags]`

**Flags:**

- `-b, --branch string` - Branch to run (default current branch)
- `--custom string` - Custom pipeline pattern
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, build_number, creator, repository, target, trigger, state, variables, created_on, completed_on, build_seconds_used, links)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template
- `--var stringArray` - Pipeline variable KEY=VALUE (repeatable)
- `-w, --web` - Open the pipeline in a browser

## bk pipeline runner

Manage Pipelines runners for a repository

**Uso:** `bk pipeline runner <subcomando> [flags]`

## bk pipeline runner create

Create a runner

Create a self-hosted runner. The returned OAuth client credentials are shown once in the response.

**Uso:** `bk pipeline runner create [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, name, labels, state, created_on, updated_on, oauth_client)
- `--label stringArray` - Runner label (repeatable)
- `--name string` - Runner name
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template
- `--uuid string` - Optional runner UUID

## bk pipeline runner delete

Delete a runner

**Uso:** `bk pipeline runner delete UUID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk pipeline runner get

Show a runner

**Uso:** `bk pipeline runner get UUID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, name, labels, state, created_on, updated_on, oauth_client)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline runner list

List runners

**Uso:** `bk pipeline runner list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, name, labels, state, created_on, updated_on, oauth_client)
- `-L, --limit int (default 30)` - Maximum number of runners (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline runner update

Update a runner

**Uso:** `bk pipeline runner update UUID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, name, labels, state, created_on, updated_on, oauth_client)
- `--label stringArray` - Replace labels (repeatable)
- `--name string` - New runner name
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline schedule

Manage pipeline schedules

**Uso:** `bk pipeline schedule <subcomando> [flags]`

## bk pipeline schedule create

Create a pipeline schedule

Create a scheduled pipeline. The cron expression uses seven fields (second precision), for example `0 0 12 * * ? *`.

**Uso:** `bk pipeline schedule create [flags]`

**Flags:**

- `-b, --branch string` - Branch to schedule (default current branch)
- `--cron string` - Cron expression with second precision (7 fields)
- `--disabled` - Create the schedule disabled
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, enabled, target, cron_pattern, created_on, updated_on)
- `--pattern string` - Pipeline selector pattern (default branch name)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline schedule delete

Delete a pipeline schedule

**Uso:** `bk pipeline schedule delete UUID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk pipeline schedule disable

Disable a pipeline schedule

**Uso:** `bk pipeline schedule disable UUID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, enabled, target, cron_pattern, created_on, updated_on)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline schedule enable

Enable a pipeline schedule

**Uso:** `bk pipeline schedule enable UUID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, enabled, target, cron_pattern, created_on, updated_on)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline schedule list

List pipeline schedules

**Uso:** `bk pipeline schedule list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, enabled, target, cron_pattern, created_on, updated_on)
- `-L, --limit int (default 30)` - Maximum number of schedules (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline ssh-key

Manage the Pipelines SSH key pair

**Uso:** `bk pipeline ssh-key <subcomando> [flags]`

## bk pipeline ssh-key delete

Delete the Pipelines SSH key pair

**Uso:** `bk pipeline ssh-key delete [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk pipeline ssh-key get

Show the Pipelines SSH public key

**Uso:** `bk pipeline ssh-key get [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: private_key, public_key)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline ssh-key set

Set the Pipelines SSH key pair

Set the key pair from files. Passing only --public-key-file updates the public key; passing a private key rotates the pair.

**Uso:** `bk pipeline ssh-key set [flags]`

**Flags:**

- `--private-key-file string` - File with the private key
- `--public-key-file string` - File with the public key
- `-R, --repo string` - Repository as OWNER/REPO

## bk pipeline stop

Stop a running pipeline

**Uso:** `bk pipeline stop UUID|BUILD [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO

## bk pipeline test-report

Show test reports for a pipeline step

Print the test report summary for a step, or its test cases (--cases) or reasons for one test case (--case UUID) as JSON.

**Uso:** `bk pipeline test-report UUID|BUILD [flags]`

**Flags:**

- `--case string` - Show reasons for this test case UUID
- `--cases` - List test cases instead of the summary
- `-R, --repo string` - Repository as OWNER/REPO
- `--step string` - Step: 1-based index, name, or UUID (required)

## bk pipeline variable

Manage pipeline variables

**Uso:** `bk pipeline variable <subcomando> [flags]`

## bk pipeline variable delete

Delete a pipeline variable

**Uso:** `bk pipeline variable delete UUID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO

## bk pipeline variable list

List pipeline variables

**Uso:** `bk pipeline variable list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, key, value, secured)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pipeline variable set

Create or update a pipeline variable

**Uso:** `bk pipeline variable set KEY VALUE [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `--secured` - Mark the variable as secured

## bk pipeline view

View a pipeline run

**Uso:** `bk pipeline view UUID|BUILD [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, build_number, creator, repository, target, trigger, state, variables, created_on, completed_on, build_seconds_used, links, steps)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template
- `-w, --web` - Open the pipeline in a browser

## bk pipeline watch

Wait for a pipeline to finish

**Uso:** `bk pipeline watch UUID|BUILD [flags]`

**Flags:**

- `--interval duration (default 5s)` - Polling interval
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, build_number, creator, repository, target, trigger, state, variables, created_on, completed_on, build_seconds_used, links)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pr

Work with pull requests

List, view, create, edit, review, merge, decline, and inspect pull requests.

**Uso:** `bk pr <subcomando> [flags]`

## bk pr approve

Approve a pull request

**Uso:** `bk pr approve [ID] [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO

## bk pr checkout

Check out a pull request branch

**Uso:** `bk pr checkout [ID] [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO

## bk pr checks

Show build statuses for a pull request

List the commit statuses reported for the pull request head. Exits 1 when any status failed and 8 when checks are still pending (unless --watch waits for them to finish).

**Uso:** `bk pr checks [ID] [flags]`

**Flags:**

- `--interval duration (default 5s)` - Polling interval for --watch
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, key, refname, url, state, name, description, created_on, updated_on, links)
- `-L, --limit int (default 100)` - Maximum number of statuses
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template
- `--watch` - Wait until all checks finish

## bk pr comment

Comment on a pull request

**Uso:** `bk pr comment <subcomando> [flags]`

**Flags:**

- `-b, --body string` - Comment body
- `-F, --body-file string` - Read the comment from a file (- for stdin)
- `--editor` - Write the comment in an editor
- `--reply-to int` - Reply to the comment with this ID
- `-R, --repo string` - Repository as OWNER/REPO

## bk pr comment delete

Delete a pull request comment

**Uso:** `bk pr comment delete PR_ID COMMENT_ID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk pr comment edit

Edit a pull request comment

**Uso:** `bk pr comment edit PR_ID COMMENT_ID [flags]`

**Flags:**

- `-b, --body string` - Comment body
- `-F, --body-file string` - Read the comment from a file (- for stdin)
- `-R, --repo string` - Repository as OWNER/REPO

## bk pr comment resolve

Resolve a pull request comment thread

**Uso:** `bk pr comment resolve PR_ID COMMENT_ID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO

## bk pr comment unresolve

Reopen a resolved pull request comment thread

**Uso:** `bk pr comment unresolve PR_ID COMMENT_ID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO

## bk pr comments

List pull request comments

**Uso:** `bk pr comments [ID] [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, content, user, created_on, updated_on, deleted, parent, inline, links)
- `-L, --limit int (default 100)` - Maximum number of comments
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pr commits

List commits in a pull request

**Uso:** `bk pr commits [ID] [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, hash, message, date, author, links)
- `-L, --limit int (default 100)` - Maximum number of commits
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pr create

Create a pull request

Open a pull request from the current branch (or --head) into the repository default branch (or --base).

Fails if a pull request is already open for the same source and destination: Bitbucket Cloud would
silently update that pull request instead of creating a new one. Pass --update to change it on purpose.

**Uso:** `bk pr create [flags]`

**Flags:**

- `-B, --base string` - Destination branch
- `-b, --body string` - Pull request description
- `-F, --body-file string` - Read the description from a file (- for stdin)
- `--close-source-branch` - Close the source branch after merging
- `--draft` - Create as a draft pull request
- `--editor` - Open an editor to write the title and description
- `-f, --fill` - Use the subject and body of the last commit on the source branch
- `-H, --head string` - Source branch
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, title, description, summary, state, author, source, destination, merge_commit, comment_count, task_count, close_source_branch, closed_by, reason, draft, queued, reviewers, participants, created_on, updated_on, links)
- `-R, --repo string` - Repository as OWNER/REPO
- `-r, --reviewer stringArray` - Request a review from a username (repeatable)
- `--template string` - Format output with a Go template
- `-t, --title string` - Pull request title
- `--update` - Update the pull request already open for the same branches instead of failing
- `-w, --web` - Open the pull request in a browser

## bk pr decline

Decline a pull request

**Uso:** `bk pr decline [ID] [flags]`

**Flags:**

- `--reason string` - Reason for declining (posted as a comment)
- `-R, --repo string` - Repository as OWNER/REPO

## bk pr diff

Show the diff of a pull request

**Uso:** `bk pr diff [ID] [flags]`

**Flags:**

- `--name-only` - List only the changed file paths
- `-R, --repo string` - Repository as OWNER/REPO

## bk pr edit

Edit a pull request

Change a pull request's title, description, base branch, reviewers, or draft state.

**Uso:** `bk pr edit [ID] [flags]`

**Flags:**

- `-B, --base string` - New destination branch
- `-b, --body string` - New description
- `-F, --body-file string` - Read the description from a file (- for stdin)
- `--draft` - Mark the pull request as draft
- `--editor` - Edit the title and description in an editor
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, title, description, summary, state, author, source, destination, merge_commit, comment_count, task_count, close_source_branch, closed_by, reason, draft, queued, reviewers, participants, created_on, updated_on, links)
- `--ready` - Mark the pull request as ready for review
- `-R, --repo string` - Repository as OWNER/REPO
- `-r, --reviewer stringArray` - Replace reviewers with these usernames (repeatable)
- `--template string` - Format output with a Go template
- `-t, --title string` - New title

## bk pr list

List pull requests

**Uso:** `bk pr list [flags]`

**Flags:**

- `-a, --author string` - Filter by author (@me or username)
- `-B, --base string` - Filter by destination branch
- `-H, --head string` - Filter by source branch
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, title, description, summary, state, author, source, destination, merge_commit, comment_count, task_count, close_source_branch, closed_by, reason, draft, queued, reviewers, participants, created_on, updated_on, links)
- `-L, --limit int (default 30)` - Maximum number of pull requests (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--reviewer string` - Filter by reviewer (@me or username)
- `-S, --search string` - Filter by title text
- `--state string (default open)` - Filter by state: open, merged, declined, all
- `--template string` - Format output with a Go template
- `-w, --web` - Open the pull request list in a browser

## bk pr merge

Merge a pull request

**Uso:** `bk pr merge [ID] [flags]`

**Flags:**

- `--close-source-branch` - Close the source branch after merging
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, title, description, summary, state, author, source, destination, merge_commit, comment_count, task_count, close_source_branch, closed_by, reason, draft, queued, reviewers, participants, created_on, updated_on, links)
- `-m, --message string` - Merge commit message
- `-R, --repo string` - Repository as OWNER/REPO
- `-s, --strategy string (default merge_commit)` - Merge strategy: merge_commit, squash, fast_forward
- `--template string` - Format output with a Go template

## bk pr queue

Work with merge queues

**Uso:** `bk pr queue <subcomando> [flags]`

## bk pr queue items

List pull requests in a merge queue

**Uso:** `bk pr queue items QUEUE_UUID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, status, rank, queued_on, last_activity_on, merge_queue, pipeline, pullrequest)
- `-L, --limit int (default 100)` - Maximum number of pull requests (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pr queue list

List merge queues

**Uso:** `bk pr queue list [flags]`

**Flags:**

- `-b, --branch string` - Filter by destination branch
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, name, state)
- `-L, --limit int (default 30)` - Maximum number of queues (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pr queue remove

Remove a pull request from a merge queue

**Uso:** `bk pr queue remove QUEUE_UUID PR_ID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm removal

## bk pr ready

Mark a draft pull request as ready for review

**Uso:** `bk pr ready [ID] [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, title, description, summary, state, author, source, destination, merge_commit, comment_count, task_count, close_source_branch, closed_by, reason, draft, queued, reviewers, participants, created_on, updated_on, links)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pr reopen

Reopen a declined pull request

**Uso:** `bk pr reopen [ID] [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO

## bk pr request-changes

Request changes on a pull request

**Uso:** `bk pr request-changes [ID] [flags]`

**Flags:**

- `--clear` - Clear your change request
- `-R, --repo string` - Repository as OWNER/REPO

## bk pr status

Show pull requests relevant to you

Show the open pull request for the current branch, pull requests you authored, and pull requests awaiting your review.

**Uso:** `bk pr status [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: currentBranch, createdByYou, reviewRequested)
- `-L, --limit int (default 30)` - Maximum number of pull requests per section (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk pr unapprove

Remove your approval from a pull request

**Uso:** `bk pr unapprove [ID] [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO

## bk pr view

View a pull request

**Uso:** `bk pr view [ID] [flags]`

**Flags:**

- `-c, --comments` - Include comments
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, title, description, summary, state, author, source, destination, merge_commit, comment_count, task_count, close_source_branch, closed_by, reason, draft, queued, reviewers, participants, created_on, updated_on, links, comments)
- `-L, --limit int (default 100)` - Maximum number of comments
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template
- `-w, --web` - Open the pull request in a browser

## bk repo

Work with Bitbucket repositories

List, view, create, clone, fork, edit, and delete repositories.

**Uso:** `bk repo <subcomando> [flags]`

## bk repo clone

Clone a repository

**Uso:** `bk repo clone [OWNER/REPO] [DIRECTORY] [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `--ssh` - Clone using SSH

## bk repo create

Create a repository

**Uso:** `bk repo create OWNER/REPO [flags]`

**Flags:**

- `--clone` - Clone the repository after creating it
- `-d, --description string` - Repository description
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, full_name, name, slug, is_private, scm, description, language, fork_policy, owner, project, mainbranch, parent, links, created_on, updated_on)
- `--project string` - Cloud project key
- `--public` - Create a public repository
- `--scm string (default git)` - Repository SCM
- `--template string` - Format output with a Go template

## bk repo default-reviewer

Manage repository default reviewers

**Uso:** `bk repo default-reviewer <subcomando> [flags]`

## bk repo default-reviewer add

Add a default reviewer

**Uso:** `bk repo default-reviewer add USERNAME [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk repo default-reviewer list

List default reviewers

**Uso:** `bk repo default-reviewer list [flags]`

**Flags:**

- `--effective` - Include project-level and effective reviewers with types
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields
- `-L, --limit int (default 100)` - Maximum number of reviewers (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk repo default-reviewer remove

Remove a default reviewer

**Uso:** `bk repo default-reviewer remove USERNAME [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm removal

## bk repo delete

Delete a repository

**Uso:** `bk repo delete [OWNER/REPO] [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk repo edit

Edit repository settings

**Uso:** `bk repo edit [OWNER/REPO] [flags]`

**Flags:**

- `--default-branch string` - Default branch name
- `-d, --description string` - Repository description
- `--editor` - Edit the repository description in your editor
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, full_name, name, slug, is_private, scm, description, language, fork_policy, owner, project, mainbranch, parent, links, created_on, updated_on)
- `--private` - Make the repository private
- `--public` - Make the repository public
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk repo fork

Fork a repository

**Uso:** `bk repo fork [OWNER/REPO] [flags]`

**Flags:**

- `--clone` - Clone the fork after creating it
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, full_name, name, slug, is_private, scm, description, language, fork_policy, owner, project, mainbranch, parent, links, created_on, updated_on)
- `--name string` - Name for the fork
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Destination workspace

## bk repo forks

List forks of a repository

**Uso:** `bk repo forks [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, full_name, name, slug, is_private, scm, description, language, fork_policy, owner, project, mainbranch, parent, links, created_on, updated_on)
- `-L, --limit int (default 30)` - Maximum number of forks (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--role string` - Filter by role: owner, admin, contributor, member
- `--sort string` - Sort field (for example -updated_on)
- `--template string` - Format output with a Go template

## bk repo list

List repositories in a workspace or project

**Uso:** `bk repo list [WORKSPACE] [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, full_name, name, slug, is_private, scm, description, language, fork_policy, owner, project, mainbranch, parent, links, created_on, updated_on)
- `-L, --limit int (default 30)` - Maximum number of repositories (0 for all)
- `--role string` - Filter by role: admin, contributor, member, owner
- `--sort string (default -updated_on)` - Sort field
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace or project key

## bk repo permission

Manage explicit repository permissions

**Uso:** `bk repo permission <subcomando> [flags]`

## bk repo permission list

List explicit repository permissions

**Uso:** `bk repo permission list [flags]`

**Flags:**

- `--group` - List group permissions instead of user permissions
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields
- `-L, --limit int (default 100)` - Maximum number of permissions (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk repo permission remove

Remove an explicit repository permission

**Uso:** `bk repo permission remove USER_OR_GROUP [flags]`

**Flags:**

- `--group` - Treat the argument as a group slug
- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm removal

## bk repo permission set

Set an explicit repository permission

Set a user or group permission: read, write, or admin. Use --group for a group slug.

**Uso:** `bk repo permission set USER_OR_GROUP [flags]`

**Flags:**

- `--group` - Treat the argument as a group slug
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields
- `--permission string` - Permission: read, write, or admin
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk repo view

View a repository

**Uso:** `bk repo view [OWNER/REPO] [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, full_name, name, slug, is_private, scm, description, language, fork_policy, owner, project, mainbranch, parent, links, created_on, updated_on)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template
- `-w, --web` - Open the repository in a browser

## bk repo watchers

List users watching a repository

**Uso:** `bk repo watchers [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, username, nickname, display_name, name, slug, links)
- `-L, --limit int (default 100)` - Maximum number of watchers (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk search

Search Bitbucket

**Uso:** `bk search <subcomando> [flags]`

## bk search code

Search code in a workspace

Search code in a Cloud workspace.

Atlassian announced the deprecation of the workspace code search endpoint for
November 2026. Data Center has no equivalent public API.

**Uso:** `bk search code QUERY [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, file, content_matches)
- `-L, --limit int (default 30)` - Maximum number of results (0 for all)
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk snippet

Work with Bitbucket snippets

List, view, create, clone, and delete snippets in a workspace.

**Uso:** `bk snippet <subcomando> [flags]`

## bk snippet clone

Clone a snippet as a git repository

**Uso:** `bk snippet clone ID [DIRECTORY] [flags]`

**Flags:**

- `-w, --workspace string` - Workspace slug

## bk snippet create

Create a snippet

Create a snippet from one or more local files. Use --file NAME=PATH to control the snippet file name.

**Uso:** `bk snippet create [flags]`

**Flags:**

- `-f, --file stringArray` - File to include (PATH or NAME=PATH, repeatable)
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, title, scm, is_private, owner, creator, created_on, updated_on, files, links)
- `--private` - Create a private snippet
- `--template string` - Format output with a Go template
- `-t, --title string` - Snippet title
- `-w, --workspace string` - Workspace slug

## bk snippet delete

Delete a snippet

**Uso:** `bk snippet delete ID [flags]`

**Flags:**

- `-w, --workspace string` - Workspace slug
- `-y, --yes` - Confirm deletion

## bk snippet list

List snippets

**Uso:** `bk snippet list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, title, scm, is_private, owner, creator, created_on, updated_on, files, links)
- `-L, --limit int (default 30)` - Maximum number of snippets (0 for all)
- `--role string` - Filter by role: owner, contributor, member
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk snippet view

View a snippet

**Uso:** `bk snippet view ID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, title, scm, is_private, owner, creator, created_on, updated_on, files, links)
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk source

Inspect repository files, diffs, and patches

List files and directories, read raw file contents, and stream diffs or patches between revisions (Bitbucket Cloud).

**Uso:** `bk source <subcomando> [flags]`

## bk source cat

Print the raw contents of a file at a revision

**Uso:** `bk source cat REF PATH [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO

## bk source diff

Show the diff between two revisions (for example main..feature)

**Uso:** `bk source diff SPEC [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO

## bk source list

List files and directories at a revision

**Uso:** `bk source list REF [PATH] [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, path, size, attributes, commit, links)
- `-L, --limit int (default 100)` - Maximum number of entries (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk source patch

Show the patch between two revisions

**Uso:** `bk source patch SPEC [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO

## bk ssh-key

Manage SSH keys on your account

**Uso:** `bk ssh-key <subcomando> [flags]`

## bk ssh-key add

Add an SSH key

**Uso:** `bk ssh-key add [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, label, key, fingerprint, created_on, last_used, links)
- `--key-file string` - Public key file
- `--template string` - Format output with a Go template
- `--title string (default bk)` - Key label

## bk ssh-key delete

Delete an SSH key

**Uso:** `bk ssh-key delete ID [flags]`

**Flags:**

- `-y, --yes` - Confirm deletion

## bk ssh-key list

List SSH keys

**Uso:** `bk ssh-key list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, id, label, key, fingerprint, created_on, last_used, links)
- `--template string` - Format output with a Go template

## bk tag

Work with repository tags

**Uso:** `bk tag <subcomando> [flags]`

## bk tag create

Create a tag

**Uso:** `bk tag create NAME [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, name, target, message, date, tagger, links)
- `-m, --message string` - Tag message
- `-R, --repo string` - Repository as OWNER/REPO
- `--target string` - Commit hash to tag
- `--template string` - Format output with a Go template

## bk tag delete

Delete a tag

**Uso:** `bk tag delete NAME [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk tag list

List tags

**Uso:** `bk tag list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, name, target, message, date, tagger, links)
- `-L, --limit int (default 30)` - Maximum number of tags (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk tag view

View a tag

**Uso:** `bk tag view NAME [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, name, target, message, date, tagger, links)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk upgrade

Upgrade bk to the latest release

Check GitHub releases for a newer bk, verify the archive checksum, and replace the running binary. Use --check to only report availability.

**Uso:** `bk upgrade [flags]`

**Flags:**

- `--check` - Only report whether a newer release exists
- `--force` - Reinstall even when already up to date
- `--verify-signature` - Verify the cosign keyless signature of checksums.txt before installing (requires cosign)

## bk version

Print the version of bk

**Uso:** `bk version [flags]`

## bk webhook

Manage repository webhooks

**Uso:** `bk webhook <subcomando> [flags]`

## bk webhook create

Create a webhook

**Uso:** `bk webhook create [flags]`

**Flags:**

- `-d, --description string` - Webhook description
- `--event stringArray (default [repo:push])` - Event to subscribe to (repeatable)
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, description, url, active, events, secret, created_at, links)
- `-R, --repo string` - Repository as OWNER/REPO
- `--secret string` - Webhook secret
- `--template string` - Format output with a Go template
- `--url string` - Webhook target URL

## bk webhook delete

Delete a webhook

**Uso:** `bk webhook delete UUID [flags]`

**Flags:**

- `-R, --repo string` - Repository as OWNER/REPO
- `-y, --yes` - Confirm deletion

## bk webhook edit

Edit a webhook

**Uso:** `bk webhook edit UUID [flags]`

**Flags:**

- `--active` - Enable or disable the webhook (--active=false to disable)
- `-d, --description string` - Webhook description
- `--editor` - Edit the webhook description in your editor
- `--event stringArray` - Event to subscribe to (repeatable, replaces the list)
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, description, url, active, events, secret, created_at, links)
- `-R, --repo string` - Repository as OWNER/REPO
- `--secret string` - Webhook secret
- `--template string` - Format output with a Go template
- `--url string` - Webhook target URL

## bk webhook list

List webhooks

**Uso:** `bk webhook list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, description, url, active, events, secret, created_at, links)
- `-L, --limit int (default 30)` - Maximum number of webhooks (0 for all)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk webhook view

View a webhook

**Uso:** `bk webhook view UUID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, description, url, active, events, secret, created_at, links)
- `-R, --repo string` - Repository as OWNER/REPO
- `--template string` - Format output with a Go template

## bk workspace

Work with Bitbucket workspaces

List workspaces, view one workspace, inspect its members, and list its projects.

**Uso:** `bk workspace <subcomando> [flags]`

## bk workspace list

List workspaces

**Uso:** `bk workspace list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, slug, name, is_private, is_personal, links)
- `-L, --limit int (default 30)` - Maximum number of workspaces (0 for all)
- `--template string` - Format output with a Go template

## bk workspace members

List workspace members

**Uso:** `bk workspace members [SLUG] [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, user, workspace)
- `-L, --limit int (default 100)` - Maximum number of members (0 for all)
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk workspace oidc

Show the workspace Pipelines OIDC configuration

**Uso:** `bk workspace oidc [flags]`

**Flags:**

- `--keys` - Show the JWKS keys document instead of discovery
- `-w, --workspace string` - Workspace slug

## bk workspace project

Work with workspace projects

**Uso:** `bk workspace project <subcomando> [flags]`

## bk workspace project create

Create a project

**Uso:** `bk workspace project create [KEY] [flags]`

**Flags:**

- `-d, --description string` - Project description
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, key, name, description, is_private, links)
- `--key string` - Project key (alternative to positional KEY)
- `--name string` - Project name (default: key)
- `--public` - Create a public project
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk workspace project delete

Delete a project

**Uso:** `bk workspace project delete KEY [flags]`

**Flags:**

- `-w, --workspace string` - Workspace slug
- `-y, --yes` - Confirm deletion

## bk workspace project edit

Edit a project

**Uso:** `bk workspace project edit KEY [flags]`

**Flags:**

- `-d, --description string` - New description
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, key, name, description, is_private, links)
- `--name string` - New project name
- `--private` - Make the project private
- `--public` - Make the project public
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk workspace project list

List projects in a workspace

**Uso:** `bk workspace project list [WORKSPACE] [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, key, name, description, is_private, links)
- `-L, --limit int (default 30)` - Maximum number of projects (0 for all)
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk workspace project permission

Manage explicit project permissions

**Uso:** `bk workspace project permission <subcomando> [flags]`

## bk workspace project permission list

List explicit project permissions

**Uso:** `bk workspace project permission list KEY [flags]`

**Flags:**

- `--group` - List group permissions
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields
- `-L, --limit int (default 100)` - Maximum number of permissions (0 for all)
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk workspace project permission remove

Remove an explicit project permission

**Uso:** `bk workspace project permission remove KEY USER_OR_GROUP [flags]`

**Flags:**

- `--group` - Treat the second argument as a group slug
- `-w, --workspace string` - Workspace slug
- `-y, --yes` - Confirm removal

## bk workspace project permission set

Set an explicit project permission

Permission values: read, write, create-repo, admin. Use --group for a group slug.

**Uso:** `bk workspace project permission set KEY USER_OR_GROUP [flags]`

**Flags:**

- `--group` - Treat the second argument as a group slug
- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields
- `--permission string` - Permission: read, write, create-repo, or admin
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk workspace project view

View a project

**Uso:** `bk workspace project view KEY [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, key, name, description, is_private, links)
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk workspace runner

Manage workspace-level Pipelines runners

**Uso:** `bk workspace runner <subcomando> [flags]`

## bk workspace runner create

Create a workspace runner

**Uso:** `bk workspace runner create [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, name, labels, state, created_on, updated_on, oauth_client)
- `--label stringArray` - Runner label (repeatable)
- `--name string` - Runner name
- `--template string` - Format output with a Go template
- `--uuid string` - Optional runner UUID
- `-w, --workspace string` - Workspace slug

## bk workspace runner delete

Delete a workspace runner

**Uso:** `bk workspace runner delete UUID [flags]`

**Flags:**

- `-w, --workspace string` - Workspace slug
- `-y, --yes` - Confirm deletion

## bk workspace runner get

Show a workspace runner

**Uso:** `bk workspace runner get UUID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, name, labels, state, created_on, updated_on, oauth_client)
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk workspace runner list

List workspace runners

**Uso:** `bk workspace runner list [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, name, labels, state, created_on, updated_on, oauth_client)
- `-L, --limit int (default 30)` - Maximum number of runners (0 for all)
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk workspace runner update

Update a workspace runner

**Uso:** `bk workspace runner update UUID [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: uuid, name, labels, state, created_on, updated_on, oauth_client)
- `--label stringArray` - Replace labels (repeatable)
- `--name string` - New runner name
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk workspace variable

Manage workspace-level pipeline variables

**Uso:** `bk workspace variable <subcomando> [flags]`

## bk workspace variable delete

Delete a workspace pipeline variable

**Uso:** `bk workspace variable delete KEY_OR_UUID [flags]`

**Flags:**

- `-w, --workspace string` - Workspace slug
- `-y, --yes` - Confirm deletion

## bk workspace variable list

List workspace pipeline variables

**Uso:** `bk workspace variable list [WORKSPACE] [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, key, value, secured)
- `--template string` - Format output with a Go template
- `-w, --workspace string` - Workspace slug

## bk workspace variable set

Create or update a workspace pipeline variable

**Uso:** `bk workspace variable set KEY VALUE [flags]`

**Flags:**

- `--secured` - Mark the variable as secured
- `-w, --workspace string` - Workspace slug

## bk workspace view

View a workspace

**Uso:** `bk workspace view [SLUG] [flags]`

**Flags:**

- `--jq string` - Filter JSON output with a jq expression
- `--json[=FIELDS]` - Output JSON; use --json=FIELD,... to select fields (fields: type, uuid, slug, name, is_private, is_personal, links)
- `--template string` - Format output with a Go template
- `-w, --web` - Open the workspace in a browser
- `--workspace string` - Workspace slug
