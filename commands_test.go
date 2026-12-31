// SPDX-License-Identifier: MIT OR Apache-2.0
package sdk

import "testing"

func TestCommandAndEventSubscriptionValidation(t *testing.T) {
	manifest := Manifest{
		ManifestVersion: ManifestVersionCurrent,
		Name:            "demo",
		Version:         "0.1.0",
		Entry:           "demo",
		Runtime: &RuntimeContribution{
			Capabilities: []string{"command:register", "hook:observe"},
		},
		UI: map[Target]UIContribution{
			TargetTUI: {Capabilities: []string{"ui:pane"}},
		},
	}
	command := Command{
		ID:          "demo.status",
		Title:       "Demo status",
		Description: "Show status",
		Contexts:    []string{"global", "palette"},
		Surfaces:    []string{"tui"},
		Palette:     true,
		Slash:       "/status",
		Keys:        []string{"alt+s"},
	}
	if err := ValidateCommand(manifest, command); err != nil {
		t.Fatalf("valid command refused: %v", err)
	}
	subscription := EventSubscription{
		Topic:    "session.finished",
		Filters:  map[string]string{"status": "complete"},
		Delivery: "ordered",
	}
	if err := ValidateEventSubscription(manifest, subscription); err != nil {
		t.Fatalf("valid subscription refused: %v", err)
	}
	badCommand := command
	badCommand.Surfaces = []string{"web"}
	if err := ValidateCommand(manifest, badCommand); err == nil {
		t.Fatal("undeclared command surface accepted")
	}
	badCommand = command
	badCommand.Contexts = []string{"unknown"}
	if err := ValidateCommand(manifest, badCommand); err == nil {
		t.Fatal("unknown command context accepted")
	}
	badCommand = command
	badCommand.Slash = "status"
	if err := ValidateCommand(manifest, badCommand); err == nil {
		t.Fatal("malformed slash accepted")
	}
	badSubscription := subscription
	badSubscription.Topic = "unknown.topic"
	if err := ValidateEventSubscription(manifest, badSubscription); err == nil {
		t.Fatal("unknown event topic accepted")
	}
	noHook := manifest
	noHook.Runtime = &RuntimeContribution{Capabilities: []string{"command:register"}}
	if err := ValidateEventSubscription(noHook, subscription); err == nil {
		t.Fatal("missing hook:observe accepted")
	}
}
