package rules

import (
	"sort"
	"strings"

	"mai_practice/internal/model"
)

// Run выполняет все встроенные проверки и сортирует находки по строке и RuleID.
func Run(p *model.Parsed) []model.Finding {
	var out []model.Finding
	stages := groupStages(p.Instructions)
	out = append(out, checkKnownInstructions(p.Instructions)...)
	out = append(out, checkHasFROM(p.Instructions)...)
	out = append(out, checkFROM(p.Instructions, stages)...)
	out = append(out, checkMAINTAINER(p.Instructions)...)
	out = append(out, checkCOPYvsADD(p.Instructions)...)
	out = append(out, checkContextCopy(p)...)
	out = append(out, checkCMDEntrypoint(p.Instructions)...)
	out = append(out, checkOverriddenSingletons(stages)...)
	out = append(out, checkRUNApt(p.Instructions)...)
	out = append(out, checkAptInteractive(p.Instructions)...)
	out = append(out, checkRUNPipeShell(p.Instructions)...)
	out = append(out, checkRUNCd(p.Instructions)...)
	out = append(out, checkSecrets(p.Instructions)...)
	out = append(out, checkUSER(stages)...)
	out = append(out, checkHEALTHCHECK(stages, p.Instructions)...)
	out = append(out, checkWORKDIR(p.Instructions)...)
	out = append(out, checkExposeRootShell(p.Instructions)...)
	out = append(out, checkVolume(p.Instructions)...)
	sortFindings(out)
	return out
}

func sortFindings(fs []model.Finding) {
	sort.Slice(fs, func(i, j int) bool {
		if fs[i].Line != fs[j].Line {
			return fs[i].Line < fs[j].Line
		}
		return fs[i].RuleID < fs[j].RuleID
	})
}

func checkFROM(all []model.Instruction, stages [][]model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if ins.Name != "FROM" {
			continue
		}
		fields := strings.Fields(ins.Args)
		if len(fields) == 0 {
			continue
		}
		firstTok := fields[0]
		refNoDigest := strings.Split(firstTok, "@")[0]
		refLower := strings.ToLower(refNoDigest)

		if strings.EqualFold(strings.TrimSpace(refNoDigest), "scratch") {
			fs = append(fs, model.Finding{
				RuleID:   "FROM-004",
				Line:     ins.Line,
				Severity: model.SeverityInfo,
				Message:  "scratch is minimal; ensure static binary and certs if HTTPS is needed.",
			})
			continue
		}

		if reLatest.MatchString(refLower) || strings.HasSuffix(refLower, ":latest") {
			fs = append(fs, model.Finding{
				RuleID:   "FROM-002",
				Line:     ins.Line,
				Severity: model.SeverityWarning,
				Message:  "Avoid the :latest tag: builds become non-repeatable and hide security updates timing. Pin a semver or digest.",
			})
		}

		if strings.Contains(firstTok, "@") {
			// Digest pins the root filesystem.
			continue
		}
		if !imageHasExplicitTag(refNoDigest) {
			fs = append(fs, model.Finding{
				RuleID:   "FROM-001",
				Line:     ins.Line,
				Severity: model.SeverityWarning,
				Message:  "Specify an explicit tag or digest for reproducibility.",
			})
		}
	}

	if len(stages) == 1 && len(all) > 0 && suggestMultiStage(stages[0]) {
		fs = append(fs, model.Finding{
			RuleID:   "FROM-005",
			Line:     all[0].Line,
			Severity: model.SeverityInfo,
			Message:  "Consider multi-stage build to shrink final image and omit build-time toolchains from runtime.",
		})
	}

	return fs
}

func suggestMultiStage(finalStage []model.Instruction) bool {
	var lastFromArgs string
	for _, ins := range finalStage {
		if ins.Name == "FROM" {
			lastFromArgs = ins.Args
		}
	}
	ref := strings.ToLower(fromImageRef(lastFromArgs))
	switch {
	case ref == "", strings.Contains(ref, "scratch"):
		return false
	case strings.Contains(ref, "distroless"), strings.Contains(ref, "gcr.io/distroless"),
		strings.Contains(ref, "chainguard"), strings.Contains(ref, "minimal"):
		return false
	default:
		return true
	}
}

func checkMAINTAINER(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if ins.Name != "MAINTAINER" {
			continue
		}
		m := reMAINTAINER.FindStringSubmatch(ins.Raw)
		val := ins.Args
		if len(m) > 1 {
			val = strings.TrimSpace(m[1])
		}
		fixLine := `LABEL maintainer="` + strings.ReplaceAll(val, `"`, `\"`) + `"`
		fs = append(fs, model.Finding{
			RuleID:      "META-001",
			Line:        ins.Line,
			Severity:    model.SeverityWarning,
			Message:     "MAINTAINER is deprecated; use LABEL org.opencontainers.image.authors or maintainer.",
			AutoFixable: true,
			FixHint:     fixLine,
		})
	}
	return fs
}

func checkCOPYvsADD(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if ins.Name != "ADD" {
			continue
		}
		args := ins.Args
		if reHTTP.MatchString(args) {
			fs = append(fs, model.Finding{
				RuleID:   "ADD-002",
				Line:     ins.Line,
				Severity: model.SeverityWarning,
				Message:  "ADD with URL bypasses Docker build cache granularity; prefer curl/wget + verification in RUN or multi-stage.",
			})
			continue
		}
		if !strings.Contains(args, ".tar") && !strings.Contains(args, "http") && countWords(args) >= 2 {
			fix := "COPY " + args
			fs = append(fs, model.Finding{
				RuleID:      "ADD-001",
				Line:        ins.Line,
				Severity:    model.SeverityInfo,
				Message:     "Prefer COPY unless you need tarball auto-extraction or URL fetch (Docker/CIS-aligned).",
				AutoFixable: true,
				FixHint:     fix,
			})
		}
	}
	return fs
}

func countWords(s string) int {
	s = trimJSONForm(s)
	return len(strings.Fields(s))
}

func trimJSONForm(s string) string {
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
		return t
	}
	return t
}

func checkCMDEntrypoint(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if ins.Name != "CMD" || ins.Args == "" {
			continue
		}
		if !isExecForm(ins.Args) {
			fs = append(fs, model.Finding{
				RuleID:   "CMD-001",
				Line:     ins.Line,
				Severity: model.SeverityWarning,
				Message:  "Prefer exec-form CMD ([\"executable\",\"param\"]) so PID 1 is the app and signals propagate (CIS / Docker docs).",
			})
		}
	}
	for _, ins := range all {
		if ins.Name != "ENTRYPOINT" || ins.Args == "" {
			continue
		}
		if !isExecForm(ins.Args) {
			fs = append(fs, model.Finding{
				RuleID:   "ENTRY-001",
				Line:     ins.Line,
				Severity: model.SeverityWarning,
				Message:  "Prefer exec-form ENTRYPOINT to avoid unintended shell splitting and signal issues.",
			})
		}
	}
	return fs
}

func isExecForm(args string) bool {
	t := strings.TrimSpace(args)
	return strings.HasPrefix(t, "[") && strings.Contains(t, "]")
}

func checkRUNApt(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if ins.Name != "RUN" {
			continue
		}
		cmd := shellLikeRUN(ins.Args)
		if cmd == "" {
			continue
		}
		if reAptUpdate.MatchString(cmd) {
			if !reAptGetInstall.MatchString(cmd) && !reAptInstallCLI.MatchString(cmd) {
				fs = append(fs, model.Finding{
					RuleID:   "RUN-002",
					Line:     ins.Line,
					Severity: model.SeverityWarning,
					Message:  "Combine apt-get update with install in the same RUN to avoid stale layer caches.",
				})
			} else if !reAptListsClear.MatchString(cmd) {
				fs = append(fs, model.Finding{
					RuleID:   "RUN-001",
					Line:     ins.Line,
					Severity: model.SeverityInfo,
					Message:  "Clear apt lists in the same layer: rm -rf /var/lib/apt/lists/* after install (smaller image, fewer stale metadata).",
				})
			}
		}
		if reApkAdd.MatchString(cmd) && !reApkNoCache.MatchString(cmd) {
			fs = append(fs, model.Finding{
				RuleID:   "RUN-003",
				Line:     ins.Line,
				Severity: model.SeverityInfo,
				Message:  "Prefer apk add --no-cache to avoid apk index cache in the layer.",
			})
		}
	}
	return fs
}

func checkRUNCd(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if ins.Name != "RUN" {
			continue
		}
		cmd := shellLikeRUN(ins.Args)
		if cmd == "" {
			continue
		}
		if reCdInRun.MatchString(cmd) {
			fs = append(fs, model.Finding{
				RuleID:   "RUN-004",
				Line:     ins.Line,
				Severity: model.SeverityInfo,
				Message:  "Prefer WORKDIR instead of cd in RUN for readability and deterministic context.",
			})
		}
	}
	return fs
}

func checkSecrets(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		switch ins.Name {
		case "ENV", "ARG":
			if looksLikeSecretBinding(ins.Args) {
				fs = append(fs, model.Finding{
					RuleID:   "SEC-001",
					Line:     ins.Line,
					Severity: model.SeverityError,
					Message:  "Potential secret in ENV/ARG: prefer BuildKit secrets (RUN --mount=type=secret) or runtime injection, avoid baking secrets into layers.",
				})
			}
		}
		if ins.Name == "RUN" {
			cmd := shellLikeRUN(ins.Args)
			if cmd != "" && strings.Contains(strings.ToLower(cmd), "password=") {
				fs = append(fs, model.Finding{
					RuleID:   "SEC-003",
					Line:     ins.Line,
					Severity: model.SeverityWarning,
					Message:  "Ensure credentials in RUN do not persist in layers; use secrets mounts or multi-stage without leaking env.",
				})
			}
		}
	}
	return fs
}

// looksLikeSecretBinding — эвристика по имени переменной/ARG, а не по значению.
func looksLikeSecretBinding(args string) bool {
	if strings.Contains(strings.ToUpper(args), `_FILE`) {
		return false
	}
	// ENV A=B split; ARG NAME [default]
	parts := strings.SplitN(args, "=", 2)
	key := strings.TrimSpace(parts[0])
	if strings.HasPrefix(strings.ToUpper(key), "ARG ") {
		key = strings.TrimSpace(key[4:])
		if i := strings.Index(key, " "); i >= 0 {
			key = key[:i]
		}
	}
	return reSecretHeuristic.MatchString(key)
}

func checkUSER(stages [][]model.Instruction) []model.Finding {
	if len(stages) == 0 {
		return nil
	}
	var fs []model.Finding
	stage := stages[len(stages)-1]
	last := stage[len(stage)-1]
	u := lastEffectiveUser(stage)
	if u == "" || strings.EqualFold(u, "root") || strings.HasPrefix(strings.ToLower(u), "root:") {
		fs = append(fs, model.Finding{
			RuleID:   "USER-001",
			Line:     last.Line,
			Severity: model.SeverityWarning,
			Message:  "Avoid running the final image as root when possible (CIS / Docker Bench): use USER with a dedicated UID/GID and set ownership in build.",
		})
	}
	return fs
}

func checkHEALTHCHECK(stages [][]model.Instruction, _ []model.Instruction) []model.Finding {
	if len(stages) == 0 {
		return nil
	}
	var fs []model.Finding
	stage := stages[len(stages)-1]
	var hasHC bool
	var fromLine int
	var fromArgs string
	for _, ins := range stage {
		if ins.Name == "FROM" {
			fromLine = ins.Line
			fromArgs = ins.Args
		}
		if ins.Name == "HEALTHCHECK" {
			hasHC = true
		}
	}
	if hasHC || fromLine == 0 {
		return fs
	}
	if reHCRuntime.MatchString(fromArgs) {
		fs = append(fs, model.Finding{
			RuleID:   "HC-001",
			Line:     fromLine,
			Severity: model.SeverityInfo,
			Message:  "Consider HEALTHCHECK for long-running services so orchestrators can restart unhealthy containers.",
		})
	}
	return fs
}

func checkWORKDIR(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if ins.Name != "WORKDIR" {
			continue
		}
		wd := strings.TrimSpace(ins.Args)
		if wd == "/" {
			fs = append(fs, model.Finding{
				RuleID:   "WD-001",
				Line:     ins.Line,
				Severity: model.SeverityInfo,
				Message:  "WORKDIR / is acceptable but a dedicated app directory often reduces accidental writes to filesystem root.",
			})
		}
	}
	return fs
}

func checkExposeRootShell(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if ins.Name != "SHELL" {
			continue
		}
		if rePowerShell.MatchString(ins.Args) {
			fs = append(fs, model.Finding{
				RuleID:   "SHELL-001",
				Line:     ins.Line,
				Severity: model.SeverityInfo,
				Message:  "Custom SHELL affects RUN/CMD resolution; document why and prefer minimal shell surface on Linux images.",
			})
		}
	}
	return fs
}
