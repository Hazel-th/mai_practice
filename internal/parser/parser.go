package parser

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"

	"mai_practice/internal/model"
)

// Parse читает Dockerfile и возвращает список инструкций.
// Учитываются комментарии (# до конца строки, упрощённо без учёта # внутри JSON),
// продолжения строк через \ в конце.
func Parse(path string, content []byte) (*model.Parsed, error) {
	lines := splitLogicalLines(content)
	var insts []model.Instruction
	for _, block := range lines {
		startLine := block.startLine
		raw := strings.TrimSpace(block.text)
		if raw == "" {
			continue
		}
		// Удалить комментарий в начале строки после инструкции — сложно; здесь только полностью закомментированные строки уже пустые.
		if stripped := stripLineComment(raw); stripped == "" {
			continue
		} else {
			raw = stripped
		}
		name, args := splitInstruction(raw)
		if name == "" {
			continue
		}
		insts = append(insts, model.Instruction{
			Name: strings.ToUpper(name),
			Args: strings.TrimSpace(args),
			Line: startLine,
			Raw:  raw,
		})
	}
	return &model.Parsed{Path: path, Instructions: insts}, nil
}

type logicalLine struct {
	startLine int
	text      string
}

func splitLogicalLines(content []byte) []logicalLine {
	var out []logicalLine
	lines := bytes.Split(content, []byte{'\n'})
	lineNo := 0
	var carry strings.Builder
	carryStart := 1

	flush := func(endLine int) {
		if carry.Len() == 0 {
			return
		}
		out = append(out, logicalLine{startLine: carryStart, text: carry.String()})
		carry.Reset()
		carryStart = endLine + 1
	}

	for _, ln := range lines {
		lineNo++
		s := string(bytes.TrimRight(ln, "\r"))
		if carry.Len() == 0 {
			carryStart = lineNo
		}
		trimmedRight := strings.TrimRight(s, " \t")
		if strings.HasSuffix(trimmedRight, "\\") && !strings.HasSuffix(trimmedRight, "\\\\") {
			// продолжение: убрать один \ и пробелы перед ним
			base := strings.TrimSuffix(trimmedRight, "\\")
			carry.WriteString(strings.TrimRight(base, " \t"))
			carry.WriteString(" ")
			continue
		}
		carry.WriteString(s)
		flush(lineNo)
	}
	flush(lineNo)
	return out
}

func stripLineComment(s string) string {
	inSingle := false
	inDouble := false
	escaped := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if escaped {
			escaped = false
			continue
		}
		if c == '\\' && inDouble {
			escaped = true
			continue
		}
		if c == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if c == '"' {
			if inSingle {
				continue
			}
			inDouble = !inDouble
			continue
		}
		if !inSingle && !inDouble && c == '#' {
			return strings.TrimSpace(s[:i])
		}
	}
	return strings.TrimSpace(s)
}

func splitInstruction(s string) (name, args string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ""
	}
	i := 0
	for i < len(s) && unicode.IsLetter(rune(s[i])) {
		i++
	}
	if i == 0 {
		return "", s
	}
	name = strings.ToUpper(s[:i])
	rest := strings.TrimSpace(s[i:])
	return name, rest
}

// MustParse для тестов; паникует при ошибке.
func MustParse(content string) *model.Parsed {
	p, err := Parse("", []byte(content))
	if err != nil {
		panic(fmt.Errorf("parse: %w", err))
	}
	return p
}
