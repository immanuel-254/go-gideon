# go-gideon

`go-gideon` is a Go project blueprint for future projects.

## Principles

- All development automation is Go code.
- No Makefiles, Taskfiles, Justfiles, or shell automation.
- No VS Code settings and no gopls-specific assumptions.
- `agents.go` is the executable source of truth for human and AI-agent rules.
- `agents.md` only points agents to `agents.go`.
- The same command runs locally and in CI:

```sh
go run ./cmd/dev check
```

## Setup

Install Go, then install the pinned tools:

```sh
go run ./cmd/dev tools
```

## Commands

```sh
go run ./cmd/dev fmt     # format with gofumpt and goimports
go run ./cmd/dev lint    # golangci-lint
go run ./cmd/dev vet     # go vet
go run ./cmd/dev test    # gotestsum
go run ./cmd/dev vuln    # govulncheck
go run ./cmd/dev check   # run agents.go rules
go run ./cmd/dev rules   # list rules
```

## Code lifecycle

All code changes must follow `Lifecycle()` in `agents.go`:

```text
spec → stub → red → implement → refactor
```

Write the executable spec first, add only the smallest compileable stub, observe the failure, implement minimally, then refactor while keeping the blueprint gate green.

## Executable specs

`internal/spec` contains a small typed spec harness. The harness has its own internal unit tests, while product specs in `internal/spec/*_test.go` run against the real implementation in `internal/app`.

Dependency direction:

```text
internal/spec imports internal/app
internal/app never imports internal/spec
```

## Use this blueprint

```sh
git clone https://github.com/immanuel-254/go-gideon.git my-project
cd my-project
go run ./cmd/dev init github.com/you/my-project
```

Then update `README.md`, `agents.go`, and `internal/` for the new project.

## Structure

```text
agents.md              # pointer for AI agents
agents.go              # executable rules
cmd/dev/               # Go task entrypoint
internal/rule/         # rule types and runner
internal/tooling/      # checks and tool installation
.github/workflows/     # CI running go run ./cmd/dev check
```
