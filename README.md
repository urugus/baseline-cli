# baseline-cli

CLI for IssueHunt Baseline. List and inspect vulnerabilities with GET requests.
Only the explicit `vulnerabilities update` command changes data in Baseline.

## Install

With Homebrew:

```sh
brew tap urugus/tap
brew install baseline
```

From source:

```sh
go install github.com/urugus/baseline-cli/cmd/baseline@latest
```

For local development:

```sh
git clone https://github.com/urugus/baseline-cli.git
cd baseline-cli
make install
```

Or build a local binary:

```sh
make build
./baseline version
```

## Authentication

For CI, set `BASELINE_API_KEY`.

```sh
export BASELINE_API_KEY='...'
```

For local use, save the key to the baseline config file:

```sh
baseline config set api-key
baseline config get api-key
baseline config path
```

## Read vulnerabilities

```sh
baseline vulnerabilities list
baseline vulnerabilities list --page 1 --per-page 20
baseline vulnerabilities list --asset TOKIUM/drwallet-worker --severity critical --all
baseline vulnerabilities list --asset-id 140e0253-9bbc-4f60-9ad2-e2742aa11b2a --severity critical --all
baseline vulnerabilities list --format json
baseline vulnerabilities list --format ndjson
baseline vulnerabilities get <id>
baseline vulnerabilities get <id> --format json
```

`--format` supports `table`, `json`, and `ndjson`. The default is `table`.
The legacy `--json` flag is still supported as an alias for `--format json`.
Use `ndjson` for one-record-per-line output that is easy to stream, filter, and
pass to coding agents or other command-line tools.

## Change one vulnerability's status

Use a User API Key with permission to change the finding. Copy its UUID from
the ID column of `vulnerabilities list`. The display number (NB) is not an ID.
Both examples below **write to Baseline**.

```sh
baseline vulnerabilities update <id> --status remediate
baseline vulnerabilities update <id> --status invalidate --reason "False positive confirmed by review"
```

Specify `--status` exactly once. The Baseline API v1 action types are
`triage`, `remediate`, `closed.resolved`, `suspend`, and `invalidate`.
The server decides which transitions are permitted for the current state and key.

The [IssueHunt CLI v0.1.0](https://www.npmjs.com/package/@issuehunt-io/baseline/v/0.1.0)
documents this operation as `vulnerabilities action`. Its
`schema vulnerabilities action` requires only `type` (the status).
An optional, nonblank `--reason` goes into `summary`, including for `invalidate`.
This records a reason on the action. Posting a separate comment would require
the distinct `vulnerabilities message` operation, which this CLI does not call.

The command prints a plain-text confirmation. Structured formats and custom
API base URLs are for reads only. If a connection fails, check the finding
with `vulnerabilities get` before retrying.

## Safety Policy

- List and get use only GET. Filtering with `list --status` never writes.
- Update sends one POST to `https://baseline-api.issuehunt.io/api/v1/vulnerabilities/{id}/actions`
  after input validation. It does not follow redirects.
- No generic request command or bulk updates are available.
- API keys come from `BASELINE_API_KEY` or local configuration. Keep them private.

## Release

Build release artifacts:

```sh
make release VERSION=v0.1.0
```

This creates platform binaries and `checksums.txt` under `dist/`.

To publish a GitHub Release, push a version tag:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The release workflow builds binaries for macOS, Linux, and Windows, then uploads
them with SHA-256 checksums.

CI and release jobs use GitHub Actions `ubuntu-slim` runners because the build is
lightweight and does not require Docker, service containers, or privileged
operations.

Maintainers can also run the release workflow manually with a version such as
`v0.3.0`. Manual releases create the tag, publish GitHub Release assets, and can
open a Homebrew tap update PR. The tap PR requires a repository secret named
`RELEASE_PAT` with push access to `urugus/homebrew-tap`.

Release preparation can be delegated to Claude Code Actions through the
`Prepare Release PR` workflow. That workflow asks Claude to inspect changes since
the previous tag and open a release preparation PR, but it is intentionally not
allowed to create tags, publish releases, or update the Homebrew tap.
