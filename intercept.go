// SPDX-License-Identifier: MIT OR Apache-2.0
package sdk

import "fmt"

// InterceptionPoints is the closed catalog of non-security extension points.
var InterceptionPoints = []string{
	"session_naming",
	"prompt_augmentation",
	"presentation_policy",
	"plugin_command_routing",
}

// ProtectedInterceptionPoints is the security deny list that cannot be intercepted.
var ProtectedInterceptionPoints = []string{
	"permissions.decide",
	"permissions.answer",
	"trust.evaluate",
	"auth.verify",
	"audit.enforce",
	"sandbox.exec",
	"policy.answer",
	"secret.access",
}

// InterceptorDeclaration is one bounded interceptor returned by plugin.register.
type InterceptorDeclaration struct {
	ID       string `json:"id"`
	Point    string `json:"point"`
	Priority int    `json:"priority,omitempty"`
}

// ValidateInterceptor validates one declaration against the manifest capability
// and the closed non-security point catalog.
func ValidateInterceptor(manifest Manifest, declaration InterceptorDeclaration) error {
	if !manifestRuntimeAllows(manifest, "interceptor:register") {
		return fmt.Errorf("interceptor:register capability is required")
	}
	if !safeNamePattern.MatchString(declaration.ID) {
		return fmt.Errorf("invalid interceptor id %q", declaration.ID)
	}
	if contains(ProtectedInterceptionPoints, declaration.Point) {
		return fmt.Errorf("protected interception point %q cannot be intercepted", declaration.Point)
	}
	if !contains(InterceptionPoints, declaration.Point) {
		return fmt.Errorf("unknown interception point %q", declaration.Point)
	}
	if declaration.Priority < -1000 || declaration.Priority > 1000 {
		return fmt.Errorf("interceptor priority %d is out of range", declaration.Priority)
	}
	return nil
}
