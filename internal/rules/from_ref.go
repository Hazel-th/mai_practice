package rules

import "strings"

// fromImageRef — часть после FROM до AS (если есть), первое поле образа.
func fromImageRef(args string) string {
	raw := strings.TrimSpace(args)
	if raw == "" {
		return ""
	}
	up := strings.ToUpper(raw)
	if idx := strings.Index(up, " AS "); idx >= 0 {
		raw = strings.TrimSpace(raw[:idx])
	}
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return ""
	}
	// Отрезаем только digest для логики тегов (имя+тег до @).
	ref := strings.Split(fields[0], "@")[0]
	return ref
}

// imageHasExplicitTag сообщает, задан ли тег (не считая digest в @sha256 — его отделяем до проверки).
func imageHasExplicitTag(refNoDigest string) bool {
	refNoDigest = strings.TrimSpace(refNoDigest)
	if refNoDigest == "" {
		return false
	}
	// После последнего '/' — локальное имя образа (myimg или myimg:tag).
	last := refNoDigest
	if i := strings.LastIndex(refNoDigest, "/"); i >= 0 {
		last = refNoDigest[i+1:]
	}
	j := strings.LastIndex(last, ":")
	if j < 0 {
		return false
	}
	tagOrPort := last[j+1:]
	return tagOrPort != ""
}
