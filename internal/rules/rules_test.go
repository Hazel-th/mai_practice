package rules

import (
	"strings"
	"testing"

	"mai_practice/internal/model"
	"mai_practice/internal/parser"
)

func TestLatestTag(t *testing.T) {
	p := parser.MustParse("FROM alpine:latest\n")
	fs := Run(p)
	if !hasRule(fs, "FROM-002") {
		t.Fatalf("expected FROM-002, got %+v", fs)
	}
}

func TestSecretENV(t *testing.T) {
	p := parser.MustParse("ENV DATABASE_PASSWORD=x\nUSER nobody\nCMD [\"/bin/true\"]\n")
	fs := Run(p)
	if !hasRule(fs, "SEC-001") {
		t.Fatalf("expected SEC-001, got %+v", fs)
	}
}

func TestAutoFixMAINTAINER(t *testing.T) {
	p := parser.MustParse("MAINTAINER john@example.com\n")
	fs := Run(p)
	f := pick(fs, "META-001")
	if f == nil || !f.AutoFixable || !strings.Contains(f.FixHint, "LABEL") {
		t.Fatalf("%+v", fs)
	}
}

func hasRule(fs []model.Finding, id string) bool {
	return pick(fs, id) != nil
}

func pick(fs []model.Finding, id string) *model.Finding {
	for i := range fs {
		if fs[i].RuleID == id {
			return &fs[i]
		}
	}
	return nil
}
