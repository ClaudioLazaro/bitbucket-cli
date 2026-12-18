---
name: bk
description: Use the bk CLI (and its MCP server) to work with Bitbucket Cloud and Data Center - repositories, pull requests, pipelines, workspaces, snippets, downloads, deployments, reports, commit statuses, and extensions. Use when a task involves Bitbucket operations from the terminal or an agent.
---

# bk — Bitbucket CLI for agents

`bk` mirrors the ergonomics of the GitHub CLI (`gh`) for Bitbucket Cloud and
Bitbucket Data Center.

## Quick checks

```sh
bk --version
bk auth status --skip-verify        # configured hosts and token sources
bk auth login --web                 # OAuth 2.0 browser login (Cloud)
bk repo list -R OWNER/REPO
```

Inside a git clone of a Bitbucket repository, `-R OWNER/REPO` is inferred from
the git remote. Use `-R OWNER/REPO` for another repository, or
`--hostname HOST` to select a configured host.

## Machine-readable output

Every data command supports structured output; prefer it over parsing tables:

```sh
bk pr list -R acme/widgets --state open --json
bk pr view 42 -R acme/widgets --json --jq '{title, state, source: .source.branch.name}'
bk repo list acme --json=slug,is_private
bk pipeline logs 123 -R acme/widgets --step 1
```

- `--json=FIELD,...` validates field names; run `bk <cmd> --help` to see the
  available fields. Nested paths use dots (`author.display_name`).
- Unknown fields return an error listing available fields.
- `--template '{{.title}}'` renders a Go template (`timeago`, `truncate`,
  `indent`, `tablerow`, `join`, `json` functions).
- Tables become TSV when stdout is not a TTY.

## Common workflows

```sh
# Pull requests
bk pr list -R acme/widgets --state open --limit 20 --json
bk pr view 42 -R acme/widgets --comments
bk pr diff 42 -R acme/widgets --name-only
bk pr checks 42 -R acme/widgets --watch
bk pr create -R acme/widgets --head feature/x --base main --fill
bk pr edit 42 -R acme/widgets --title "New title" --body-file notes.md
bk pr merge 42 -R acme/widgets --strategy squash --close-source-branch
bk pr comment 42 -R acme/widgets --body "Looks good"

# Pipelines
bk pipeline list -R acme/widgets --branch main --json
bk pipeline view 123 -R acme/widgets --json
bk pipeline run -R acme/widgets --branch main --var ENV=staging
bk pipeline logs 123 -R acme/widgets --follow
bk pipeline watch 123 -R acme/widgets

# Commits, statuses, and reports
bk commit status list <hash> -R acme/widgets
bk commit status create <hash> -R acme/widgets --key CI --state SUCCESSFUL
bk commit report set <hash> ci -R acme/widgets --title "CI" --report-type TEST --result PASSED

# Raw API escape hatch
bk api /repositories/acme/widgets -H "Accept: application/json"
bk api /repositories/acme/widgets/pullrequests --paginate --jq '.[].title'

# Extensions and upgrade
bk extension install owner/bk-tool
bk upgrade --check
```

## Safety and exit codes

- `pr checks` exits `8` when checks are pending, `1` when checks failed.
- Mutating commands (`merge`, `delete`, `create`, `edit`, `webhook create`,
  `repo delete`, ...) change remote state. Confirm intent before running them,
  especially with `--yes` or `--force`.
- Avoid passing secrets on the command line. Use `BK_TOKEN`, the keyring, or
  `--with-token` on stdin.
- `BK_HTTP_DEBUG=1` logs requests (tokens are not logged).
- `BK_FORCE_FILE_STORE=1` forces the `0600` credentials file (containers/CI).

## MCP server

For agent tool-calling integrations, `bk` ships an MCP stdio server:

```sh
bk mcp serve --read-only
bk mcp serve
```

It exposes tools such as `repo_list`, `repo_view`, `pr_list`, `pr_view`,
`pr_create`, `pr_comment`, `pr_merge`, `pr_checks`, `pipeline_list`,
`pipeline_view`, `pipeline_run`, `pipeline_logs`, `workspace_list`,
`commit_status_list`, `search_code`, `api_get`, and `api_request`.
`--read-only` removes tools that mutate remote state. Configure the MCP client
to run `bk mcp serve` with the same environment used by the CLI
(`BK_HOST`, `BK_TOKEN`, `BK_CONFIG_DIR`, etc.).

## Data Center

Data Center hosts use the REST 1.0 API (`BK_HOST=https://bitbucket.example.com`,
optional `BK_PROJECT`/`BK_REPO` or `-R PROJ/repo`). Repository, branch, and
pull request commands adapt payloads automatically; commands without Data
Center support fail with a clear unsupported error. Use `bk api` for endpoints
not wrapped yet.
