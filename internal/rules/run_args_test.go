package rules

import (
	"strings"
	"testing"
)

func TestShellLikeRUN(t *testing.T) {
	got := shellLikeRUN(`["sh","-c","apt-get update"]`)
	if !strings.Contains(got, "apt-get update") || !strings.Contains(got, "sh") {
		t.Fatalf("got %q", got)
	}
	if shellLikeRUN("apt-get update") != "apt-get update" {
		t.Fatal()
	}
}
