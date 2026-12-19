// Package main provides the Go-only development task entrypoint.
package main

import (
	"context"
	"fmt"
	"os"

	blueprint "github.com/immanuel-254/go-gideon"
	"github.com/immanuel-254/go-gideon/internal/tooling"
)

func usage() {
	fmt.Fprintln(os.Stderr, `usage: go run ./cmd/dev <command>

commands:
  tools                 install pinned development tools
  fmt                   format Go code with gofumpt and goimports
  lint                  run golangci-lint
  vet                   run go vet
  test                  run tests with gotestsum
  vuln                  run govulncheck
  check                 run agents.go rules through tooling
  rules                 list agents.go rules
  init <module-path>    rename this blueprint module for a new project`)
}

func commandArgs() []string {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == os.Args[0] {
		args = args[1:]
	}
	return args
}

func main() {
	args := commandArgs()
	if len(args) < 1 {
		usage()
		os.Exit(2)
	}

	ctx := context.Background()
	var output string
	var err error

	switch args[0] {
	case "tools":
		err = tooling.EnsureTools(ctx)
	case "fmt":
		output, err = tooling.Fmt(ctx, true)
	case "lint":
		output, err = tooling.Lint(ctx)
	case "vet":
		output, err = tooling.Vet(ctx)
	case "test":
		output, err = tooling.Test(ctx)
	case "vuln":
		output, err = tooling.Vuln(ctx)
	case "check":
		err = tooling.Check(ctx, blueprint.Rules())
	case "rules":
		for _, rl := range blueprint.Rules() {
			fmt.Printf("%-24s %-12s %s\n", rl.ID, rl.Check, rl.Description)
		}
	case "init":
		if len(args) != 2 {
			usage()
			os.Exit(2)
		}
		output, err = tooling.InitModule(ctx, args[1])
	default:
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "dev:", err)
		os.Exit(1)
	}
	if output != "" {
		fmt.Println(output)
	}
}
