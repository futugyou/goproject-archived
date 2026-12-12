package core

import "strings"

func FormatShortBranchName(branch string) string {
	if branch == "" {
		return ""
	}

	trimmed := strings.TrimSpace(branch)
	var collabPrefix = "collab/"
	if strings.HasPrefix(trimmed, collabPrefix) && len(trimmed) > len(collabPrefix) {
		return trimmed[len(collabPrefix):]
	}
	return trimmed
}
