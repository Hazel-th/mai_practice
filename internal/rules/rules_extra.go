package rules

import (
	"strings"

	"mai_practice/internal/model"
)

func checkHasFROM(all []model.Instruction) []model.Finding {
	for _, ins := range all {
		if ins.Name == "FROM" {
			return nil
		}
	}
	if len(all) == 0 {
		return nil
	}
	return []model.Finding{{
		RuleID:   "DOC-001",
		Line:     all[0].Line,
		Severity: model.SeverityError,
		Message:  "Dockerfile must include a FROM instruction (possibly after syntax/parser directives only).",
	}}
}

func checkRUNPipeShell(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if ins.Name != "RUN" {
			continue
		}
		sh := shellLikeRUN(ins.Args)
		if sh == "" {
			continue
		}
		if reCurlPipe.MatchString(sh) {
			fs = append(fs, model.Finding{
				RuleID:   "SEC-004",
				Line:     ins.Line,
				Severity: model.SeverityError,
				Message:  "Fetching remote content and piping into shell risks supply-chain takeover; verify checksum or use COPY of pinned artifacts.",
			})
		}
	}
	return fs
}

func checkAptInteractive(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if ins.Name != "RUN" {
			continue
		}
		sh := shellLikeRUN(ins.Args)
		if sh == "" {
			continue
		}
		if !reAptGetInstall.MatchString(sh) && !reAptInstallCLI.MatchString(sh) {
			continue
		}
		if reAptyFlag.MatchString(sh) || reAptAssumeYes.MatchString(sh) || reDebNoninteractive.MatchString(sh) {
			continue
		}
		fs = append(fs, model.Finding{
			RuleID:   "RUN-005",
			Line:     ins.Line,
			Severity: model.SeverityWarning,
			Message:  "Use apt-get install -y or DEBIAN_FRONTEND=noninteractive to avoid flaky builds waiting for TTY (Docker best practice).",
		})
	}
	return fs
}

func checkVolume(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if ins.Name != "VOLUME" || ins.Args == "" {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(ins.Args), "[") {
			continue
		}
		fs = append(fs, model.Finding{
			RuleID:   "VOL-001",
			Line:     ins.Line,
			Severity: model.SeverityInfo,
			Message:  "Anonymous VOLUME in image can surprise operators; document lifecycle and prefer explicit volumes in Compose/Kubernetes when possible.",
		})
	}
	return fs
}
