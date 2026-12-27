// SPDX-License-Identifier: MIT OR Apache-2.0
package sdk

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestVersionedSchemaMatrixAndSurfaceSimulator(t *testing.T) {
	versions := CurrentSchemaVersions()
	if versions.ManifestLegacy != 1 || versions.ManifestCurrent != 2 || versions.UIDocument != 1 || versions.Automation != 1 || versions.PluginProtocol != "jsonrpc-lines-v1" {
		t.Fatalf("schema matrix drifted: %#v", versions)
	}
	if len(RuntimeCapabilities) != 6 || len(UICapabilities) != 5 {
		t.Fatalf("capability catalogs drifted: %v / %v", RuntimeCapabilities, UICapabilities)
	}
	manifest, err := NewManifest("demo", "0.1.0", "demo", []string{"command:register"}, map[Target][]string{
		TargetTUI: {"ui:pane", "ui:keys"},
		TargetWeb: {"ui:block"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !SurfaceAllows(manifest, TargetTUI, "ui:keys") || SurfaceAllows(manifest, TargetWeb, "ui:keys") {
		t.Fatal("surface capability simulator mismatch")
	}
	if !ManifestAllows(manifest, "ui:pane") || ManifestAllows(manifest, "ui:control") {
		t.Fatal("manifest capability aggregation mismatch")
	}
	if !SurfaceAllows(manifest, TargetGUI, "command:register") {
		t.Fatal("runtime capabilities apply on every surface")
	}
}

func TestCommittedSchemaFixtureMatchesCatalogs(t *testing.T) {
	data, err := os.ReadFile("schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		ManifestLegacy      int      `json:"manifest_legacy"`
		ManifestCurrent     int      `json:"manifest_current"`
		UIDocument          int      `json:"ui_document"`
		Automation          int      `json:"automation"`
		PluginProtocol      string   `json:"plugin_protocol"`
		SignatureProtocol   string   `json:"signature_protocol"`
		Targets             []string `json:"targets"`
		RuntimeCapabilities []string `json:"runtime_capabilities"`
		UICapabilities      []string `json:"ui_capabilities"`
		EventTopics         []string `json:"event_topics"`
		CommandContexts     []string `json:"command_contexts"`
		InterceptionPoints  []string `json:"interception_points"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	versions := CurrentSchemaVersions()
	if fixture.ManifestLegacy != versions.ManifestLegacy || fixture.ManifestCurrent != versions.ManifestCurrent ||
		fixture.UIDocument != versions.UIDocument || fixture.Automation != versions.Automation ||
		fixture.PluginProtocol != versions.PluginProtocol {
		t.Fatalf("schema.json versions drifted: %#v", fixture)
	}
	if fixture.SignatureProtocol != SignatureProtocol {
		t.Fatalf("signature protocol drifted: %q", fixture.SignatureProtocol)
	}
	if strings.Join(fixture.RuntimeCapabilities, ",") != strings.Join(RuntimeCapabilities, ",") {
		t.Fatalf("runtime capabilities drifted: %v", fixture.RuntimeCapabilities)
	}
	if strings.Join(fixture.UICapabilities, ",") != strings.Join(UICapabilities, ",") {
		t.Fatalf("ui capabilities drifted: %v", fixture.UICapabilities)
	}
	if strings.Join(fixture.EventTopics, ",") != strings.Join(AutomationEventTopics, ",") {
		t.Fatalf("event topics drifted: %v", fixture.EventTopics)
	}
	if len(fixture.Targets) != 3 || len(fixture.CommandContexts) != 4 || len(fixture.InterceptionPoints) != 4 {
		t.Fatalf("closed catalogs drifted: %#v", fixture)
	}
}
