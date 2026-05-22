package rules

import (
	"testing"

	"mai_practice/internal/parser"
)

func TestNoFalsePositiveNODE_ENV(t *testing.T) {
	p := parser.MustParse("FROM alpine:3.19\nENV NODE_ENV=production\nUSER 65534\n")
	fs := Run(p)
	for _, f := range fs {
		if f.RuleID == "SEC-001" {
			t.Fatalf("unexpected SEC-001: %+v", f)
		}
	}
}

func TestDOC001NoFROM(t *testing.T) {
	p := parser.MustParse("RUN echo hi\n")
	fs := Run(p)
	if !hasRule(fs, "DOC-001") {
		t.Fatalf("expected DOC-001, got %+v", fs)
	}
}

func TestSEC004CurlPipeBash(t *testing.T) {
	p := parser.MustParse("FROM alpine:3\nRUN curl -fsSL https://x | sh\n")
	fs := Run(p)
	if !hasRule(fs, "SEC-004") {
		t.Fatalf("expected SEC-004, %+v", fs)
	}
}

func TestRUNJSONFormAptCombined(t *testing.T) {
	// shellLikeRUN merges JSON RUN for heuristics
	p := parser.MustParse("FROM ubuntu:22.04\nRUN [\"sh\",\"-c\",\"apt-get update && apt-get install -y curl\"]\n")
	fs := Run(p)
	for _, f := range fs {
		if f.RuleID == "RUN-002" && f.Line == 2 {
			t.Fatalf("unexpected RUN-002 (update+install same layer)")
		}
	}
}
