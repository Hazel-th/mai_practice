package rules

import "regexp"

var (
	reHTTP   = regexp.MustCompile(`(?i)https?://`)
	reLatest = regexp.MustCompile(`(?i):latest\b|\blastest\b`)

	reMAINTAINER = regexp.MustCompile(`(?i)^MAINTAINER\s+(.+)`)
	reCurlPipe   = regexp.MustCompile(`(?i)\b(curl|wget)\b.{0,480}\|\s*(env\s+)?(ba)?sh\b`)
	rePowerShell = regexp.MustCompile(`(?i)powershell`)

	reAptUpdate     = regexp.MustCompile(`(?i)\bapt-get\s+update\b`)
	reAptGetInstall = regexp.MustCompile(`(?i)\bapt-get\s+(-o\s+[^\s]+\s+)*install\b`)
	reAptInstallCLI = regexp.MustCompile(`(?i)\bapt\s+(-o\s+[^\s]+\s+)*install\b`)
	reAptListsClear = regexp.MustCompile(`(?i)/var/lib/apt/lists`)

	reAptAssumeYes      = regexp.MustCompile(`(?i)--yes\b`)
	reAptyFlag          = regexp.MustCompile(`(?i)(?:^|[\s;|&])(-y|--assume-yes)\b`)
	reDebNoninteractive = regexp.MustCompile(`(?i)DEBIAN_FRONTEND\s*=\s*noninteractive`)

	reApkAdd     = regexp.MustCompile(`(?i)\bapk\s+add\b`)
	reApkNoCache = regexp.MustCompile(`(?i)--no-cache`)

	reCdInRun         = regexp.MustCompile(`(?i)(^|[;&|])\s*cd\s+`)
	reSecretHeuristic = regexp.MustCompile(`(?i)(password|passwd|secret|token|api_?key|private_?key|credential)`)
	reHCRuntime       = regexp.MustCompile(`(?i)(nginx|node|python|java|golang|rust|redis|postgres|mysql)`)
)
