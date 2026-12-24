package sdk

import (
	"strings"
	"testing"
)

func TestManifestV2ValidationAndProjection(t *testing.T) {
	valid := Manifest{
		ManifestVersion: ManifestVersionCurrent,
		Name:            "multi",
		Version:         "0.1.0",
		Entry:           "multi",
		Runtime: &RuntimeContribution{
			Capabilities: []string{"tool:register", "hook:observe"},
		},
		UI: map[Target]UIContribution{
			TargetWeb: {Capabilities: []string{"ui:pane", "ui:control"}},
			TargetTUI: {Capabilities: []string{"ui:pane"}},
		},
	}
	if err := ValidateManifest(valid); err != nil {
		t.Fatalf("valid manifest refused: %v", err)
	}
	if got := RuntimeCapabilitiesFor(valid); len(got) != 2 || got[0] != "tool:register" {
		t.Fatalf("unexpected runtime capabilities: %v", got)
	}
	if got := UITargetsFor(valid); len(got) != 2 || got[0] != TargetTUI || got[1] != TargetWeb {
		t.Fatalf("unexpected UI targets: %v", got)
	}
	if got := UICapabilitiesFor(valid, TargetWeb); len(got) != 2 || got[1] != "ui:control" {
		t.Fatalf("unexpected web UI capabilities: %v", got)
	}
	if got := UICapabilitiesFor(valid, TargetGUI); len(got) != 0 {
		t.Fatalf("gui should have no contribution: %v", got)
	}
	if got := DeclaredCapabilities(valid); len(got) != 4 {
		t.Fatalf("unexpected declared capabilities: %v", got)
	}
	legacy := Manifest{
		Name:         "legacy",
		Version:      "0.1.0",
		Entry:        "legacy",
		Capabilities: []string{"ui:pane", "tool:register"},
		Targets:      []string{"tui", "web"},
	}
	if err := ValidateManifest(legacy); err != nil {
		t.Fatalf("legacy manifest refused: %v", err)
	}
	if got := UITargetsFor(legacy); len(got) != 2 {
		t.Fatalf("legacy targets: %v", got)
	}
	if got := UICapabilitiesFor(legacy, TargetWeb); len(got) != 1 || got[0] != "ui:pane" {
		t.Fatalf("legacy UI capabilities: %v", got)
	}
	if got := UICapabilitiesFor(legacy, TargetGUI); len(got) != 0 {
		t.Fatalf("legacy gui should be empty: %v", got)
	}
}

func TestManifestValidationRejectsInvalidPartsAtomically(t *testing.T) {
	base := Manifest{
		ManifestVersion: ManifestVersionCurrent,
		Name:            "bad",
		Version:         "0.1.0",
		Entry:           "bad",
	}
	cases := []struct {
		name     string
		manifest Manifest
	}{
		{"unsupported version", Manifest{ManifestVersion: 3, Name: "x", Entry: "x", Capabilities: []string{"ui:pane"}}},
		{"missing identity", Manifest{ManifestVersion: ManifestVersionCurrent}},
		{"v1 runtime part", Manifest{ManifestVersion: 1, Name: "x", Entry: "x", Runtime: &RuntimeContribution{Capabilities: []string{"tool:register"}}}},
		{"v1 unknown cap", Manifest{Name: "x", Entry: "x", Capabilities: []string{"tool:script"}}},
		{"v1 duplicate target", Manifest{Name: "x", Entry: "x", Targets: []string{"tui", "tui"}}},
		{"v1 unknown target", Manifest{Name: "x", Entry: "x", Targets: []string{"cli"}}},
		{"v2 legacy cap conflict", Manifest{ManifestVersion: ManifestVersionCurrent, Name: "x", Entry: "x", Capabilities: []string{"ui:pane"}, Runtime: &RuntimeContribution{Capabilities: []string{"tool:register"}}}},
		{"v2 legacy target conflict", Manifest{ManifestVersion: ManifestVersionCurrent, Name: "x", Entry: "x", Targets: []string{"tui"}, Runtime: &RuntimeContribution{Capabilities: []string{"tool:register"}}}},
		{"v2 no parts", base},
		{"v2 empty runtime", Manifest{ManifestVersion: ManifestVersionCurrent, Name: "x", Entry: "x", Runtime: &RuntimeContribution{Capabilities: []string{}}}},
		{"v2 unknown runtime", Manifest{ManifestVersion: ManifestVersionCurrent, Name: "x", Entry: "x", Runtime: &RuntimeContribution{Capabilities: []string{"tool:script"}}}},
		{"v2 duplicate runtime", Manifest{ManifestVersion: ManifestVersionCurrent, Name: "x", Entry: "x", Runtime: &RuntimeContribution{Capabilities: []string{"tool:register", "tool:register"}}}},
		{"v2 unknown surface", Manifest{ManifestVersion: ManifestVersionCurrent, Name: "x", Entry: "x", UI: map[Target]UIContribution{Target("cli"): {Capabilities: []string{"ui:pane"}}}}},
		{"v2 empty ui contribution", Manifest{ManifestVersion: ManifestVersionCurrent, Name: "x", Entry: "x", UI: map[Target]UIContribution{TargetWeb: {Capabilities: []string{}}}}},
		{"v2 unknown ui cap", Manifest{ManifestVersion: ManifestVersionCurrent, Name: "x", Entry: "x", UI: map[Target]UIContribution{TargetWeb: {Capabilities: []string{"ui:script"}}}}},
		{"v2 duplicate ui cap", Manifest{ManifestVersion: ManifestVersionCurrent, Name: "x", Entry: "x", UI: map[Target]UIContribution{TargetWeb: {Capabilities: []string{"ui:pane", "ui:pane"}}}}},
	}
	for _, tc := range cases {
		if err := ValidateManifest(tc.manifest); err == nil {
			t.Errorf("%s: invalid manifest accepted", tc.name)
		}
	}
}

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

func TestSignedManifestFieldsValidateAtomically(t *testing.T) {
	base := Manifest{
		ManifestVersion: ManifestVersionCurrent,
		Name:            "demo",
		Entry:           "demo",
		Runtime:         &RuntimeContribution{Capabilities: []string{"tool:register"}},
		Publisher:       "acme",
		Signature:       strings.Repeat("ab", 64),
		Env:             []string{"SAFE_FLAG"},
		RequireSandbox:  true,
	}
	if err := ValidateManifest(base); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*Manifest){
		"publisher only":    func(m *Manifest) { m.Signature = "" },
		"signature only":    func(m *Manifest) { m.Publisher = "" },
		"short signature":   func(m *Manifest) { m.Signature = "ab" },
		"non-hex signature": func(m *Manifest) { m.Signature = strings.Repeat("zz", 64) },
		"bad env lower":     func(m *Manifest) { m.Env = []string{"lower"} },
		"duplicate env":     func(m *Manifest) { m.Env = []string{"A", "A"} },
	} {
		manifest := base
		mutate(&manifest)
		if err := ValidateManifest(manifest); err == nil {
			t.Fatalf("%s should be refused", name)
		}
	}
}
