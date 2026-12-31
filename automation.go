// SPDX-License-Identifier: MIT OR Apache-2.0
package sdk

import (
	"fmt"
	"strings"
)

// AutomationSchemaVersion is the durable automation schema version.
const AutomationSchemaVersion = 1

// AutomationEventTopics is the closed event catalog available to automation triggers.
var AutomationEventTopics = []string{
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

// AutomationZones is the closed timezone catalog for cron triggers.
var AutomationZones = []string{
	"UTC",
	"Etc/UTC",
	"Europe/Berlin",
	"Europe/Paris",
	"America/New_York",
	"Asia/Tokyo",
}

// AutomationTrigger is one trigger definition.
type AutomationTrigger struct {
	Type       string            `json:"type"`
	Expression string            `json:"expression,omitempty"`
	Timezone   string            `json:"timezone,omitempty"`
	Seconds    uint64            `json:"seconds,omitempty"`
	Topic      string            `json:"topic,omitempty"`
	Filters    map[string]string `json:"filters,omitempty"`
}

// AutomationAction is one typed action definition.
type AutomationAction struct {
	Type    string         `json:"type"`
	ID      string         `json:"id,omitempty"`
	Text    string         `json:"text,omitempty"`
	Session string         `json:"session,omitempty"`
	Mode    string         `json:"mode,omitempty"`
	Context map[string]any `json:"context,omitempty"`
	Effect  map[string]any `json:"effect,omitempty"`
}

// AutomationPolicy bounds approval, concurrency, retries, quota and token budget.
type AutomationPolicy struct {
	RequiresApproval bool   `json:"requires_approval,omitempty"`
	MaxConcurrency   uint32 `json:"max_concurrency,omitempty"`
	TimeoutMs        uint64 `json:"timeout_ms,omitempty"`
	MaxRetries       uint32 `json:"max_retries,omitempty"`
	MaxRunsPerHour   uint32 `json:"max_runs_per_hour,omitempty"`
	MaxTokensPerRun  uint64 `json:"max_tokens_per_run,omitempty"`
	OnFailure        string `json:"on_failure,omitempty"`
}

// Automation is schema v1 durable automation data.
type Automation struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Enabled     bool              `json:"enabled"`
	Trigger     AutomationTrigger `json:"trigger"`
	Conditions  []map[string]any  `json:"conditions,omitempty"`
	Action      AutomationAction  `json:"action"`
	Policy      *AutomationPolicy `json:"policy,omitempty"`
	CatchUp     string            `json:"catch_up,omitempty"`
	CreatedMs   uint64            `json:"created_ms,omitempty"`
	UpdatedMs   uint64            `json:"updated_ms,omitempty"`
}

// ValidateAutomation validates the schema-v1 subset shared with the host.
func ValidateAutomation(automation Automation) error {
	if !safeNamePattern.MatchString(automation.ID) {
		return fmt.Errorf("invalid automation id %q", automation.ID)
	}
	if strings.TrimSpace(automation.Name) == "" {
		return fmt.Errorf("automation name is required")
	}
	switch automation.Trigger.Type {
	case "manual":
	case "interval":
		if automation.Trigger.Seconds < 60 || automation.Trigger.Seconds > 31536000 {
			return fmt.Errorf("interval seconds must be in 60..=31536000")
		}
	case "cron":
		if strings.TrimSpace(automation.Trigger.Expression) == "" || strings.Count(automation.Trigger.Expression, " ") != 4 && len(strings.Fields(automation.Trigger.Expression)) != 5 {
			return fmt.Errorf("cron expression needs five fields")
		}
		if !contains(AutomationZones, automation.Trigger.Timezone) {
			return fmt.Errorf("unsupported timezone %q", automation.Trigger.Timezone)
		}
	case "event":
		if !contains(AutomationEventTopics, automation.Trigger.Topic) {
			return fmt.Errorf("unknown event topic %q", automation.Trigger.Topic)
		}
		if len(automation.Trigger.Filters) > 16 {
			return fmt.Errorf("event trigger allows at most 16 filters")
		}
	default:
		return fmt.Errorf("unknown trigger type %q", automation.Trigger.Type)
	}
	switch automation.Action.Type {
	case "plugin_command", "plugin_action":
		if !safeNamePattern.MatchString(automation.Action.ID) {
			return fmt.Errorf("invalid plugin action id %q", automation.Action.ID)
		}
	case "prompt":
		if strings.TrimSpace(automation.Action.Text) == "" || len(automation.Action.Text) > 4096 {
			return fmt.Errorf("prompt text is required and bounded to 4096 bytes")
		}
		mode := automation.Action.Mode
		if mode == "" {
			mode = "queue"
		}
		if mode != "queue" && mode != "next_round" && mode != "send_now" {
			return fmt.Errorf("unknown prompt mode %q", mode)
		}
	case "host_effect":
		if len(automation.Action.Effect) == 0 {
			return fmt.Errorf("host_effect requires an effect object")
		}
	default:
		return fmt.Errorf("unknown action type %q", automation.Action.Type)
	}
	if automation.Policy != nil {
		policy := automation.Policy
		if policy.MaxConcurrency > 8 || policy.MaxRetries > 5 || policy.MaxRunsPerHour > 1000 || policy.MaxTokensPerRun > 1000000 {
			return fmt.Errorf("automation policy exceeds bounds")
		}
		if policy.TimeoutMs != 0 && (policy.TimeoutMs < 100 || policy.TimeoutMs > 300000) {
			return fmt.Errorf("timeout_ms must be in 100..=300000")
		}
		if policy.OnFailure != "" && policy.OnFailure != "disable" && policy.OnFailure != "keep" {
			return fmt.Errorf("unknown failure action %q", policy.OnFailure)
		}
	}
	switch automation.CatchUp {
	case "", "skip", "run_once", "all":
	default:
		return fmt.Errorf("unknown catch-up policy %q", automation.CatchUp)
	}
	return nil
}
