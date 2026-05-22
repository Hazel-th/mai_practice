package rules

import (
	"os"
	"path/filepath"
	"testing"

	"mai_practice/internal/parser"
)

func TestUnknownInstruction(t *testing.T) {
	p := parser.MustParse("FROM alpine:3.19\nFOOO bar\n")
	fs := Run(p)
	if !hasRule(fs, "PARSE-001") {
		t.Fatalf("expected PARSE-001, got %+v", fs)
	}
}

func TestEarlierCMDIsOverridden(t *testing.T) {
	p := parser.MustParse("FROM alpine:3.19\nCMD [\"one\"]\nCMD [\"two\"]\n")
	fs := Run(p)
	if !hasRule(fs, "CMD-002") {
		t.Fatalf("expected CMD-002, got %+v", fs)
	}
}

func TestContextCopyWithoutDockerignore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Dockerfile")
	raw := []byte("FROM alpine:3.19\nCOPY . /app\n")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := parser.Parse(path, raw)
	if err != nil {
		t.Fatal(err)
	}
	fs := Run(p)
	if !hasRule(fs, "CTX-001") {
		t.Fatalf("expected CTX-001, got %+v", fs)
	}
}

func TestContextCopyWithDockerignore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Dockerfile")
	raw := []byte("FROM alpine:3.19\nCOPY . /app\n")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".dockerignore"), []byte(".git\n.env\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := parser.Parse(path, raw)
	if err != nil {
		t.Fatal(err)
	}
	fs := Run(p)
	if hasRule(fs, "CTX-001") {
		t.Fatalf("unexpected CTX-001, got %+v", fs)
	}
}

func TestContextCopyWithDockerfileSpecificIgnore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "build.Dockerfile")
	raw := []byte("FROM alpine:3.19\nCOPY [\".\", \"/app\"]\n")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "build.Dockerfile.dockerignore"), []byte("node_modules\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := parser.Parse(path, raw)
	if err != nil {
		t.Fatal(err)
	}
	fs := Run(p)
	if hasRule(fs, "CTX-001") {
		t.Fatalf("unexpected CTX-001, got %+v", fs)
	}
}
