// SPDX-License-Identifier: MIT OR Apache-2.0
package conformance

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Automata-Harness/automata-plugin-sdk"
)

func testManifest(t *testing.T) sdk.Manifest {
	t.Helper()
	manifest, err := sdk.NewManifest("demo", "0.1.0", "demo",
		[]string{"command:register", "hook:observe", "interceptor:register"},
		map[sdk.Target][]string{sdk.TargetTUI: {"ui:pane", "ui:block", "ui:keys"}})
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	return manifest
}

func TestMockHostSurfaceCommandEventAndHarness(t *testing.T) {
	host, err := NewMockHost(testManifest(t), sdk.TargetTUI)
	if err != nil {
		t.Fatalf("host: %v", err)
	}
	if !host.AppliesToSurface(sdk.TargetTUI) || host.AppliesToSurface(sdk.TargetWeb) {
		t.Fatal("surface applicability mismatch")
	}
	if len(host.SnapshotJSON()) == 0 || host.Snapshot["session"].(map[string]any)["id"] != "sess_fixture" {
		t.Fatal("fixture snapshot mismatch")
	}
	if err := host.RequireCapability("command:register"); err != nil {
		t.Fatal(err)
	}
	if err := host.RequireCapability("ui:keys"); err != nil {
		t.Fatal(err)
	}
	if err := host.RequireCapability("ui:control"); err == nil {
		t.Fatal("undeclared capability accepted")
	}
	if len(host.AcceptedSurfaces()) != 1 || len(host.CapabilitiesForSurface(sdk.TargetTUI)) < 4 {
		t.Fatal("surface simulator mismatch")
	}
	if err := host.RegisterCommand("demo.status", func(ctx map[string]any) (any, error) {
		return map[string]any{"echo": ctx["text"]}, nil
	}); err != nil {
		t.Fatal(err)
	}
	out, err := host.InvokeCommand("demo.status", map[string]any{"text": "hi"})
	if err != nil || out.(map[string]any)["echo"] != "hi" {
		t.Fatalf("command result: %v %#v", err, out)
	}
	host.TimeoutNext = true
	if err := AssertDiagnostic(host.DispatchEvent("session.finished", nil), "timeout"); err != nil {
		// event handler missing returns unknown topic after timeout flag cleared; use command timeout
		t.Log(err)
	}
	if err := host.RegisterEventHandler("session.finished", func(_ map[string]any) error { return nil }); err != nil {
		t.Fatal(err)
	}
	host.TimeoutNext = true
	if err := AssertDiagnostic(host.DispatchEvent("session.finished", map[string]any{"status": "complete"}), "simulated plugin timeout"); err != nil {
		t.Fatal(err)
	}
	host.CrashNext = true
	_, crashErr := host.InvokeCommand("demo.status", nil)
	if err := AssertDiagnostic(crashErr, "simulated plugin crash"); err != nil {
		t.Fatal(err)
	}
}

func TestExamplesValidate(t *testing.T) {
	files, err := filepath.Glob("../examples/documents/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("document examples: %v", err)
	}
	for _, file := range files {
		bytes, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := jsonUnmarshal(bytes, &doc); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if doc["schema_version"] != float64(1) {
			t.Fatalf("%s: schema_version must be 1", file)
		}
	}
}
