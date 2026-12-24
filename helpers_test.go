// SPDX-License-Identifier: MIT OR Apache-2.0
package sdk

import "testing"

func TestHelpersBuildValidatedContributions(t *testing.T) {
	manifest, err := NewManifest("demo", "0.1.0", "demo",
		[]string{"tool:register", "command:register", "hook:observe", "interceptor:register"},
		map[Target][]string{TargetTUI: {"ui:pane", "ui:block", "ui:keys"}})
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	command, err := NewCommand(manifest, "demo.status", "Demo status", []string{"palette", "slash"}, []string{"tui"})
	if err != nil {
		t.Fatalf("command: %v", err)
	}
	if !command.Palette {
		t.Fatal("command palette default")
	}
	if _, err := NewEventSubscription(manifest, "session.finished", map[string]string{"status": "complete"}, "ordered"); err != nil {
		t.Fatalf("subscription: %v", err)
	}
	if _, err := NewInterceptor(manifest, InterceptorDeclaration{ID: "demo.naming", Point: "session_naming"}); err != nil {
		t.Fatalf("interceptor: %v", err)
	}
	automation, err := NewAutomation("demo-review", "Demo review", AutomationTrigger{Type: "manual"}, AutomationAction{Type: "prompt", Text: "review"})
	if err != nil || !automation.Enabled {
		t.Fatalf("automation: %v %#v", err, automation)
	}
	document := NewDocument(NewNode("root", "stack", "", "", "", NewNode("demo.button", "button", "Run", "Run", "new_session")))
	if document["schema_version"] != 1 {
		t.Fatalf("document: %#v", document)
	}
	if _, err := NewManifest("bad", "0.1.0", "bad", []string{"unknown:cap"}, nil); err == nil {
		t.Fatal("unknown runtime capability accepted")
	}
}
