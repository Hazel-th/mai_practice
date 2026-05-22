package rules

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"mai_practice/internal/model"
)

func checkContextCopy(p *model.Parsed) []model.Finding {
	if p == nil || p.Path == "" || p.Path == "-" || p.Path == "<stdin>" {
		return nil
	}
	if hasDockerignoreNear(p.Path) {
		return nil
	}

	var fs []model.Finding
	for _, ins := range p.Instructions {
		if ins.Name != "COPY" && ins.Name != "ADD" {
			continue
		}
		if !copiesEntireContext(ins.Args) {
			continue
		}
		fs = append(fs, model.Finding{
			RuleID:   "CTX-001",
			Line:     ins.Line,
			Severity: model.SeverityWarning,
			Message:  "Broad COPY/ADD of the build context without a nearby .dockerignore can leak secrets, enlarge the context, and slow builds.",
		})
	}
	return fs
}

func hasDockerignoreNear(dockerfilePath string) bool {
	clean := filepath.Clean(dockerfilePath)
	base := filepath.Base(clean)
	dirs := candidateDirs(clean)
	for _, dir := range dirs {
		if fileExists(filepath.Join(dir, ".dockerignore")) {
			return true
		}
		if fileExists(filepath.Join(dir, base+".dockerignore")) {
			return true
		}
	}
	return false
}

func candidateDirs(dockerfilePath string) []string {
	dir := filepath.Dir(dockerfilePath)
	if dir == "" {
		dir = "."
	}
	seen := map[string]bool{}
	var out []string
	for _, candidate := range []string{dir, "."} {
		clean := filepath.Clean(candidate)
		if seen[clean] {
			continue
		}
		seen[clean] = true
		out = append(out, clean)
	}
	return out
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func copiesEntireContext(args string) bool {
	trimmed := strings.TrimSpace(args)
	if trimmed == "" {
		return false
	}

	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return false
	}

	start := 0
	for start < len(fields) && strings.HasPrefix(fields[start], "--") {
		flag := fields[start]
		if flag == "--from" || strings.HasPrefix(flag, "--from=") {
			return false
		}
		start++
	}
	if start >= len(fields) {
		return false
	}

	rest := strings.TrimSpace(strings.Join(fields[start:], " "))
	if strings.HasPrefix(rest, "[") && strings.HasSuffix(rest, "]") {
		var arr []string
		if err := json.Unmarshal([]byte(rest), &arr); err != nil || len(arr) < 2 {
			return false
		}
		return containsContextRoot(arr[:len(arr)-1])
	}

	if len(fields[start:]) < 2 {
		return false
	}
	return containsContextRoot(fields[start : len(fields)-1])
}

func containsContextRoot(values []string) bool {
	for _, v := range values {
		switch strings.TrimSpace(v) {
		case ".", "./":
			return true
		}
	}
	return false
}
