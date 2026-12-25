package core

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

const botGroupMemberIdentityPrefix string = "remote:"

func CreateBotGroupMemberIdentity(hostId, botId string) string {
	if hostId == "" {
		return botId
	}

	encode := func(value string) string {
		return base64.RawURLEncoding.EncodeToString([]byte(value))
	}

	return botGroupMemberIdentityPrefix + encode(hostId) + ":" + encode(botId)
}

func TryParseBotGroupMemberIdentity(memberId string) (hostId, botId string, ok bool) {
	if !strings.HasPrefix(memberId, botGroupMemberIdentityPrefix) {
		return
	}

	parts := strings.Split(memberId[len(botGroupMemberIdentityPrefix):], ":")
	if len(parts) != 2 {
		return
	}

	decode := func(value string) (string, error) {
		decoded, err := base64.RawURLEncoding.DecodeString(value)
		if err != nil {
			return "", err
		}

		return string(decoded), nil
	}
	var err error
	hostId, err = decode(parts[0])
	if err != nil {
		return
	}
	botId, err = decode(parts[1])
	if err != nil {
		return
	}

	ok = hostId != "" && botId != "" && strings.EqualFold(CreateBotGroupMemberIdentity(hostId, botId), memberId)
	return
}

// / <summary>Normalizes persisted or user-supplied values; returns <c>null</c> for default (follow each bot's own setting).</summary>
func BotGroupPermissionModeNormalize(value string) BotGroupPermissionMode {
	value = strings.TrimSpace(value)
	if value == "" {
		return BotGroupPermissionNull
	}
	switch strings.ToLower(value) {
	case "auto", "auto_approve", "autoapprove", "full", "full_access", "fullaccess", "bypass":
		return BotGroupPermissionAuto
	case "accept_edits", "acceptedits":
		return BotGroupPermissionAcceptEdits
	case "ask":
		return BotGroupPermissionAsk
	case "read_only", "readonly", "plan":
		return BotGroupPermissionReadOnly
	default:
		return BotGroupPermissionNull
	}
}

func ToAgentPermissionMode(groupPermissionMode, botPermissionMode string) string {
	effective := BotGroupPermissionModeNormalize(groupPermissionMode)
	if effective == BotGroupPermissionNull {
		effective = BotGroupPermissionModeNormalize(botPermissionMode)
	}
	switch effective {
	case BotGroupPermissionAuto:
		return PermissionModesFull
	case BotGroupPermissionAcceptEdits:
		return PermissionModesAcceptEdits
	case BotGroupPermissionAsk:
		return PermissionModesDefault
	case BotGroupPermissionReadOnly:
		return PermissionModesPlan
	default:
		return ""
	}
}

func ClipReplyForHistory(fullReply string) string {
	fullReply = strings.TrimSpace(fullReply)
	if fullReply == "" {
		return ""
	}
	if len(fullReply) <= BotGroupContextBuilderMaxSavedReplyChars {
		return fullReply
	}
	return fullReply[:BotGroupContextBuilderMaxSavedReplyChars]
}

func ExtractHandoffContent(fullReply string, mentionStartIndex int) string {
	if fullReply == "" {
		return ""
	}

	trimmed := strings.TrimSpace(fullReply)
	maxFullLength := BotGroupContextBuilderHandoffExcerptBefore + BotGroupContextBuilderHandoffExcerptAfter
	if len(trimmed) <= maxFullLength {
		return trimmed
	}
	leadingTrimmed := len(fullReply) - len(strings.TrimLeft(fullReply, "\n\r"))
	adjustedAt := min(max(mentionStartIndex-leadingTrimmed, 0), len(trimmed))
	return botGroupContextBuilderExcerpt(trimmed, adjustedAt, BotGroupContextBuilderHandoffExcerptBefore, BotGroupContextBuilderHandoffExcerptAfter)
}

func botGroupContextBuilderExcerpt(source string, at, before, after int) string {
	if source == "" {
		return ""
	}
	safeAt := min(max(at, 0), len(source))
	from := max(0, safeAt-before)
	to := min(len(source), safeAt+after)
	prefix := ""
	if from > 0 {
		prefix = "…"
	}
	suffix := ""
	if to < len(source) {
		suffix = "…"
	}
	return fmt.Sprintf("%s%s%s", prefix, source[from:to], suffix)
}

func BuildIncrementalContextJson(roomMessages []BotGroupMessage, member BotGroupMember) (string, error) {
	seenIndex := -1
	for i := len(roomMessages) - 1; i >= 0; i-- {
		turns := roomMessages[i].Turns
		for t := range turns {
			turn := turns[t]
			if strings.EqualFold(turn.ChatId, member.ChatId) && turn.Error == "" && turn.Status != BotGroupTurnFailed {
				seenIndex = i
				break
			}
		}
		if seenIndex != -1 {
			break
		}
	}
	entries := []BotGroupContextBuilderContextEntry{}
	startIndex := max(seenIndex, 0)
	for i := startIndex; i < len(roomMessages); i++ {
		message := roomMessages[i]
		if !(seenIndex != -1 && i == startIndex) {
			if message.Text != "" {
				authorKind := "bot"
				if message.IsOwner {
					authorKind = "owner"
				}
				authorName := message.AuthorBotName
				if authorName == "" {
					authorName = "Bot"
				}
				if message.IsOwner {
					authorName = "Owner"
				}
				entries = append(entries, BotGroupContextBuilderContextEntry{
					AuthorKind: authorKind,
					AuthorId:   message.AuthorBotId,
					AuthorName: authorName,
					Text:       message.Text,
				})
			}
		}
		for _, turn := range message.Turns {
			if strings.EqualFold(turn.BotId, member.BotId) {
				continue
			}
			if turn.Reply == "" {
				continue
			}
			entries = append(entries, BotGroupContextBuilderContextEntry{
				AuthorKind: "bot",
				AuthorId:   turn.BotId,
				AuthorName: turn.BotName,
				Text:       turn.Reply,
			})
		}
	}

	return FitBotGroupContextEntriesJson(entries, 0)
}

func FitBotGroupContextEntriesJson(entries []BotGroupContextBuilderContextEntry, keptTailCount int) (string, error) {
	if len(entries) == 0 {
		return "[]", nil
	}

	kept := max(0, min(keptTailCount, len(entries)))
	mandatoryStart := len(entries) - kept

	var scratch bytes.Buffer

	type span struct {
		offset int
		length int
	}
	spans := make([]span, 0, min(len(entries), 32))

	totalChars := 2 // '[' and ']'
	includedCount := 0

	// Serialize entries backwards, starting with the newest.
	for i := len(entries) - 1; i >= 0; i-- {
		offset := scratch.Len()

		data, err := json.Marshal(entries[i])
		if err != nil {
			return "", err
		}

		scratch.Write(data)

		byteLen := len(data)
		entryChars := utf8.RuneCount(data)

		addedChars := entryChars
		if includedCount > 0 {
			addedChars++ // comma
		}

		if i < mandatoryStart &&
			totalChars+addedChars > BotGroupContextBuilderMaxContextChars {
			break
		}

		spans = append(spans, span{
			offset: offset,
			length: byteLen,
		})

		totalChars += addedChars
		includedCount++
	}

	if len(spans) == 0 {
		return "[]", nil
	}

	// Calculate the final JSON byte length.
	totalBytes := 2 + len(spans) - 1

	for _, s := range spans {
		totalBytes += s.length
	}

	// Assemble the final JSON in original order.
	var output bytes.Buffer
	output.Grow(totalBytes)

	output.WriteByte('[')

	src := scratch.Bytes()

	for i := len(spans) - 1; i >= 0; i-- {
		if i < len(spans)-1 {
			output.WriteByte(',')
		}

		s := spans[i]
		output.Write(src[s.offset : s.offset+s.length])
	}

	output.WriteByte(']')

	return output.String(), nil
}

func parseEntriesJson(data string) []BotGroupContextBuilderContextEntry {
	if strings.TrimSpace(data) == "" {
		return nil
	}

	var entries []BotGroupContextBuilderContextEntry
	if err := json.Unmarshal([]byte(data), &entries); err != nil {
		return nil
	}

	for i := range entries {
		entry := &entries[i]

		if entry.AuthorKind == "" {
			entry.AuthorKind = "bot"
		}

		if entry.AuthorName == "" {
			entry.AuthorName = "Bot"
		}
	}

	return entries
}

func writeEntryUtf8(buffer *bytes.Buffer, e BotGroupContextBuilderContextEntry) {
	data, _ := json.Marshal(e)
	buffer.Write(data)
}

func utf16CharCount(data []byte) int {
	return len(utf16.Encode([]rune(string(data))))
}

func measureSingleEntryArrayChars(buffer *bytes.Buffer, authorKind, authorId, authorName, text string) int {
	buffer.Reset()
	writeEntryUtf8(buffer, BotGroupContextBuilderContextEntry{
		AuthorKind: authorKind,
		AuthorId:   authorId,
		AuthorName: authorName,
		Text:       text,
	})
	return 2 + utf16CharCount(buffer.Bytes())
}

func WithNamingReply(baseContextJson string, speaker BotGroupTurn, fullReply string, mentionStartIndex int) (string, error) {
	entries := parseEntriesJson(baseContextJson)
	before := BotGroupContextBuilderHandoffExcerptBefore
	after := BotGroupContextBuilderHandoffExcerptAfter
	text := botGroupContextBuilderExcerpt(fullReply, mentionStartIndex, before, after)
	var probeBuffer bytes.Buffer
	probeBuffer.Grow(4096)
	for measureSingleEntryArrayChars(&probeBuffer, "bot", speaker.BotId, speaker.BotName, text) > BotGroupContextBuilderMaxContextChars && (before > 64 || after > 64) {
		before /= 2
		after /= 2
		text = botGroupContextBuilderExcerpt(fullReply, mentionStartIndex, before, after)
	}

	existingIdx := slices.IndexFunc(entries, func(e BotGroupContextBuilderContextEntry) bool {
		return e.AuthorKind == "bot" && strings.EqualFold(e.AuthorId, speaker.BotId) && strings.EqualFold(e.Text, text)
	})

	if existingIdx >= 0 {
		return FitBotGroupContextEntriesJson(entries, len(entries)-existingIdx)
	}

	entries = append(entries, BotGroupContextBuilderContextEntry{
		AuthorKind: "bot",
		AuthorId:   speaker.BotId,
		AuthorName: speaker.BotName,
		Text:       text,
	})
	return FitBotGroupContextEntriesJson(entries, 1)
}

func BuildTurnPromptEnvelope(groupName, selfBotName string, memberNames []string, incrementalContextJson string, message BotGroupMessage, originalOwnerMessage *BotGroupMessage,
	activeAssignmentsBlock string,
	collabMode BotGroupCollabMode, // BotGroupCollabOrchestratorLed
) string {
	sb := strings.Builder{}
	sb.Grow(len(incrementalContextJson) + 512)

	sb.WriteString("[Octopus Bot Group: ")
	sb.WriteString(groupName)
	sb.WriteString(" | You are @")
	sb.WriteString(selfBotName)
	sb.WriteString(" | Mode: ")
	sb.WriteString(string(collabMode))
	sb.WriteString(" | Members: ")
	for i := range memberNames {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString("@")
		sb.WriteString(memberNames[i])
	}

	sb.WriteString("]\n")
	sb.WriteString("Rules: Answer concisely as your role in this group. To hand off a follow-up to another member, address them with @MemberName outside code blocks. Check <active_assignments> before dispatching so you do not duplicate active work. Do not address yourself or @everyone.\n")
	if activeAssignmentsBlock != "" {
		sb.WriteString("\n")
		sb.WriteString(activeAssignmentsBlock)
		sb.WriteString("\n")
	}

	if incrementalContextJson != "" && incrementalContextJson != "[]" {
		sb.WriteString("\n<quoted_room_history>\n")
		sb.WriteString(incrementalContextJson)
		sb.WriteString("\n</quoted_room_history>\n")
	}

	sb.WriteString("\n")
	if message.IsMentionHandoff && message.RequesterBotName != "" {
		sb.WriteString("[Handoff from @")
		sb.WriteString(message.RequesterBotName)
		sb.WriteString("]\n")
		if originalOwnerMessage != nil && originalOwnerMessage.Text != "" {
			sb.WriteString("Original owner request: ")
			sb.WriteString(originalOwnerMessage.Text)
			sb.WriteString("\n")
		}
		sb.WriteString("Read the quoted room history above (especially the message mentioning you) and respond directly.\n")
	} else {
		sb.WriteString("[Message from Owner]\n")
		sb.WriteString(message.Text)
		sb.WriteString("\n")
	}

	return strings.TrimRight(sb.String(), "\r\n")
}

type BotGroupMentionMatch string

var BotGroupMentionMember BotGroupMentionMatch = "Member"
var BotGroupMentionEveryone BotGroupMentionMatch = "Everyone"
var BotGroupMentionAmbiguous BotGroupMentionMatch = "Ambiguous"
var BotGroupMentionNone BotGroupMentionMatch = "None"

type BotGroupNamedMember struct {
	Id   string
	Name string
}

type BotGroupMention struct {
	Start   int
	End     int
	Leading bool
	Match   BotGroupMentionMatch
	Ids     []string
}

type BotGroupMentionSegment struct {
	Text      string
	IsMention bool
}

type BotGroupAudienceError string

var BotGroupAudienceNone BotGroupAudienceError = "None"
var BotGroupAudienceAmbiguousMention BotGroupAudienceError = "AmbiguousMention"
var BotGroupAudienceUnknownLeadingMention BotGroupAudienceError = "UnknownLeadingMention"
var BotGroupAudienceDefaultReplierNotMember BotGroupAudienceError = "DefaultReplierNotMember"

type BotGroupAudienceResult struct {
	BotIds             []string
	AddressedByMention bool
	Error              BotGroupAudienceError
}

func (b *BotGroupAudienceResult) IsValid() bool {
	return b.Error == BotGroupAudienceNone
}

type BotGroupReplyMention struct {
	BotId string
	Start int
}

var (
	MentionStartRegex = regexp.MustCompile(
		`(^|[^\p{L}\p{N}_.@])@`,
	)

	MentionEndRegex = regexp.MustCompile(
		`^($|[\t-\r \x{0085}\p{Z},:;!?)\]}>，。、：；！？）]|\.([\t-\r \x{0085}\p{Z}]|$))`,
	)

	LeadingGapRegex = regexp.MustCompile(
		`^[\t-\r \x{0085}\p{Z},:!?，、：]*$`,
	)

	UnknownTokenRegex = regexp.MustCompile(
		`^@[^\t-\r \x{0085}\p{Z}@]*`,
	)

	QuotedRoomHistoryRegex = regexp.MustCompile(
		`<quoted_room_history>[\s\S]*?(</quoted_room_history>|$)`,
	)

	UnaddressedProseRegex = regexp.MustCompile(
		"(?m)```[\\s\\S]*?(```|\\z)|~~~[\\s\\S]*?(~~~|\\z)|`[^`\\n]*`|^[ \\t]*>.*$|“[^”]*”|\"[^\"\\n]*\"",
	)

	FileReferenceRegex = regexp.MustCompile(
		`@"[^"\n]+"|@([\\/~]|[a-zA-Z]:[\\/])[^\t-\r \x{0085}\p{Z}]*`,
	)

	MarkdownCodeAndQuotesRegex = regexp.MustCompile(
		"(?m)```[\\s\\S]*?(```|\\z)|~~~[\\s\\S]*?(~~~|\\z)|`[^`\\n]*`|^[ \\t]*>.*$",
	)

	QuotedStringsRegex = regexp.MustCompile(
		`“[^”]*”|"[^"\n]*"`,
	)
)

func BotGroupMentionBlankMatches(text string, pattern *regexp.Regexp) string {
	if text == "" {
		return ""
	}

	return pattern.ReplaceAllStringFunc(text, func(val string) string {
		sb := &strings.Builder{}
		sb.Grow(len(val))
		for _, ch := range val {
			if ch == '\n' {
				sb.WriteRune('\n')
			} else {
				sb.WriteRune(' ')
			}
		}
		return sb.String()
	})
}

func IsReplyMentionEnd(s string) bool {
	if s == "" {
		return true
	}

	r := []rune(s)[0]

	return !unicode.IsLetter(r) &&
		!unicode.IsNumber(r) &&
		r != '_'
}

const everyoneToken = "@everyone"

func FindBotGroupMentions(text string, members []BotGroupNamedMember, everyoneIds []string, isReplyContext bool) []BotGroupMention {
	if text == "" || !strings.Contains(text, "@") {
		return []BotGroupMention{}
	}

	nameEnd := func(text string) bool {
		return MentionEndRegex.MatchString(text)
	}
	if isReplyContext {
		nameEnd = IsReplyMentionEnd
	}
	mentions := []BotGroupMention{}
	leadingEnd := 0

	matches := MentionStartRegex.FindAllStringSubmatchIndex(text, -1)

	for _, match := range matches {
		// match[0], match[1]：整个匹配的字节起止位置
		// match[2], match[3]：第一个捕获组的字节起止位置

		start := match[0]
		if match[2] >= 0 {
			start += match[3] - match[2]
		}
		if len(mentions) > 0 && start < mentions[len(mentions)-1].End {
			continue
		}

		rest := text[start:]
		leading := false
		if leadingEnd >= 0 && leadingEnd <= start {
			leading = LeadingGapRegex.MatchString(text[leadingEnd:start])
		}

		matchedMembers := []BotGroupNamedMember{}
		longest := 0
		for _, member := range members {
			if member.Name == "" {
				continue
			}
			nameLen := len(member.Name)
			if len(rest) < 1+nameLen {
				continue
			}
			if rest[1:] != member.Name {
				continue
			}

			if !nameEnd(rest[(1 + nameLen):]) {
				continue
			}

			if nameLen > longest {
				longest = nameLen
				matchedMembers = []BotGroupNamedMember{}
				matchedMembers = append(matchedMembers, member)
			} else if nameLen == longest {
				matchedMembers = append(matchedMembers, member)
			}
		}

		isBroadcast := strings.HasPrefix(rest, everyoneToken) && nameEnd(rest[len(everyoneToken):])
		clash := isBroadcast && longest == len(everyoneToken)-1

		var mention BotGroupMention
		if isBroadcast && len(matchedMembers) == 0 {
			mention = BotGroupMention{
				Start:   start,
				End:     start + len(everyoneToken),
				Leading: leading,
				Match:   BotGroupMentionEveryone,
				Ids:     everyoneIds,
			}
		} else if len(matchedMembers) > 0 {
			matchKind := BotGroupMentionMember
			if len(matchedMembers) > 1 || clash {
				matchKind = BotGroupMentionAmbiguous
			}
			ids := []string{}
			for _, v := range matchedMembers {
				ids = append(ids, v.Id)
			}
			mention = BotGroupMention{
				Start:   start,
				End:     start + 1 + longest,
				Leading: leading,
				Match:   matchKind,
				Ids:     ids,
			}
		} else {
			unknownMatch := UnknownTokenRegex.FindStringSubmatch(rest)
			lenght := 1
			if len(unknownMatch) > 0 {
				lenght = len(unknownMatch)
			}
			mention = BotGroupMention{
				Start:   start,
				End:     start + lenght,
				Leading: leading,
				Match:   BotGroupMentionNone,
			}
		}

		mentions = append(mentions, mention)
		if leading {
			leadingEnd = mention.End
		} else {
			leadingEnd = -1
		}
	}
	return mentions
}

func resolveReplyModeFallback(replyMode BotGroupReplyMode, everyone []string, strictDefaultBot bool) BotGroupAudienceResult {
	switch replyMode.Kind {
	case BotGroupReplyModeAll:
		return BotGroupAudienceResult{
			BotIds: everyone,
		}
	case BotGroupReplyModeBot:
		if replyMode.BotId != "" && slices.Contains(everyone, replyMode.BotId) {
			return BotGroupAudienceResult{
				BotIds: []string{replyMode.BotId},
			}
		}
		if strictDefaultBot {
			return BotGroupAudienceResult{
				BotIds: []string{},
				Error:  BotGroupAudienceDefaultReplierNotMember,
			}
		}
		return BotGroupAudienceResult{
			BotIds: []string{},
		}
	default:
		return BotGroupAudienceResult{
			BotIds: []string{},
		}
	}
}

func ResolveAudience(text string, replyMode BotGroupReplyMode, members []BotGroupNamedMember) BotGroupAudienceResult {
	masked := BotGroupMentionBlankMatches(BotGroupMentionBlankMatches(text, FileReferenceRegex), UnaddressedProseRegex)
	everyone := []string{}
	for _, v := range members {
		everyone = append(everyone, v.Id)
	}

	mentions := FindBotGroupMentions(masked, members, everyone, false)

	hasAmbiguous := false
	hasUnknownLeadingMention := false
	for _, v := range mentions {
		if v.Match == BotGroupMentionAmbiguous {
			hasAmbiguous = true
			break
		}
	}
	if hasAmbiguous {
		return BotGroupAudienceResult{
			AddressedByMention: true,
			Error:              BotGroupAudienceAmbiguousMention,
		}
	}

	for _, v := range mentions {
		if v.Leading && v.Match == BotGroupMentionNone {
			hasUnknownLeadingMention = true
			break
		}
	}
	if hasUnknownLeadingMention {
		return BotGroupAudienceResult{
			AddressedByMention: true,
			Error:              BotGroupAudienceUnknownLeadingMention,
		}
	}
	targets := make([]string, 0)
	seen := make(map[string]struct{})

	for _, v := range mentions {
		for _, id := range v.Ids {
			if _, ok := seen[id]; ok {
				continue
			}

			seen[id] = struct{}{}
			targets = append(targets, id)
		}
	}

	if len(targets) > 0 {
		return BotGroupAudienceResult{
			BotIds:             targets,
			AddressedByMention: true,
		}
	}

	return resolveReplyModeFallback(replyMode, everyone, true)
}

func ResolveDraftAudience(draft string, replyMode BotGroupReplyMode, members []BotGroupNamedMember) BotGroupAudienceResult {
	masked := BotGroupMentionBlankMatches(BotGroupMentionBlankMatches(draft, FileReferenceRegex), UnaddressedProseRegex)
	everyone := []string{}
	for _, v := range members {
		everyone = append(everyone, v.Id)
	}
	mentions := []BotGroupMention{}
	for _, v := range FindBotGroupMentions(masked, members, everyone, false) {
		if !(v.Match == BotGroupMentionNone && v.End == len(masked)) {
			mentions = append(mentions, v)
		}
	}

	hasAmbiguousMention := false
	hasUnknownLeadingMention := false
	for _, v := range mentions {
		if v.Match == BotGroupMentionAmbiguous {
			hasAmbiguousMention = true
			break
		}
	}
	if hasAmbiguousMention {
		return BotGroupAudienceResult{
			AddressedByMention: true,
			Error:              BotGroupAudienceAmbiguousMention,
		}
	}

	for _, v := range mentions {
		if v.Leading && v.Match == BotGroupMentionNone {
			hasUnknownLeadingMention = true
			break
		}
	}
	if hasUnknownLeadingMention {
		return BotGroupAudienceResult{
			AddressedByMention: true,
			Error:              BotGroupAudienceUnknownLeadingMention,
		}
	}
	targets := make([]string, 0)
	seen := make(map[string]struct{})

	for _, v := range mentions {
		for _, id := range v.Ids {
			if _, ok := seen[id]; ok {
				continue
			}

			seen[id] = struct{}{}
			targets = append(targets, id)
		}
	}

	if len(targets) > 0 {
		return BotGroupAudienceResult{
			BotIds:             targets,
			AddressedByMention: true,
		}
	}

	return resolveReplyModeFallback(replyMode, everyone, false)
}

func ExtractReplyMentions(replyMarkdown string, members []BotGroupNamedMember, speakerBotId string) []BotGroupReplyMention {
	if replyMarkdown == "" || !strings.Contains(replyMarkdown, "@") {
		return []BotGroupReplyMention{}
	}

	masked := BotGroupMentionBlankMatches(replyMarkdown, QuotedRoomHistoryRegex)
	masked = BotGroupMentionBlankMatches(masked, MarkdownCodeAndQuotesRegex)
	masked = BotGroupMentionBlankMatches(masked, FileReferenceRegex)
	masked = BotGroupMentionBlankMatches(masked, QuotedStringsRegex)

	everyone := []string{}
	for _, v := range members {
		everyone = append(everyone, v.Id)
	}

	mentions := FindBotGroupMentions(masked, members, everyone, true)
	result := []BotGroupReplyMention{}
	seen := make(map[string]struct{})
	for _, mention := range mentions {
		if mention.Match != BotGroupMentionMember || len(mention.Ids) != 1 {
			continue
		}
		targetId := mention.Ids[0]
		if strings.EqualFold(targetId, speakerBotId) {
			continue
		}

		if _, ok := seen[targetId]; !ok {
			result = append(result, BotGroupReplyMention{
				BotId: targetId,
				Start: mention.Start,
			})
		}
	}
	return result
}

func SplitDisplaySegments(text string, memberNames []string, includeEveryone *bool) []BotGroupMentionSegment {
	if text == "" {
		return []BotGroupMentionSegment{}
	}
	if includeEveryone == nil {
		includeEveryone = new(true)
	}

	names := []BotGroupNamedMember{}
	seen := make(map[string]struct{})

	for _, id := range memberNames {
		if _, ok := seen[id]; ok {
			continue
		}

		seen[id] = struct{}{}
		names = append(names, BotGroupNamedMember{
			Id:   id,
			Name: id,
		})
	}

	mentions := FindBotGroupMentions(text, names, nil, false)
	segments := []BotGroupMentionSegment{}
	cursor := 0
	for _, m := range mentions {
		if m.Match == BotGroupMentionNone || (m.Match == BotGroupMentionEveryone && !*includeEveryone) {
			continue
		}
		if m.Start > cursor {
			segments = append(segments, BotGroupMentionSegment{
				Text: text[cursor:m.Start],
			})
		}

		segments = append(segments, BotGroupMentionSegment{
			Text:      text[cursor:m.Start],
			IsMention: true,
		})
		cursor = m.End
	}
	if cursor < len(text) {
		segments = append(segments, BotGroupMentionSegment{
			Text: text[cursor:],
		})
	}
	return segments
}

func PrependReplyMention(botId, draft string, members []BotGroupNamedMember) string {
	var bot *BotGroupNamedMember
	for _, v := range members {
		if strings.EqualFold(v.Id, botId) {
			bot = &v
			break
		}
	}

	if bot == nil {
		return draft
	}
	prefix := fmt.Sprintf("@%s ", bot.Name)
	if strings.HasPrefix(draft, prefix) {
		return draft
	}
	return prefix + draft
}

type AssignmentEntry struct {
	BotId             string
	BotName           string
	Status            BotGroupTurnStatus
	VerificationState BotGroupTurnVerificationState
	WorkItemId        string
	LastActivityAt    *time.Time
	Summary           string
}

// Formats a compact `<active_assignments>` block summarizing in-progress turns
// and recent deliveries so the orchestrator avoids redundant re-dispatch
func BuildActiveAssignmentsBlock(assignments []AssignmentEntry) string {
	if len(assignments) == 0 {
		return ""
	}

	sb := &strings.Builder{}
	sb.Grow(len(assignments)*96 + 64)
	sb.WriteString("<active_assignments>")
	for _, entry := range assignments {
		sb.WriteString("- @")
		sb.WriteString(entry.BotName)
		sb.WriteString(": ")
		sb.WriteString(string(entry.Status))
		if entry.VerificationState != BotGroupTurnVerificationNone {
			sb.WriteString(" (")
			sb.WriteString(string(entry.VerificationState))
			sb.WriteString(")")
		}
		if entry.WorkItemId != "" {
			sb.WriteString(" [work_item=")
			sb.WriteString(entry.WorkItemId)
			sb.WriteByte(']')
		}
		if entry.LastActivityAt != nil {
			sb.WriteString(" last=")
			sb.WriteString(entry.LastActivityAt.Format("20060102"))
		}
		if entry.Summary != "" {
			sb.WriteString(" — ")
			sb.WriteString(entry.Summary)
		}
		sb.WriteString("\r\n")
	}
	sb.WriteString("</active_assignments>")
	return sb.String()
}
