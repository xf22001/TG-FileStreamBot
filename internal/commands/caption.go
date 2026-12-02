package commands

import (
	"regexp"
	"strings"
)

var captionIllegalReplacer = strings.NewReplacer(
	"\\", "_",
	"/", "_",
	":", "_",
	"*", "_",
	"?", "_",
	"\"", "_",
	"<", "_",
	">", "_",
	"|", "_",
)

// captionFieldSplitter splits a caption into logical fields. Fields are
// separated by a newline or by two or more whitespace characters, while single
// spaces inside a field (e.g. between a code and its title) are preserved.
var captionFieldSplitter = regexp.MustCompile(`\n+|\s{2,}`)

// generateCaption builds a copyable caption text from a Telegram caption.
// Illegal characters are replaced with "_" and "#" is removed. The caption is
// split into fields; if the same field appears more than once, only its last
// occurrence is kept, so earlier already-seen fields are dropped. The
// remaining fields are joined with a single space.
func generateCaption(caption string) string {
	if strings.TrimSpace(caption) == "" {
		return ""
	}
	normalized := captionIllegalReplacer.Replace(caption)
	normalized = strings.ReplaceAll(normalized, "#", "")

	rawFields := captionFieldSplitter.Split(normalized, -1)
	fields := make([]string, 0, len(rawFields))
	for _, field := range rawFields {
		field = strings.Join(strings.Fields(field), " ")
		if field != "" {
			fields = append(fields, field)
		}
	}
	if len(fields) == 0 {
		return ""
	}

	seen := make(map[string]struct{}, len(fields))
	keep := make([]bool, len(fields))
	for i := len(fields) - 1; i >= 0; i-- {
		if _, ok := seen[fields[i]]; ok {
			continue
		}
		seen[fields[i]] = struct{}{}
		keep[i] = true
	}

	result := make([]string, 0, len(fields))
	for i, field := range fields {
		if keep[i] {
			result = append(result, field)
		}
	}
	return strings.Join(result, " ")
}
