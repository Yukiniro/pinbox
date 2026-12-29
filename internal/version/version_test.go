package version

import "testing"

func TestStringReturnsVersion(t *testing.T) {
	got := String()
	if got == "" {
		t.Fatal("version string is empty")
	}
	if got != Version {
		t.Fatalf("String() = %q, want %q", got, Version)
	}
}
