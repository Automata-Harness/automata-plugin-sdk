// SPDX-License-Identifier: MIT OR Apache-2.0
package sdk

import "fmt"

// NewManifest builds and validates a version-2 manifest from capability lists.
func NewManifest(name, version, entry string, runtimeCaps []string, ui map[Target][]string) (Manifest, error) {
	parts := make(map[Target]UIContribution, len(ui))
	for target, caps := range ui {
		parts[target] = UIContribution{Capabilities: append([]string{}, caps...)}
	}
	manifest := Manifest{
		ManifestVersion: ManifestVersionCurrent,
		Name:            name,
		Version:         version,
		Entry:           entry,
		Runtime:         &RuntimeContribution{Capabilities: append([]string{}, runtimeCaps...)},
		UI:              parts,
	}
	if err := ValidateManifest(manifest); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

// NewNode builds one declarative UI document node map.
func NewNode(id, kind, title, text, action string, children ...map[string]any) map[string]any {
	node := map[string]any{"id": id, "kind": kind}
	if title != "" {
		node["title"] = title
	}
	if text != "" {
		node["text"] = text
	}
	if action != "" {
		node["action"] = action
	}
	if len(children) > 0 {
		node["children"] = children
	}
	return node
}

// NewDocument wraps a root node in a schema-version-1 UI document map.
func NewDocument(root map[string]any) map[string]any {
	return map[string]any{"schema_version": 1, "root": root}
}

// NewBinding builds one safe snapshot binding map.
func NewBinding(source, field, format string) map[string]any {
	binding := map[string]any{"source": source}
	if field != "" {
		binding["field"] = field
	}
	if format != "" {
		binding["format"] = format
	}
	return binding
}

// NewCommand builds a validated command declaration.
func NewCommand(manifest Manifest, id, title string, contexts, surfaces []string) (Command, error) {
	command := Command{
		ID:       id,
		Title:    title,
		Contexts: contexts,
		Surfaces: surfaces,
		Palette:  true,
	}
	if err := ValidateCommand(manifest, command); err != nil {
		return Command{}, err
	}
	return command, nil
}

// NewEventSubscription builds a validated event subscription.
func NewEventSubscription(manifest Manifest, topic string, filters map[string]string, delivery string) (EventSubscription, error) {
	subscription := EventSubscription{Topic: topic, Filters: filters, Delivery: delivery}
	if err := ValidateEventSubscription(manifest, subscription); err != nil {
		return EventSubscription{}, err
	}
	return subscription, nil
}

// NewAutomation builds and validates a schema-v1 durable automation.
func NewAutomation(id, name string, trigger AutomationTrigger, action AutomationAction) (Automation, error) {
	automation := Automation{ID: id, Name: name, Enabled: true, Trigger: trigger, Action: action}
	if err := ValidateAutomation(automation); err != nil {
		return Automation{}, err
	}
	return automation, nil
}

// DiagnosticString renders an error for negative-fixture assertions.
func DiagnosticString(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprint(err)
}

// NewInterceptor builds and validates an interceptor declaration.
func NewInterceptor(manifest Manifest, declaration InterceptorDeclaration) (InterceptorDeclaration, error) {
	if err := ValidateInterceptor(manifest, declaration); err != nil {
		return InterceptorDeclaration{}, err
	}
	return declaration, nil
}

// ContainsTarget reports whether targets contains one target.
func ContainsTarget(targets []Target, wanted Target) bool {
	for _, target := range targets {
		if target == wanted {
			return true
		}
	}
	return false
}

// ContainsString reports whether values contains wanted.
func ContainsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

// ManifestAllows reports whether a manifest grants a runtime or UI capability
// on any declared surface.
func ManifestAllows(manifest Manifest, capability string) bool {
	if IsRuntimeCapability(capability) {
		return manifestRuntimeAllows(manifest, capability)
	}
	for _, surface := range UITargetsFor(manifest) {
		if SurfaceAllows(manifest, surface, capability) {
			return true
		}
	}
	return false
}

// SurfaceAllows reports whether one surface grants a runtime or UI capability.
func SurfaceAllows(manifest Manifest, surface Target, capability string) bool {
	if IsRuntimeCapability(capability) {
		return manifestRuntimeAllows(manifest, capability)
	}
	return ContainsString(UICapabilitiesFor(manifest, surface), capability)
}
