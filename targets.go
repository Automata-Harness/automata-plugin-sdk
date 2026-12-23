package sdk

// Target is one UI surface a plugin may declare in plugin.toml.
type Target string

const (
	TargetTUI Target = "tui"
	TargetWeb Target = "web"
	TargetGUI Target = "gui"
)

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
