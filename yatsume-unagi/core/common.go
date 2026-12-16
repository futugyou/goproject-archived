package core

import (
	"fmt"
	"regexp"
	"strings"
)

var OctopusUriWithPayloadRegex = regexp.MustCompile(`(?i)\boctopus://([a-z0-9._-]+(?:/[a-z0-9._~:/@!$&'()*+,;=%-]*)?)([?#][^\s"'<>]+)`)

const DeepLinkRedactedMarker string = "[REDACTED]"

func DeepLinkRedactText(text string) string {
	if text == "" {
		return ""
	}
	if !strings.Contains(text, "octopus://") {
		return text
	}
	return OctopusUriWithPayloadRegex.ReplaceAllStringFunc(text, func(match string) string {
		sub := OctopusUriWithPayloadRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		return fmt.Sprintf("octopus://%s%s%s", sub[1], sub[2], DeepLinkRedactedMarker)
	})
}
