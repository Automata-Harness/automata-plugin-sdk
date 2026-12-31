// SPDX-License-Identifier: MIT OR Apache-2.0
package sdk

import (
	"fmt"
	"regexp"
	"strings"
)

// CommandContexts is the closed command context vocabulary.
var CommandContexts = []string{"global", "conversation", "palette", "slash"}

// EventTopics is the closed event topic catalog.
var EventTopics = []string{
	"session.created",
	"session.started",
	"session.finished",
	"turn.started",
	"turn.finished",
	"message.appended",
	"tool.called",
	"tool.completed",
	"permission.requested",
	"plugin.action",
	"command.invoked",
	"automation.triggered",
}

var safeNamePattern = regexp.MustCompile(`^[a-z0-9._-]{1,64}$`)

// Command is one plugin command contribution.
type Command struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Contexts    []string `json:"contexts"`
	Surfaces    []string `json:"surfaces"`
	Palette     bool     `json:"palette"`
	Slash       string   `json:"slash,omitempty"`
	Keys        []string `json:"keys,omitempty"`
}

// EventSubscription is one typed plugin event subscription.
type EventSubscription struct {
	Topic    string            `json:"topic"`
	Filters  map[string]string `json:"filters,omitempty"`
	Delivery string            `json:"delivery,omitempty"`
}

// ValidateCommand validates one command against the manifest's UI surfaces.
func ValidateCommand(manifest Manifest, command Command) error {
	if !manifestRuntimeAllows(manifest, "command:register") {
		return fmt.Errorf("command:register capability is required")
	}
	if !safeNamePattern.MatchString(command.ID) {
		return fmt.Errorf("invalid command id %q", command.ID)
	}
	if strings.TrimSpace(command.Title) == "" {
		return fmt.Errorf("command %q requires a non-empty title", command.ID)
	}
	if len(command.Contexts) == 0 {
		return fmt.Errorf("command %q requires at least one context", command.ID)
	}
	seenContexts := map[string]bool{}
	for _, context := range command.Contexts {
		if !contains(CommandContexts, context) {
			return fmt.Errorf("command %q has unknown context %q", command.ID, context)
		}
		if seenContexts[context] {
			return fmt.Errorf("command %q duplicates context %q", command.ID, context)
		}
		seenContexts[context] = true
	}
	if len(command.Surfaces) == 0 {
		return fmt.Errorf("command %q requires at least one surface", command.ID)
	}
	declared := map[Target]bool{}
	for _, target := range UITargetsFor(manifest) {
		declared[target] = true
	}
	seenSurfaces := map[string]bool{}
	for _, raw := range command.Surfaces {
		target, ok := ParseTarget(raw)
		if !ok || !declared[target] {
			return fmt.Errorf("command %q names undeclared surface %q", command.ID, raw)
		}
		if seenSurfaces[raw] {
			return fmt.Errorf("command %q duplicates surface %q", command.ID, raw)
		}
		seenSurfaces[raw] = true
	}
	if command.Slash != "" {
		name, ok := strings.CutPrefix(command.Slash, "/")
		if !ok || name == "" || len(name) > 32 || !safeNamePattern.MatchString(name) {
			return fmt.Errorf("command %q has invalid slash spelling %q", command.ID, command.Slash)
		}
	}
	seenKeys := map[string]bool{}
	for _, key := range command.Keys {
		if strings.TrimSpace(key) == "" || len(key) > 64 {
			return fmt.Errorf("command %q has an invalid key", command.ID)
		}
		if seenKeys[key] {
			return fmt.Errorf("command %q duplicates key %q", command.ID, key)
		}
		seenKeys[key] = true
	}
	return nil
}

// ValidateEventSubscription validates one typed event subscription.
func ValidateEventSubscription(manifest Manifest, subscription EventSubscription) error {
	if !manifestRuntimeAllows(manifest, "hook:observe") {
		return fmt.Errorf("hook:observe capability is required")
	}
	if !contains(EventTopics, subscription.Topic) {
		return fmt.Errorf("unknown event topic %q", subscription.Topic)
	}
	if len(subscription.Filters) > 16 {
		return fmt.Errorf("event subscription %q has more than 16 filters", subscription.Topic)
	}
	for field, expected := range subscription.Filters {
		if field == "" || len(field) > 64 || !safeNamePattern.MatchString(field) {
			return fmt.Errorf("event subscription %q has invalid filter field %q", subscription.Topic, field)
		}
		if len(expected) > 256 || strings.ContainsAny(expected, "\x00\r\n\t") {
			return fmt.Errorf("event subscription %q filter %q has invalid value", subscription.Topic, field)
		}
	}
	switch subscription.Delivery {
	case "", "ordered", "best_effort":
	default:
		return fmt.Errorf("unknown event delivery %q", subscription.Delivery)
	}
	return nil
}

func manifestRuntimeAllows(manifest Manifest, capability string) bool {
	if manifest.ManifestVersion == ManifestVersionCurrent {
		return manifest.Runtime != nil && contains(manifest.Runtime.Capabilities, capability)
	}
	return contains(manifest.Capabilities, capability)
}
