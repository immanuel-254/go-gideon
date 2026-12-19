# Agents

Read `agents.go`. It is the executable source of truth for development and AI-agent rules.

Follow `Lifecycle()` in `agents.go`: spec → stub → red → implement → refactor.

Do not add Makefiles, Taskfiles, shell automation, VS Code settings, or gopls-specific configuration.

Run the blueprint gate with:

```sh
go run ./cmd/dev check
```
