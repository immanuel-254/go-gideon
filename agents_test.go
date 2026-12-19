package blueprint_test

import (
	"testing"

	blueprint "github.com/immanuel-254/go-gideon"
	"github.com/immanuel-254/go-gideon/internal/tooling"
)

func TestRulesAreRegistered(t *testing.T) {
	if err := tooling.DefaultRegistry().Validate(blueprint.Rules()); err != nil {
		t.Fatal(err)
	}
}
