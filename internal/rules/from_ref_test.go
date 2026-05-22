package rules

import "testing"

func TestFromImageRef(t *testing.T) {
	tests := []struct {
		args, want string
	}{
		{"golang:1.22 AS build", "golang:1.22"},
		{"registry:5000/foo/bar:latest", "registry:5000/foo/bar:latest"},
		{"ubuntu@sha256:abc123", "ubuntu"},
	}
	for _, tt := range tests {
		got := fromImageRef(tt.args)
		if got != tt.want {
			t.Errorf("fromImageRef(%q) = %q want %q", tt.args, got, tt.want)
		}
	}
}

func TestImageHasExplicitTag(t *testing.T) {
	if !imageHasExplicitTag("golang:1.22") || !imageHasExplicitTag("reg.io/a/b:v1") {
		t.Fatal()
	}
	if imageHasExplicitTag("ubuntu") || imageHasExplicitTag("reg.io/proj/image") {
		t.Fatal()
	}
	// Digest отделяется до вызова: ref без @
	if imageHasExplicitTag("nginx") {
		t.Fatal()
	}
}
