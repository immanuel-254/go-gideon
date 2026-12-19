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

func TestLifecycleOrder(t *testing.T) {
	got := blueprint.Lifecycle()
	want := []string{"spec", "stub", "red", "implement", "refactor"}
	if len(got) != len(want) {
		t.Fatalf("got %d lifecycle phases, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Name != want[i] {
			t.Fatalf("lifecycle phase %d = %q, want %q", i, got[i].Name, want[i])
		}
		if got[i].Instruction == "" {
			t.Fatalf("lifecycle phase %q has empty instruction", got[i].Name)
		}
	}
}
