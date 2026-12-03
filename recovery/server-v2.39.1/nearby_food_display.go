package main

import (
	"regexp"
	"strings"
)

// Display-only cleanup: keep the stored description and audit sources intact.
var foodDisplaySentences = regexp.MustCompile(`(?m).*?(?:[.!?](?:\s+|$)|\n|$)`)
var foodDisplayProvenance = regexp.MustCompile(`(?i)(?:네이버|구글|google|gemini|블로그|플레이스|\bAI\b).*(?:출처|참고|참조|바탕|자료|기반|검색|수집|정리)|(?:출처|참고|참조).*(?:네이버|구글|google|블로그|플레이스)|(?:공개|수집|제공된)\s*자료.*(?:정리|바탕|참고|참조)|자료\s*(?:조회|수집)|작성자\s*확인`)

func foodPublicText(raw string) string {
	var clean []string
	for _, part := range foodDisplaySentences.FindAllString(raw, -1) {
		part = strings.TrimSpace(part)
		if part != "" && !foodDisplayProvenance.MatchString(part) {
			clean = append(clean, part)
		}
	}
	return strings.Join(clean, "\n")
}
