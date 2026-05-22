package rules

import (
	"fmt"

	"mai_practice/internal/model"
)

var knownInstructions = map[string]bool{
	"ADD":         true,
	"ARG":         true,
	"CMD":         true,
	"COPY":        true,
	"ENTRYPOINT":  true,
	"ENV":         true,
	"EXPOSE":      true,
	"FROM":        true,
	"HEALTHCHECK": true,
	"LABEL":       true,
	"MAINTAINER":  true,
	"ONBUILD":     true,
	"RUN":         true,
	"SHELL":       true,
	"STOPSIGNAL":  true,
	"USER":        true,
	"VOLUME":      true,
	"WORKDIR":     true,
}

func checkKnownInstructions(all []model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, ins := range all {
		if knownInstructions[ins.Name] {
			continue
		}
		fs = append(fs, model.Finding{
			RuleID:   "PARSE-001",
			Line:     ins.Line,
			Severity: model.SeverityError,
			Message:  fmt.Sprintf("Unknown Dockerfile instruction %q. Check spelling against the Dockerfile reference.", ins.Name),
		})
	}
	return fs
}

func checkOverriddenSingletons(stages [][]model.Instruction) []model.Finding {
	var fs []model.Finding
	for _, stage := range stages {
		fs = append(fs, checkOverriddenInStage(stage, "CMD", "CMD-002", "Only the last CMD in a stage takes effect; this earlier CMD is ignored.")...)
		fs = append(fs, checkOverriddenInStage(stage, "ENTRYPOINT", "ENTRY-002", "Only the last ENTRYPOINT in a stage takes effect; this earlier ENTRYPOINT is ignored.")...)
		fs = append(fs, checkOverriddenInStage(stage, "HEALTHCHECK", "HC-002", "Only the last HEALTHCHECK in a stage takes effect; this earlier HEALTHCHECK is ignored.")...)
	}
	return fs
}

func checkOverriddenInStage(stage []model.Instruction, name, ruleID, message string) []model.Finding {
	var hits []model.Instruction
	for _, ins := range stage {
		if ins.Name == name {
			hits = append(hits, ins)
		}
	}
	if len(hits) < 2 {
		return nil
	}

	var fs []model.Finding
	for _, ins := range hits[:len(hits)-1] {
		fs = append(fs, model.Finding{
			RuleID:   ruleID,
			Line:     ins.Line,
			Severity: model.SeverityWarning,
			Message:  message,
		})
	}
	return fs
}
