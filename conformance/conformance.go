// SPDX-License-Identifier: MIT OR Apache-2.0
// Package conformance provides a small deterministic mock host and assertion
// helpers for plugin authors testing manifests, commands, events and automations.
package conformance

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/Automata-Harness/automata-plugin-sdk"
)

// ErrSimulatedTimeout is returned by the mock host timeout harness.
var ErrSimulatedTimeout = errors.New("simulated plugin timeout")

// ErrSimulatedCrash is returned by the mock host crash harness.
var ErrSimulatedCrash = errors.New("simulated plugin crash")

// Call records one mock host interaction.
type Call struct {
	Kind string
	Name string
}

// MockHost is a deterministic fixture host for plugin conformance tests.
type MockHost struct {
	Manifest      sdk.Manifest
	Surface       sdk.Target
	Snapshot      map[string]any
	TimeoutNext   bool
	CrashNext     bool
	Commands      map[string]func(map[string]any) (any, error)
	EventHandlers map[string]func(map[string]any) error
	Calls         []Call
	mu            sync.Mutex
}

// NewMockHost validates a v2 manifest and constructs a fixture host.
func NewMockHost(manifest sdk.Manifest, surface sdk.Target) (*MockHost, error) {
	if err := sdk.ValidateManifest(manifest); err != nil {
		return nil, err
	}
	if _, ok := sdk.ParseTarget(string(surface)); !ok {
		return nil, fmt.Errorf("unknown surface %q", surface)
	}
	return &MockHost{
		Manifest:      manifest,
		Surface:       surface,
		Snapshot:      FixtureSnapshot(),
		Commands:      map[string]func(map[string]any) (any, error){},
		EventHandlers: map[string]func(map[string]any) error{},
	}, nil
}

// FixtureSnapshot returns the deterministic snapshot used by surface tests.
func FixtureSnapshot() map[string]any {
	return map[string]any{
		"epoch":    1,
		"revision": 1,
		"status":   "complete",
		"session": map[string]any{
			"id": "sess_fixture", "title": "Fixture session", "status": "complete",
		},
		"open_sessions": []map[string]any{
			{"id": "sess_fixture", "title": "Fixture session", "active": true, "status": "complete"},
		},
		"sessions": []map[string]any{
			{"id": "sess_fixture", "title": "Fixture session", "active": true},
		},
		"transcript": []map[string]any{},
	}
}

// SnapshotJSON renders the fixture snapshot as JSON bytes.
func (h *MockHost) SnapshotJSON() []byte {
	bytes, _ := json.Marshal(h.Snapshot)
	return bytes
}

// AppliesToSurface reports whether the manifest contributes UI to the surface.
func (h *MockHost) AppliesToSurface(target sdk.Target) bool {
	return sdk.ContainsTarget(sdk.UITargetsFor(h.Manifest), target)
}

// CapabilitiesForSurface lists the runtime plus UI capabilities a surface grants.
func (h *MockHost) CapabilitiesForSurface(target sdk.Target) []string {
	caps := append([]string{}, sdk.RuntimeCapabilitiesFor(h.Manifest)...)
	return append(caps, sdk.UICapabilitiesFor(h.Manifest, target)...)
}

// AllBundledSurfaces simulates every supported surface and reports which
// surfaces accept the manifest.
func (h *MockHost) AcceptedSurfaces() []sdk.Target {
	var accepted []sdk.Target
	if h.AppliesToSurface(h.Surface) {
		accepted = append(accepted, h.Surface)
	}
	return accepted
}

// RequireCapability asserts that the manifest grants one capability.
func (h *MockHost) RequireCapability(capability string) error {
	if !sdk.IsRuntimeCapability(capability) && !sdk.IsUICapability(capability) {
		return fmt.Errorf("unknown capability %q", capability)
	}
	if !sdk.SurfaceAllows(h.Manifest, h.Surface, capability) {
		return fmt.Errorf("manifest %q lacks capability %q on surface %s", h.Manifest.Name, capability, h.Surface)
	}
	return nil
}

func (h *MockHost) record(kind, name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.Calls = append(h.Calls, Call{Kind: kind, Name: name})
}

// RegisterCommand registers one command handler in the mock host.
func (h *MockHost) RegisterCommand(id string, handler func(map[string]any) (any, error)) error {
	if !sdk.ManifestAllows(h.Manifest, "command:register") {
		return fmt.Errorf("command:register capability is required")
	}
	if handler == nil {
		return fmt.Errorf("command %q needs a handler", id)
	}
	h.Commands[id] = handler
	return nil
}

// InvokeCommand runs one registered command through the timeout/crash harness.
func (h *MockHost) InvokeCommand(id string, context map[string]any) (any, error) {
	h.record("command", id)
	if h.TimeoutNext {
		h.TimeoutNext = false
		return nil, ErrSimulatedTimeout
	}
	if h.CrashNext {
		h.CrashNext = false
		return nil, ErrSimulatedCrash
	}
	handler, ok := h.Commands[id]
	if !ok {
		return nil, fmt.Errorf("unknown command %q", id)
	}
	return handler(context)
}

// RegisterEventHandler registers one event topic handler.
func (h *MockHost) RegisterEventHandler(topic string, handler func(map[string]any) error) error {
	if !sdk.ManifestAllows(h.Manifest, "hook:observe") {
		return fmt.Errorf("hook:observe capability is required")
	}
	if !sdk.ContainsString(sdk.AutomationEventTopics, topic) {
		return fmt.Errorf("unknown event topic %q", topic)
	}
	if handler == nil {
		return fmt.Errorf("event %q needs a handler", topic)
	}
	h.EventHandlers[topic] = handler
	return nil
}

// DispatchEvent delivers an event through the mock host.
func (h *MockHost) DispatchEvent(topic string, payload map[string]any) error {
	h.record("event", topic)
	if h.TimeoutNext {
		h.TimeoutNext = false
		return ErrSimulatedTimeout
	}
	if h.CrashNext {
		h.CrashNext = false
		return ErrSimulatedCrash
	}
	handler, ok := h.EventHandlers[topic]
	if !ok {
		return fmt.Errorf("no handler for event %q", topic)
	}
	return handler(payload)
}

// AssertDiagnostic asserts that an error contains a substring.
func AssertDiagnostic(err error, substring string) error {
	if err == nil {
		return fmt.Errorf("expected diagnostic containing %q, got nil", substring)
	}
	if sdk.DiagnosticString(err) == "" || !contains(sdk.DiagnosticString(err), substring) {
		return fmt.Errorf("diagnostic %q does not contain %q", err.Error(), substring)
	}
	return nil
}

func contains(haystack, needle string) bool {
	if needle == "" {
		return true
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
