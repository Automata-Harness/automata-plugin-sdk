// SPDX-License-Identifier: MIT OR Apache-2.0
package sdk

// SchemaVersions is the versioned schema matrix shared with the Rust host.
// Regenerated contract constants are checked by schema_test.go; the Rust host
// exports the same closed sets from automata-plugins schema::plugin_schema_json.
type SchemaVersions struct {
	ManifestLegacy  int    `json:"manifest_legacy"`
	ManifestCurrent int    `json:"manifest_current"`
	UIDocument      int    `json:"ui_document"`
	Automation      int    `json:"automation"`
	PluginProtocol  string `json:"plugin_protocol"`
}

// CurrentSchemaVersions returns the versioned schema matrix.
func CurrentSchemaVersions() SchemaVersions {
	return SchemaVersions{
		ManifestLegacy:  ManifestVersionLegacy,
		ManifestCurrent: ManifestVersionCurrent,
		UIDocument:      UIDocumentSchemaVersion,
		Automation:      AutomationSchemaVersion,
		PluginProtocol:  "jsonrpc-lines-v1",
	}
}

// UIDocumentSchemaVersion is the declarative UI document schema version.
const UIDocumentSchemaVersion = 1

// SignatureProtocol is the canonical plugin manifest signature payload tag.
const SignatureProtocol = "automata-plugin-signature-v1"
