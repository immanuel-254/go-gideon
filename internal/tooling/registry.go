package tooling

import "github.com/immanuel-254/go-gideon/internal/rule"

// DefaultRegistry returns all checks supported by this blueprint.
func DefaultRegistry() rule.Registry {
	return rule.Registry{
		"fs:no_build_files":    checkNoBuildFiles,
		"automation:go_only":   checkAutomationGoOnly,
		"spec:harness_tested":  checkSpecHarnessTested,
		"spec:isolation":       checkSpecIsolation,
		"lifecycle:spec_first": checkLifecycleSpecFirst,
		"fmt:check":            checkFmt,
		"lint:run":             Lint,
		"vet:run":              Vet,
		"test:run":             Test,
		"vuln:run":             Vuln,
	}
}
