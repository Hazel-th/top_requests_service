package top

import "strings"

func NormalizeQuery(query string) string {
	words := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	return strings.Join(words, " ")
}
