package fix

import (
	"bytes"
	"fmt"
	"sort"

	"mai_practice/internal/model"
)

// Apply заменяет строки во входном файле по результатам AutoFixable.
// Совпадает по номеру строки начала инструкции (1-based), как у Finding.Line.
func Apply(content []byte, findings []model.Finding) ([]byte, error) {
	type rep struct {
		line int
		text string
	}
	var reps []rep
	for _, f := range findings {
		if !f.AutoFixable || f.Line < 1 || f.FixHint == "" {
			continue
		}
		reps = append(reps, rep{line: f.Line, text: f.FixHint})
	}
	if len(reps) == 0 {
		return content, nil
	}
	sort.Slice(reps, func(i, j int) bool { return reps[i].line > reps[j].line })

	phys := bytes.Split(content, []byte{'\n'})
	if len(phys) == 0 {
		return content, nil
	}
	lineSet := map[int]string{}
	for _, r := range reps {
		lineSet[r.line] = r.text
	}

	var out [][]byte
	for i, ln := range phys {
		num := i + 1
		if repl, ok := lineSet[num]; ok {
			ln = []byte(repl)
		} else {
			ln = bytes.TrimSuffix(ln, []byte{'\r'})
		}
		out = append(out, ln)
	}
	return bytes.Join(out, []byte{'\n'}), nil
}

// ValidateLineRange проверяет, что правки не конфликтуют по одной строке.
func ValidateLineRange(findings []model.Finding) error {
	seen := map[int]string{}
	for _, f := range findings {
		if !f.AutoFixable {
			continue
		}
		if prev, ok := seen[f.Line]; ok && prev != f.FixHint {
			return fmt.Errorf("conflicting autofix at line %d", f.Line)
		}
		seen[f.Line] = f.FixHint
	}
	return nil
}
