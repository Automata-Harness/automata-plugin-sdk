package sdk

import "testing"

func TestTargetsClosedSet(t *testing.T) {
	all := AllTargets()
	if len(all) != 3 {
		t.Fatalf("expected 3 targets, got %d", len(all))
	}
	for _, target := range all {
		got, ok := ParseTarget(string(target))
		if !ok || got != target {
			t.Fatalf("parse %q: %q, %v", target, got, ok)
		}
	}
	if _, ok := ParseTarget("cli"); ok {
		t.Fatal("cli must not be a plugin target")
	}
}
