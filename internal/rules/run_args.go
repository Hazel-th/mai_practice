package rules

import (
	"encoding/json"
	"strings"
)

// shellLikeRUN возвращает аргументы RUN в виде одной строки для эвристик.
// Для exec JSON ["sh","-c","..."] объединяет элементы пробелами (упрощённо).
func shellLikeRUN(args string) string {
	t := strings.TrimSpace(args)
	if t == "" {
		return ""
	}
	if !strings.HasPrefix(t, "[") {
		return t
	}
	var arr []string
	if err := json.Unmarshal([]byte(t), &arr); err != nil || len(arr) == 0 {
		return ""
	}
	return strings.Join(arr, " ")
}
