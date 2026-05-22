package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"mai_practice/internal/fix"
	"mai_practice/internal/model"
	"mai_practice/internal/parser"
	"mai_practice/internal/rules"
)

const version = "0.3.0"

func main() {
	path := flag.String("f", "Dockerfile", "path to Dockerfile, or '-' for stdin")
	fixMode := flag.Bool("fix", false, "apply safe auto-fixes to -out (stdin mode disables -fix)")
	outPath := flag.String("out", "", "write fixed Dockerfile here when -fix is set (default: <path>.fixed)")
	jsonOut := flag.Bool("json", false, "machine-readable findings (stdout)")
	quiet := flag.Bool("q", false, "no human-readable findings; still respects exit codes")
	failOnWarn := flag.Bool("fail-on-warn", false, "exit 1 if any WARN or ERROR")
	showVer := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVer {
		fmt.Println(version)
		os.Exit(0)
	}

	var raw []byte
	var label string
	var err error
	if *path == "-" {
		label = "<stdin>"
		raw, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "stdin: %v\n", err)
			os.Exit(2)
		}
		if *fixMode {
			fmt.Fprintf(os.Stderr, "-fix is not supported with stdin\n")
			os.Exit(2)
		}
	} else {
		label = *path
		raw, err = os.ReadFile(*path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", *path, err)
			os.Exit(2)
		}
	}

	parsed, err := parser.Parse(label, raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse: %v\n", err)
		os.Exit(2)
	}

	findings := rules.Run(parsed)

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(findings); err != nil {
			fmt.Fprintf(os.Stderr, "json: %v\n", err)
			os.Exit(2)
		}
	} else if !*quiet {
		for _, f := range findings {
			prefix := f.Severity.String()
			line := ""
			if f.Line > 0 {
				line = fmt.Sprintf(":%d ", f.Line)
			}
			fmt.Printf("[%s][%s] %s%s\n", prefix, f.RuleID, line, f.Message)
			if f.AutoFixable && f.FixHint != "" {
				fmt.Printf("    fix: %s\n", f.FixHint)
			}
		}
		if len(findings) == 0 {
			fmt.Println("No findings.")
		}
	}

	if *fixMode {
		dest := *outPath
		if dest == "" {
			dest = *path + ".fixed"
		}
		if err := fix.ValidateLineRange(findings); err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(3)
		}
		fixed, err := fix.Apply(raw, findings)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fix: %v\n", err)
			os.Exit(3)
		}
		if err := os.WriteFile(dest, fixed, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", dest, err)
			os.Exit(3)
		}
		fmt.Fprintf(os.Stderr, "Wrote %s\n", dest)
	}

	exit := 0
	for _, f := range findings {
		if f.Severity >= model.SeverityError {
			exit = 1
			break
		}
		if *failOnWarn && f.Severity >= model.SeverityWarning {
			exit = 1
			break
		}
	}
	os.Exit(exit)
}
