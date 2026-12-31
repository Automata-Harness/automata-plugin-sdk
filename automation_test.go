// SPDX-License-Identifier: MIT OR Apache-2.0
package sdk

import "testing"

func TestAutomationValidation(t *testing.T) {
	valid := Automation{
		ID:      "daily-review",
		Name:    "Daily review",
		Enabled: true,
		Trigger: AutomationTrigger{Type: "cron", Expression: "0 9 * * *", Timezone: "Europe/Berlin"},
		Action:  AutomationAction{Type: "prompt", Text: "Review open work", Mode: "queue"},
		Policy:  &AutomationPolicy{MaxConcurrency: 1, TimeoutMs: 1000, MaxRetries: 2, OnFailure: "disable"},
		CatchUp: "run_once",
	}
	if err := ValidateAutomation(valid); err != nil {
		t.Fatalf("valid automation refused: %v", err)
	}
	bad := valid
	bad.ID = "Bad ID"
	if err := ValidateAutomation(bad); err == nil {
		t.Fatal("invalid id accepted")
	}
	bad = valid
	bad.Trigger = AutomationTrigger{Type: "cron", Expression: "* * * * *", Timezone: "Mars/Olympus"}
	if err := ValidateAutomation(bad); err == nil {
		t.Fatal("bad timezone accepted")
	}
	bad = valid
	bad.Trigger = AutomationTrigger{Type: "interval", Seconds: 30}
	if err := ValidateAutomation(bad); err == nil {
		t.Fatal("short interval accepted")
	}
	bad = valid
	bad.Action = AutomationAction{Type: "prompt", Text: "", Mode: "queue"}
	if err := ValidateAutomation(bad); err == nil {
		t.Fatal("empty prompt accepted")
	}
	bad = valid
	bad.Policy = &AutomationPolicy{MaxRetries: 9}
	if err := ValidateAutomation(bad); err == nil {
		t.Fatal("out-of-range retries accepted")
	}
}
