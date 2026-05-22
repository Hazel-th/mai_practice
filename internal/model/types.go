package model

import "encoding/json"

// Severity уровень важности замечания.
type Severity int

const (
	SeverityInfo Severity = iota
	SeverityWarning
	SeverityError
)

func (s Severity) String() string {
	switch s {
	case SeverityError:
		return "ERROR"
	case SeverityWarning:
		return "WARN"
	default:
		return "INFO"
	}
}

func (s Severity) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// Instruction одна инструкция Dockerfile после слияния строк с \.
type Instruction struct {
	Name string
	Args string
	Line int
	Raw  string
}

// Parsed Dockerfile и метаданные.
type Parsed struct {
	Path         string
	Instructions []Instruction
}

// Finding результат проверки.
type Finding struct {
	RuleID      string   `json:"rule_id"`
	Line        int      `json:"line"`
	Message     string   `json:"message"`
	Severity    Severity `json:"severity"`
	AutoFixable bool     `json:"auto_fixable"`
	FixHint     string   `json:"fix_hint,omitempty"`
}
