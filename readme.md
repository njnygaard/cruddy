# cruddy

A Go CLI tool that executes parameterized HTTP requests defined as shell scripts in a separate git-managed collection repository.
Think Postman, but scripts are plain bash, variables live in named environments, and everything is transparent and debuggable.

Scripts can be single curl calls or multi-step orchestration scripts that chain multiple `cruddy run` calls together for end-to-end test scenarios.

## Install

```bash
go install github.com/njnygaard/cruddy@latest
```

Or build from source:

```bash
git clone https://github.com/njnygaard/cruddy.git
cd cruddy
go build .
```

## Quick Start

```bash
# Point cruddy at your collection directory
cruddy init --collection /path/to/my-api-collection

# Set up variables for the default environment
cruddy var set BASE_URL http://localhost:3000
cruddy var set EMAIL "admin@example.com"
cruddy var set PASSWORD "secret123"

# Run a script — variables are injected as environment variables
cruddy run auth/login --extract TOKEN=.data.token

# TOKEN is now persisted and available to subsequent runs
cruddy run users/me
```

## Collection Structure

A collection is a directory of `.sh` scripts, organized into folders. Each script is a standalone bash file that uses environment variables for parameterization.

```
my-api-collection/
├── auth/
│   ├── login.sh
│   └── logout.sh
├── users/
│   ├── me.sh
│   ├── get.sh
│   └── create.sh
├── orders/
│   ├── list.sh
│   └── get.sh
└── BEND-842/
    └── roundtrip/
        └── get-put-get.sh
```

### Single-Request Scripts

A single curl call with environment variables:

```bash
#!/usr/bin/env bash
curl -s -X POST "${BASE_URL}/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email": "'"${EMAIL}"'", "password": "'"${PASSWORD}"'"}'
```

### Orchestration Scripts

Multi-step test cases that chain `cruddy run` calls, loop over values, and compare results. These are self-contained — all values and steps needed to reproduce an issue are embedded in the script.

```bash
#!/usr/bin/env bash
echo "=== Step 1: Get original ==="
cruddy run snapshots/get --extract ORIGINAL=.data.name

echo "=== Step 2: Update ==="
cruddy run snapshots/put

echo "=== Step 3: Verify roundtrip ==="
cruddy run snapshots/get --extract UPDATED=.data.name
```

When running orchestration scripts, cruddy automatically detects multiple HTTP calls and suppresses the HTTP summary table (which would only show the last call's metadata). The full script output is shown verbatim.

Scripts are referenced by path without the `.sh` extension:

```bash
cruddy run auth/login
cruddy run users/me
cruddy run BEND-842/roundtrip/get-put-get
```

## Commands

### `cruddy init`

Create the config directory and default config file.

```bash
cruddy init --collection /path/to/collection
cruddy init --collection /path/to/collection --env-name dev
```

| Flag | Description |
|---|---|
| `--collection, -c` | Collection directory path (required) |
| `--env-name` | Initial environment name (default: `default`) |

### `cruddy run <endpoint-path>`

Execute an endpoint script with environment variables injected from the active environment.

```bash
cruddy run auth/login
cruddy run auth/login --extract TOKEN=.data.token
cruddy run auth/login --extract TOKEN=.data.token --extract USER_ID=.data.user.id
cruddy run auth/login --extract TOKEN=.data.token -s
cruddy run health --dry-run
cruddy run users/me --timeout 60s
cruddy run users/me --raw
```

| Flag | Description |
|---|---|
| `--extract` | Extract a value from the JSON response (`KEY=.jq.path`, repeatable) |
| `--dry-run` | Show what would execute without running (masks sensitive values) |
| `--raw` | Raw output, no formatting |
| `-s, --silent` | Suppress body output (useful with `--extract` when you only care about saving the value) |
| `--timeout` | Execution timeout (default: `30s`) |

The `--extract` flag uses full [jq](https://jqlang.github.io/jq/) expression syntax. Extracted values are saved to the active environment's variables and available to subsequent runs.

### `cruddy list`

List endpoints in the collection.

```bash
cruddy list
```
```
├── auth/
│   └── login
├── BEND-842/
│   └── roundtrip/
│       └── get-put-get [multi]
├── health
└── users/
    └── me
```

Orchestration scripts (those containing `cruddy run` calls) are annotated with `[multi]`.

```bash
cruddy list --flat
```
```
BEND-842/roundtrip/get-put-get [multi]
auth/login
health
users/me
```

| Flag | Description |
|---|---|
| `--flat` | Flat listing instead of tree |

### `cruddy env`

Manage named environments. Each environment has its own set of variables.

```bash
cruddy env list                        # List environments (* marks default)
cruddy env create staging              # Create a new environment
cruddy env create staging --copy-from dev  # Copy variables from another env
cruddy env switch staging              # Set the default environment
cruddy env delete staging              # Delete an environment
cruddy env delete dev --force          # Delete even if it's the default
```

### `cruddy var`

Manage variables in the active environment.

```bash
cruddy var set BASE_URL http://localhost:3000
cruddy var get BASE_URL
cruddy var list
cruddy var list --show-values
cruddy var delete BASE_URL
cruddy var delete BASE_URL --force     # No error if missing
```

`var list` without `--show-values` indicates whether each variable is set and whether it is sensitive:

```
BASE_URL  (set)
TOKEN     (set, sensitive)
```

Variable names must match `^[A-Za-z_][A-Za-z0-9_]*$`.

### `cruddy config`

Manage top-level configuration values.

```bash
cruddy config get collection_path
cruddy config set collection_path /new/path
cruddy config show
cruddy config show --format json
```

Supported keys: `collection_path`, `default_env`.

### `cruddy completion`

Generate shell completion scripts.

```bash
# Bash
source <(cruddy completion bash)

# Zsh
cruddy completion zsh > "${fpath[1]}/_cruddy"

# Fish
cruddy completion fish | source

# PowerShell
cruddy completion powershell | Out-String | Invoke-Expression
```

Completion includes endpoint path tab-completion for `cruddy run`.

## Global Flags

| Flag | Description |
|---|---|
| `--env, -e` | Override active environment for this invocation |
| `--config` | Override config file path |
| `--verbose, -v` | Verbose output |

## Execution Pipeline

When you run `cruddy run auth/login --extract TOKEN=.data.token`:

1. **Load config** — determine active environment (`--env` flag or `default_env`)
2. **Resolve script** — `collection_path` + `auth/login` + `.sh`, verify it exists
3. **Build env vars** — start with `os.Environ()`, overlay the environment's variables
4. **Execute** — `bash <script>` with constructed env, working directory = script's parent. A `BASH_ENV` curl wrapper intercepts curl calls to capture HTTP metadata (status code, duration, size). The wrapper unsets `BASH_ENV` after sourcing to prevent leaking into child processes.
5. **Output** — full stdout printed to terminal (pretty-printed JSON in TTY, raw otherwise). For single-request scripts, an HTTP summary table (status/duration/size) is shown on stderr. For orchestration scripts (multiple curl calls), the summary is suppressed since it would only reflect the last call.
6. **Extract** — parse stdout as JSON, run gojq queries
7. **Persist** — save extracted values to the active environment, write config to disk

## Config File

Stored at `~/.config/cruddy/config.yaml`. Override with `--config <path>`. File permissions are `0600` since it may contain tokens and secrets.

```yaml
collection_path: /path/to/my-api-collection
default_env: dev
environments:
  dev:
    variables:
      BASE_URL: http://localhost:3000
      TOKEN: abc123
  staging:
    variables:
      BASE_URL: https://staging.api.example.com
      TOKEN: ""
```

## Security

- **Path traversal protection** — `..` in endpoint paths is rejected
- **Config file permissions** — `0600` (owner read/write only)
- **Dry-run masking** — variable names containing TOKEN, SECRET, PASSWORD, or KEY have values masked in `--dry-run` output
- **Variable name validation** — must match `^[A-Za-z_][A-Za-z0-9_]*$`
- **Environment variable injection** — uses standard shell environment variables, no template engine, avoids injection

## Design Decisions

- **Executable bash scripts** as endpoints — runnable standalone, transparent, debuggable
- **Orchestration scripts** — multi-step test cases that chain `cruddy run` calls, automatically detected and handled (no truncation, no misleading HTTP summary)
- **Environment variables** for parameterization — standard shell behavior, no template engine
- **Local path** to collection repo — user manages their own git clone
- **Named environments** with separate variable sets — switch contexts with `--env` or `env switch`
- **gojq** for extraction — full jq language support, pure Go, no external `jq` binary required
- **Single YAML config file** — simple, readable, viper-compatible
- **Exit code propagation** — non-zero script exit codes propagate to cruddy's exit code
