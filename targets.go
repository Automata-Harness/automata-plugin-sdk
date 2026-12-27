package sdk

import (
	"fmt"
	"strings"
)

// Target is one UI surface a plugin may declare in plugin.toml.
type Target string

const (
	TargetTUI Target = "tui"
	TargetWeb Target = "web"
	TargetGUI Target = "gui"
)

// Manifest schema versions understood by the Rust host and this SDK.
const (
	ManifestVersionLegacy  = 1
	ManifestVersionCurrent = 2
)

// RuntimeCapabilities is the closed runtime capability set.
var RuntimeCapabilities = []string{
	"tool:register",
	"command:register",
	"hook:observe",
	"automation:register",
	"storage:use",
	"interceptor:register",
}

// UICapabilities is the closed per-surface UI contribution capability set.
var UICapabilities = []string{
	"ui:pane",
	"ui:block",
	"ui:theme",
	"ui:control",
	"ui:keys",
}

// RuntimeContribution is the surface-independent runtime part of a manifest.
type RuntimeContribution struct {
	Capabilities []string `json:"capabilities"`
}

// UIContribution is one surface's UI contribution part of a manifest.
type UIContribution struct {
	Capabilities []string `json:"capabilities"`
}

// Manifest is the SDK-side validation shape for plugin.toml.
type Manifest struct {
	ManifestVersion int                       `json:"manifest_version,omitempty"`
	Name            string                    `json:"name"`
	Version         string                    `json:"version"`
	Description     string                    `json:"description,omitempty"`
	Entry           string                    `json:"entry"`
	Capabilities    []string                  `json:"capabilities,omitempty"`
	Targets         []string                  `json:"targets,omitempty"`
	Runtime         *RuntimeContribution      `json:"runtime,omitempty"`
	UI              map[Target]UIContribution `json:"ui,omitempty"`
	Publisher       string                    `json:"publisher,omitempty"`
	Signature       string                    `json:"signature,omitempty"`
	Env             []string                  `json:"env,omitempty"`
	RequireSandbox  bool                      `json:"require_sandbox,omitempty"`
}

// AllTargets is the full closed target set.
func AllTargets() []Target {
	return []Target{TargetTUI, TargetWeb, TargetGUI}
}

// ParseTarget parses a closed target spelling.
func ParseTarget(value string) (Target, bool) {
	switch value {
	case "tui":
		return TargetTUI, true
	case "web":
		return TargetWeb, true
	case "gui":
		return TargetGUI, true
	default:
		return "", false
	}
}

// IsRuntimeCapability reports whether a capability belongs to the runtime part.
func IsRuntimeCapability(capability string) bool {
	return contains(RuntimeCapabilities, capability)
}

// IsUICapability reports whether a capability belongs to UI contributions.
func IsUICapability(capability string) bool {
	return contains(UICapabilities, capability)
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func validateCapabilities(capabilities []string, path string, runtime bool) error {
	seen := map[string]bool{}
	for _, capability := range capabilities {
		if capability == "" || strings.ContainsAny(capability, "\x00\r\n\t") {
			return fmt.Errorf("%s contains an empty or control-character capability", path)
		}
		if seen[capability] {
			return fmt.Errorf("%s duplicates capability %q", path, capability)
		}
		seen[capability] = true
		switch {
		case runtime && !IsRuntimeCapability(capability):
			return fmt.Errorf("%s contains unknown runtime capability %q", path, capability)
		case !runtime && !IsUICapability(capability):
			return fmt.Errorf("%s contains unknown ui capability %q", path, capability)
		case !IsRuntimeCapability(capability) && !IsUICapability(capability):
			return fmt.Errorf("%s contains unknown capability %q", path, capability)
		}
	}
	return nil
}

func validateTargets(targets []string) error {
	if len(targets) == 0 {
		return fmt.Errorf("targets must name at least one of tui, web, gui")
	}
	seen := map[Target]bool{}
	for _, raw := range targets {
		target, ok := ParseTarget(raw)
		if !ok {
			return fmt.Errorf("unknown plugin target %q", raw)
		}
		if seen[target] {
			return fmt.Errorf("duplicate plugin target %q", raw)
		}
		seen[target] = true
	}
	return nil
}

func validatePublisherFields(manifest Manifest) error {
	if manifest.Publisher == "" && manifest.Signature == "" {
		// unsigned plugin: allowed unless an operator trust policy says otherwise
	} else if manifest.Publisher == "" || manifest.Signature == "" {
		return fmt.Errorf("publisher and signature must be declared together")
	} else {
		if strings.TrimSpace(manifest.Publisher) == "" || strings.ContainsAny(manifest.Publisher, "\x00\r\n\t") {
			return fmt.Errorf("publisher must be a non-empty name without control characters")
		}
		if len(manifest.Signature) != 128 {
			return fmt.Errorf("signature must be 128 hex characters for Ed25519")
		}
		for _, char := range manifest.Signature {
			if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') || (char >= 'A' && char <= 'F')) {
				return fmt.Errorf("signature must be 128 hex characters for Ed25519")
			}
		}
	}
	if len(manifest.Env) > 16 {
		return fmt.Errorf("env may list at most 16 host variable names")
	}
	seen := map[string]bool{}
	for _, name := range manifest.Env {
		if len(name) == 0 || len(name) > 64 || seen[name] {
			return fmt.Errorf("env entries must be unique uppercase ASCII variable names: %q", name)
		}
		for _, char := range name {
			if !((char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '_') {
				return fmt.Errorf("env entries must be unique uppercase ASCII variable names: %q", name)
			}
		}
		seen[name] = true
	}
	return nil
}

// ValidateManifest validates legacy and versioned manifests atomically.
func ValidateManifest(manifest Manifest) error {
	if err := validatePublisherFields(manifest); err != nil {
		return err
	}
	version := manifest.ManifestVersion
	if version == 0 {
		version = ManifestVersionLegacy
	}
	if version != ManifestVersionLegacy && version != ManifestVersionCurrent {
		return fmt.Errorf("unsupported manifest_version %d; expected 1 or 2", version)
	}
	if strings.TrimSpace(manifest.Name) == "" || strings.TrimSpace(manifest.Entry) == "" {
		return fmt.Errorf("name and entry are required")
	}
	if version == ManifestVersionLegacy {
		if manifest.Runtime != nil || len(manifest.UI) > 0 {
			return fmt.Errorf("manifest_version 1 cannot declare runtime or ui parts; use manifest_version = 2")
		}
		if len(manifest.Targets) > 0 {
			if err := validateTargets(manifest.Targets); err != nil {
				return err
			}
		}
		legacy := append([]string{}, RuntimeCapabilities...)
		legacy = append(legacy, UICapabilities...)
		seen := map[string]bool{}
		for _, capability := range manifest.Capabilities {
			if capability == "" || strings.ContainsAny(capability, "\x00\r\n\t") {
				return fmt.Errorf("capabilities contains an empty or control-character capability")
			}
			if seen[capability] {
				return fmt.Errorf("capabilities duplicates capability %q", capability)
			}
			seen[capability] = true
			if !contains(legacy, capability) {
				return fmt.Errorf("capabilities contains unknown capability %q", capability)
			}
		}
		return nil
	}
	if len(manifest.Capabilities) > 0 {
		return fmt.Errorf("manifest_version 2 cannot combine legacy capabilities with runtime/ui parts")
	}
	if len(manifest.Targets) > 0 {
		return fmt.Errorf("manifest_version 2 declares UI surfaces under ui.<surface>, not legacy targets")
	}
	if manifest.Runtime == nil && len(manifest.UI) == 0 {
		return fmt.Errorf("manifest_version 2 requires a runtime or ui contribution")
	}
	if manifest.Runtime != nil {
		if len(manifest.Runtime.Capabilities) == 0 {
			return fmt.Errorf("runtime.capabilities must not be empty")
		}
		if err := validateCapabilities(manifest.Runtime.Capabilities, "runtime.capabilities", true); err != nil {
			return err
		}
	}
	if manifest.UI != nil {
		if len(manifest.UI) == 0 {
			return fmt.Errorf("ui must declare at least one tui, web or gui surface")
		}
		for target, contribution := range manifest.UI {
			if _, ok := ParseTarget(string(target)); !ok {
				return fmt.Errorf("unknown UI surface %q", target)
			}
			path := fmt.Sprintf("ui.%s.capabilities", target)
			if len(contribution.Capabilities) == 0 {
				return fmt.Errorf("%s must not be empty", path)
			}
			if err := validateCapabilities(contribution.Capabilities, path, false); err != nil {
				return err
			}
		}
	}
	return nil
}

// RuntimeCapabilitiesFor returns runtime capabilities for a manifest.
func RuntimeCapabilitiesFor(manifest Manifest) []string {
	if manifest.ManifestVersion == ManifestVersionCurrent {
		if manifest.Runtime == nil {
			return nil
		}
		return append([]string{}, manifest.Runtime.Capabilities...)
	}
	var capabilities []string
	for _, capability := range manifest.Capabilities {
		if IsRuntimeCapability(capability) {
			capabilities = append(capabilities, capability)
		}
	}
	return capabilities
}

// UITargetsFor returns declared UI surfaces in canonical order.
func UITargetsFor(manifest Manifest) []Target {
	if manifest.ManifestVersion == ManifestVersionCurrent {
		var targets []Target
		for _, target := range AllTargets() {
			if _, ok := manifest.UI[target]; ok {
				targets = append(targets, target)
			}
		}
		return targets
	}
	if len(manifest.Targets) == 0 {
		return AllTargets()
	}
	var targets []Target
	for _, raw := range manifest.Targets {
		target, ok := ParseTarget(raw)
		if ok {
			targets = append(targets, target)
		}
	}
	return targets
}

// UICapabilitiesFor returns UI capabilities granted to one surface.
func UICapabilitiesFor(manifest Manifest, surface Target) []string {
	if manifest.ManifestVersion == ManifestVersionCurrent {
		contribution, ok := manifest.UI[surface]
		if !ok {
			return nil
		}
		return append([]string{}, contribution.Capabilities...)
	}
	for _, target := range UITargetsFor(manifest) {
		if target == surface {
			var capabilities []string
			for _, capability := range manifest.Capabilities {
				if IsUICapability(capability) {
					capabilities = append(capabilities, capability)
				}
			}
			return capabilities
		}
	}
	return nil
}

// DeclaredCapabilities returns unique capabilities across runtime and UI parts.
func DeclaredCapabilities(manifest Manifest) []string {
	if manifest.ManifestVersion != ManifestVersionCurrent {
		return append([]string{}, manifest.Capabilities...)
	}
	capabilities := RuntimeCapabilitiesFor(manifest)
	for _, target := range UITargetsFor(manifest) {
		for _, capability := range UICapabilitiesFor(manifest, target) {
			if !contains(capabilities, capability) {
				capabilities = append(capabilities, capability)
			}
		}
	}
	return capabilities
}
