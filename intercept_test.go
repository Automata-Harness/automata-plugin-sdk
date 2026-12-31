// SPDX-License-Identifier: MIT OR Apache-2.0
package sdk

import "testing"

func TestInterceptorValidation(t *testing.T) {
	manifest := Manifest{
		ManifestVersion: ManifestVersionCurrent,
		Name:            "demo",
		Version:         "0.1.0",
		Entry:           "demo",
		Runtime: &RuntimeContribution{
			Capabilities: []string{"interceptor:register"},
		},
	}
	valid := InterceptorDeclaration{
		ID:       "demo.naming",
		Point:    "session_naming",
		Priority: 10,
	}
	if err := ValidateInterceptor(manifest, valid); err != nil {
		t.Fatalf("valid interceptor refused: %v", err)
	}
	if err := ValidateInterceptor(manifest, InterceptorDeclaration{ID: "demo.p", Point: "permissions.decide"}); err == nil {
		t.Fatal("protected interception point accepted")
	}
	if err := ValidateInterceptor(manifest, InterceptorDeclaration{ID: "demo.x", Point: "unknown_point"}); err == nil {
		t.Fatal("unknown interception point accepted")
	}
	if err := ValidateInterceptor(manifest, InterceptorDeclaration{ID: "Bad ID", Point: "session_naming"}); err == nil {
		t.Fatal("invalid interceptor id accepted")
	}
	noCapability := manifest
	noCapability.Runtime = &RuntimeContribution{}
	if err := ValidateInterceptor(noCapability, valid); err == nil {
		t.Fatal("missing interceptor:register accepted")
	}
}
