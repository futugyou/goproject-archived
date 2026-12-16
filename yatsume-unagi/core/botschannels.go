package core

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"math"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf16"

	"github.com/google/uuid"
)

type ChannelPermission string

const ChannelPermissionReadOnly ChannelPermission = "read_only"
const ChannelPermissionAsk ChannelPermission = "ask"
const ChannelPermissionAuto ChannelPermission = "auto"

func ChannelPermissionNormalize(value string) ChannelPermission {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "read_only", "readonly", "plan":
		return ChannelPermissionReadOnly
	case "auto", "full":
		return ChannelPermissionAuto
	default:
		return ChannelPermissionAsk
	}
}

type ChannelGroupPolicy string

const ChannelGroupMention ChannelGroupPolicy = "mention"
const ChannelGroupAll ChannelGroupPolicy = "all"
const ChannelGroupOff ChannelGroupPolicy = "off"

func ChannelGroupPolicyNormalize(value string) ChannelGroupPolicy {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "all":
		return ChannelGroupAll
	case "off", "none", "disabled":
		return ChannelGroupOff
	default:
		return ChannelGroupMention
	}
}

type ChannelThreadScope string

const ChannelThreadPerThread ChannelThreadScope = "per_thread"
const ChannelThreadPerGroup ChannelThreadScope = "per_group"

func ChannelThreadScopeNormalize(value string) ChannelThreadScope {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "group", "per_group":
		return ChannelThreadPerGroup
	default:
		return ChannelThreadPerThread
	}
}

type ChannelStreamMode string

const ChannelStreamAuto ChannelStreamMode = "auto"
const ChannelStreamNative ChannelStreamMode = "native"
const ChannelStreamDraft ChannelStreamMode = "draft"
const ChannelStreamEdit ChannelStreamMode = "edit"
const ChannelStreamBlocks ChannelStreamMode = "blocks"
const ChannelStreamFinal ChannelStreamMode = "final"

func ChannelStreamModeNormalize(value string) ChannelStreamMode {
	switch ChannelStreamMode(strings.ToLower(strings.TrimSpace(value))) {
	case ChannelStreamAuto:
		return ChannelStreamAuto
	case ChannelStreamNative:
		return ChannelStreamNative
	case ChannelStreamDraft:
		return ChannelStreamDraft
	case ChannelStreamEdit:
		return ChannelStreamEdit
	case ChannelStreamBlocks:
		return ChannelStreamBlocks
	case ChannelStreamFinal:
		return ChannelStreamFinal
	default:
		return ChannelStreamAuto
	}
}

type ChannelProgressMode string

const ChannelProgressQuiet ChannelProgressMode = "quiet"
const ChannelProgressStatus ChannelProgressMode = "status"
const ChannelProgressVerbose ChannelProgressMode = "verbose"

func ChannelProgressModeNormalize(value string) ChannelProgressMode {
	switch ChannelProgressMode(strings.ToLower(strings.TrimSpace(value))) {
	case ChannelProgressQuiet:
		return ChannelProgressQuiet
	case ChannelProgressVerbose:
		return ChannelProgressVerbose
	default:
		return ChannelProgressStatus
	}
}

type ChannelTextFormat string

const ChannelTextPlain ChannelTextFormat = "plain"
const ChannelTextMarkdown ChannelTextFormat = "markdown"
const ChannelTextTelegramHtml ChannelTextFormat = "telegram-html"
const ChannelTextLarkMd ChannelTextFormat = "lark-md"
const ChannelTextDingTalkMd ChannelTextFormat = "dingtalk-md"
const ChannelTextWeComMd ChannelTextFormat = "wecom-md"
const ChannelTextSlackMrkdwn ChannelTextFormat = "slack-mrkdwn"
const ChannelTextCustom ChannelTextFormat = "custom"

func ChannelTextFormatNormalize(value string) ChannelTextFormat {
	switch ChannelTextFormat(strings.ToLower(strings.TrimSpace(value))) {
	case ChannelTextPlain:
		return ChannelTextPlain
	case ChannelTextTelegramHtml:
		return ChannelTextTelegramHtml
	case ChannelTextLarkMd:
		return ChannelTextLarkMd
	case ChannelTextDingTalkMd:
		return ChannelTextDingTalkMd
	case ChannelTextWeComMd:
		return ChannelTextWeComMd
	case ChannelTextSlackMrkdwn:
		return ChannelTextSlackMrkdwn
	case ChannelTextCustom:
		return ChannelTextCustom
	default:
		return ChannelTextMarkdown
	}
}

type ChannelProactiveMode string

const ChannelProactiveAny ChannelProactiveMode = "any"
const ChannelProactiveWindow ChannelProactiveMode = "window"
const ChannelProactiveReplyOnly ChannelProactiveMode = "reply-only"

type ChannelDeliveryReceipt string

const ChannelDeliveryConfirmed ChannelDeliveryReceipt = "confirmed"
const ChannelDeliveryBestEffort ChannelDeliveryReceipt = "best-effort"

type ChannelConnectionState string

const ChannelConnectionOffline ChannelConnectionState = "offline"
const ChannelConnectionConnecting ChannelConnectionState = "connecting"
const ChannelConnectionOnline ChannelConnectionState = "online"
const ChannelConnectionNeedsLogin ChannelConnectionState = "needs_login"
const ChannelConnectionConflict ChannelConnectionState = "conflict"
const ChannelConnectionError ChannelConnectionState = "error"
const ChannelConnectionPaused ChannelConnectionState = "paused"
const ChannelConnectionDeviceOffline ChannelConnectionState = "device_offline"

type BotChannelBinding struct {
	//   static string NewId() => "ch_" + Guid.NewGuid().ToString("N")[..8];

	Id                  string //uuid
	ProviderId          string
	DisplayName         string
	AccountId           string
	Enabled             bool // true;
	Access              ChannelAccess
	Routing             ChannelRouting
	Delivery            ChannelDelivery
	Permission          ChannelPermission //ChannelPermissionAsk;
	Settings            map[string]json.RawMessage
	DailyTurnLimit      int       //200;
	CreatedAt           time.Time //now
	RefinedCapabilities *ChannelCapabilities
	TargetGroupId       string
	WebhookEnabled      bool
}

func DefaultBotChannelBinding() *BotChannelBinding {
	uid := func() string {
		rawUUID := uuid.New().String()
		return "ch_" + strings.ReplaceAll(rawUUID, "-", "")[:8]
	}

	return &BotChannelBinding{Id: uid(), Enabled: true, DailyTurnLimit: 200, CreatedAt: time.Now()}
}

type ChannelIdentity struct {
	Id      string
	Name    string
	Handle  string
	AddedAt time.Time //now
}

func (c *ChannelIdentity) DisplayLabel() string {
	if c.Name != "" {
		return c.Name
	}
	if c.Handle != "" {
		return c.Handle
	}

	return c.Id
}

type ChannelPendingRequest struct {
	Code            string
	Sender          ChannelIdentity
	ConversationKey string
	SampleMessage   string
	CreatedAt       time.Time
	ExpiresAt       time.Time
}

func DefaultChannelPendingRequest() *ChannelPendingRequest {
	now := time.Now()
	return &ChannelPendingRequest{
		CreatedAt: now,
		ExpiresAt: now.Add(time.Hour),
	}
}

const ChannelAccessMaxPendingRequests int = 3

type ChannelAccess struct {
	Owners          []ChannelIdentity
	Allowed         []ChannelIdentity
	AllowedGroups   []string
	GroupPolicy     ChannelGroupPolicy // ChannelGroupMention;
	PendingRequests []ChannelPendingRequest
}

func (c *ChannelAccess) IsOwner(senderId string) bool {
	if senderId == "" {
		return false
	}
	for _, v := range c.Owners {
		if strings.EqualFold(v.Id, senderId) {
			return true
		}
	}
	return false
}

func (c *ChannelAccess) IsAllowed(senderId string) bool {
	if senderId == "" {
		return false
	}
	for _, v := range c.Allowed {
		if strings.EqualFold(v.Id, senderId) {
			return true
		}
	}
	return false
}

func (c *ChannelAccess) IsGroupAllowed(groupKey string) bool {
	if len(c.AllowedGroups) == 0 {
		return true
	}
	if groupKey == "" {
		return false
	}
	for _, v := range c.AllowedGroups {
		if strings.EqualFold(v, groupKey) {
			return true
		}
	}
	return false
}

type ChannelRouting struct {
	OwnerDmToHome       bool               // true;
	ThreadScope         ChannelThreadScope //= ChannelThreadPerThread;
	OfflineCatchUpHours int                // 2;
}

func DefaultChannelRouting() *ChannelRouting {
	return &ChannelRouting{
		OwnerDmToHome:       true,
		ThreadScope:         ChannelThreadPerThread,
		OfflineCatchUpHours: 2,
	}
}

type ChannelDelivery struct {
	StreamMode         ChannelStreamMode   //ChannelStreamAuto;
	GroupStreamMode    ChannelStreamMode   // ChannelStreamAuto;
	Progress           ChannelProgressMode // ChannelProgressStatus;
	LongReplyAsFile    bool                // true;
	AckReaction        bool                // true;
	MergeWindowMs      int                 //1500;
	SyncDesktopReplies bool
}

func DefaultChannelDelivery() *ChannelDelivery {
	return &ChannelDelivery{
		StreamMode:      ChannelStreamAuto,
		GroupStreamMode: ChannelStreamAuto,
		Progress:        ChannelProgressStatus,
		LongReplyAsFile: true,
		AckReaction:     true,
		MergeWindowMs:   1500,
	}
}

type ChannelCapabilities struct {
	Conversations    []string
	Ingress          string
	Text             ChannelTextCapabilities
	Streaming        ChannelStreamingCapabilities
	DeliveryReceipts ChannelDeliveryReceipt
	AckDeadlineMs    int
	Typing           bool
	Edit             bool
	Delete           bool
	ReplyTo          bool
	Reactions        bool
	Buttons          ChannelButtonCapabilities
	Media            ChannelMediaCapabilities
	Voice            string
	Mentions         bool
	Proactive        ChannelProactiveMode
	ReplyWindowSec   int
}

func DefaultChannelCapabilities() *ChannelCapabilities {
	return &ChannelCapabilities{
		Conversations:    []string{"dm", "group"},
		Ingress:          "poll",
		DeliveryReceipts: ChannelDeliveryConfirmed,
		AckDeadlineMs:    3000,
		Voice:            "none",
		Proactive:        ChannelProactiveAny,
	}
}

func (c *ChannelCapabilities) Clone() *ChannelCapabilities {
	if c == nil {
		return nil
	}
	cp := *c
	if len(c.Conversations) > 0 {
		cp.Conversations = slices.Clone(c.Conversations)
	}
	return &cp
}

type ChannelTextCapabilities struct {
	Format    ChannelTextFormat // ChannelTextMarkdown;
	MaxLength int               // 4096;
}

func DefaultChannelTextCapabilities() *ChannelTextCapabilities {
	return &ChannelTextCapabilities{
		Format:    ChannelTextMarkdown,
		MaxLength: 4096,
	}
}

type ChannelStreamingCapabilities struct {
	Mode               string //"none";
	Update             string //"full";
	MinIntervalMs      int    // 1000;
	GroupMinIntervalMs int    // 3000;
	MaxUpdates         int    // 200;
	MaxDurationSec     int    // 540;
	IdleExpireSec      int
}

func DefaultChannelStreamingCapabilities() *ChannelStreamingCapabilities {
	return &ChannelStreamingCapabilities{
		Mode:               "none",
		Update:             "full",
		MinIntervalMs:      1000,
		GroupMinIntervalMs: 3000,
		MaxUpdates:         200,
		MaxDurationSec:     540,
	}
}

type ChannelButtonCapabilities struct {
	Callback  bool
	MaxPerRow int // 3;
}

type ChannelMediaCapabilities struct {
	Inbound          []string
	Outbound         []string
	MaxUploadBytes   int64
	MaxDownloadBytes int64
}

func (c *ChannelMediaCapabilities) SupportsOutboundFiles() bool {
	return slices.Contains(c.Outbound, "file")
}

func (c *ChannelMediaCapabilities) SupportsOutboundImages() bool {
	return slices.Contains(c.Outbound, "image")
}

type BotChannelStateDocument struct {
	Version         int //1;
	BindingId       string
	Conversations   []ChannelConversation
	DedupEntries    []ChannelDedupEntry
	PendingOutbound []ChannelPendingOutbound
	PluginState     map[string]json.RawMessage
	AuditLog        []ChannelAuditEntry
	DailyTurnDate   string
	DailyTurnCount  int
}

func (b *BotChannelStateDocument) Clone() *BotChannelStateDocument {
	if b == nil {
		return nil
	}
	cp := *b
	if len(b.Conversations) > 0 {
		cp.Conversations = slices.Clone(b.Conversations)
	}
	if len(b.DedupEntries) > 0 {
		cp.DedupEntries = slices.Clone(b.DedupEntries)
	}
	if len(b.PendingOutbound) > 0 {
		cp.PendingOutbound = slices.Clone(b.PendingOutbound)
	}
	if len(b.AuditLog) > 0 {
		cp.AuditLog = slices.Clone(b.AuditLog)
	}
	if len(b.PluginState) > 0 {
		cp.PluginState = maps.Clone(b.PluginState)
	}
	return &cp
}

type ChannelConversation struct {
	Key           string
	Type          string // "dm";
	Title         string
	ChatId        string
	LastInboundAt time.Time
}

type ChannelDedupEntry struct {
	Id     string
	SeenAt time.Time
}

type ChannelPendingOutbound struct {
	OperationId       string
	ConversationKey   string
	ReplyToMessageId  string
	Text              string
	FilePath          string
	FileCaption       string
	CreatedAt         time.Time
	Attempts          int
	LastError         string
	NextRetryAt       *time.Time
	FailedPermanently bool
}

type ChannelAuditEntry struct {
	Timestamp       time.Time
	Kind            string
	Summary         string
	ConversationKey string
	SenderId        string
	IsError         bool
}

type BotShareChannelDto struct {
	ProviderId  string
	DisplayName string
	Permission  ChannelPermission  // ChannelPermissionAsk;
	GroupPolicy ChannelGroupPolicy // ChannelGroupMention;
}

type ChannelCommandKind string

var ChannelCommandNone ChannelCommandKind = "None"
var ChannelCommandNew ChannelCommandKind = "New"
var ChannelCommandStop ChannelCommandKind = "Stop"
var ChannelCommandStatus ChannelCommandKind = "Status"
var ChannelCommandHelp ChannelCommandKind = "Help"
var ChannelCommandPair ChannelCommandKind = "Pair"
var ChannelCommandApprove ChannelCommandKind = "Approve"
var ChannelCommandDeny ChannelCommandKind = "Deny"

type ChannelParsedCommand struct {
	Kind           ChannelCommandKind
	Argument       string
	ApprovalNumber int
}

var ChannelParsedCommandNone = ChannelParsedCommand{Kind: ChannelCommandNone}

func (c *ChannelParsedCommand) IsCommand() bool { return ChannelCommandNone != c.Kind }

func ChannelCommandParse(text, botHandle string) ChannelParsedCommand {
	text = strings.TrimSpace(text)
	if text == "" {
		return ChannelParsedCommandNone
	}

	if !strings.HasPrefix(text, "/") {
		return ChannelParsedCommandNone
	}

	firstSpace := strings.IndexAny(text, " \t\r\n")
	rest := ""
	if firstSpace >= 0 {
		text = text[:firstSpace]
		rest = strings.TrimSpace(text[firstSpace+1:])
	}

	atIdx := strings.Index(text, "@")
	if atIdx > 0 {
		targetHandle := strings.TrimSpace(text[atIdx+1:])
		if botHandle != "" {
			expected := strings.TrimLeft(strings.TrimSpace(botHandle), "@")
			if expected != "" && !strings.EqualFold(targetHandle, expected) {
				return ChannelParsedCommandNone
			}
		}
	}
	cmd := text
	if atIdx > 0 {
		cmd = text[:atIdx]
	}

	var tryParseApprovalNumber = func(arg string) (ok bool, number int) {
		if arg == "" {
			return
		}
		token, _, _ := strings.Cut(arg, " \t")
		token = strings.TrimPrefix(token, "#")
		number, err := strconv.Atoi(token)
		if err != nil || number <= 0 {
			return
		}
		ok = true
		return
	}

	cmd = strings.ToLower(cmd)
	switch cmd {
	case "/new":
		return ChannelParsedCommand{Kind: ChannelCommandNew, Argument: rest}
	case "/stop":
		return ChannelParsedCommand{Kind: ChannelCommandStop}
	case "/status":
		return ChannelParsedCommand{Kind: ChannelCommandStatus}
	case "/help":
		return ChannelParsedCommand{Kind: ChannelCommandHelp}
	case "/pair":
		return ChannelParsedCommand{Kind: ChannelCommandPair, Argument: rest}
	case "/start":
		if strings.HasPrefix(rest, "pair-") {
			code := strings.TrimSpace(rest[5:])
			return ChannelParsedCommand{Kind: ChannelCommandPair, Argument: code}
		}
		return ChannelParsedCommandNone
	case "/y":
		ok, approveNum := tryParseApprovalNumber(rest)
		if ok {
			return ChannelParsedCommand{Kind: ChannelCommandApprove, Argument: rest, ApprovalNumber: approveNum}
		}
		return ChannelParsedCommand{Kind: ChannelCommandApprove, Argument: rest}
	case "/n":
		ok, denyNum := tryParseApprovalNumber(rest)
		if ok {
			return ChannelParsedCommand{Kind: ChannelCommandDeny, Argument: rest, ApprovalNumber: denyNum}
		}
		return ChannelParsedCommand{Kind: ChannelCommandDeny, Argument: rest}
	default:
		return ChannelParsedCommandNone
	}
}

type ChannelDeliveryModeOption struct {
	Mode           ChannelStreamMode
	Supported      bool
	Recommended    bool
	DisabledReason string
}

var orderedModes = []ChannelStreamMode{
	ChannelStreamNative,
	ChannelStreamDraft,
	ChannelStreamEdit,
	ChannelStreamBlocks,
	ChannelStreamFinal,
}

func IsChannelDeliveryModeSupported(capabilities *ChannelCapabilities, mode ChannelStreamMode, isGroup bool) bool {
	if capabilities == nil {
		capabilities = DefaultChannelCapabilities()
	}

	streamingMode := strings.ToLower(capabilities.Streaming.Mode)
	if streamingMode == "" {
		streamingMode = "none"
	}

	switch mode {
	case ChannelStreamNative:
		return streamingMode == string(ChannelStreamNative)
	case ChannelStreamDraft:
		return !isGroup && streamingMode == string(ChannelStreamDraft)
	case ChannelStreamEdit:
		return capabilities.Edit || streamingMode == string(ChannelStreamEdit)
	default:
		return true
	}
}

func GetChannelDeliveryDisabledReason(capabilities *ChannelCapabilities, mode ChannelStreamMode, isGroup bool) string {
	if IsChannelDeliveryModeSupported(capabilities, mode, isGroup) {
		return ""
	}
	switch mode {
	case ChannelStreamNative:
		return "Platform does not support native streaming cards."
	case ChannelStreamDraft:
		if isGroup {
			return "Draft streaming is only supported in direct messages."
		}
		return "Platform does not support draft streaming."
	case ChannelStreamEdit:
		return "Platform does not support editing sent messages."
	default:
		return "Unsupported by this platform."
	}
}

func ResolveChannelStream(capabilities *ChannelCapabilities, delivery *ChannelDelivery, isGroup bool) ChannelStreamMode {
	value := ""
	if delivery != nil {
		if isGroup {
			value = string(delivery.GroupStreamMode)
		} else {
			value = string(delivery.StreamMode)
		}
	}
	requested := ChannelStreamModeNormalize(value)
	if requested == ChannelStreamAuto {
		return resolveAuto(capabilities, isGroup)
	}

	if IsChannelDeliveryModeSupported(capabilities, requested, isGroup) {
		return requested
	}

	// Degrade downward from requested mode to the first supported mode.
	var idx = slices.Index(orderedModes, requested)
	if idx < 0 {
		idx = 0
	}
	for i := idx + 1; i < len(orderedModes); i++ {
		if IsChannelDeliveryModeSupported(capabilities, orderedModes[i], isGroup) {
			return orderedModes[i]
		}
	}
	return ChannelStreamFinal
}

func resolveAuto(capabilities *ChannelCapabilities, isGroup bool) ChannelStreamMode {
	dmMode := resolveFirstSupported(capabilities, false)
	if !isGroup {
		return dmMode
	}

	// Group rule: native does NOT degrade (in-place card update avoids spamming).
	if dmMode == ChannelStreamNative {
		return ChannelStreamNative
	}

	// All other modes degrade one notch in groups (e.g. Telegram draft -> edit, edit -> blocks, blocks -> final).
	dmIdx := slices.Index(orderedModes, dmMode)
	if dmIdx < 0 {
		return ChannelStreamFinal
	}
	for i := dmIdx + 1; i < len(orderedModes); i++ {
		if IsChannelDeliveryModeSupported(capabilities, orderedModes[i], true) {
			return orderedModes[i]
		}
	}
	return ChannelStreamFinal
}

func resolveFirstSupported(capabilities *ChannelCapabilities, isGroup bool) ChannelStreamMode {
	for _, mode := range orderedModes {
		if IsChannelDeliveryModeSupported(capabilities, mode, isGroup) {
			return mode
		}
	}
	return ChannelStreamFinal
}

func GetChannelDeliveryModeOptions(capabilities *ChannelCapabilities, isGroup bool) []ChannelDeliveryModeOption {
	recommended := resolveAuto(capabilities, isGroup)
	list := make([]ChannelDeliveryModeOption, len(orderedModes))
	for i, mode := range orderedModes {
		supported := IsChannelDeliveryModeSupported(capabilities, mode, isGroup)
		option := ChannelDeliveryModeOption{
			Mode:        mode,
			Supported:   supported,
			Recommended: supported && mode == recommended,
		}
		if !supported {
			option.DisabledReason = GetChannelDeliveryDisabledReason(capabilities, mode, isGroup)
		}
		list[i] = option
	}
	return list
}

var (
	HeadingRegex          = regexp.MustCompile(`^(\s*)(#{1,6})\s+(.+?)\s*#*\s*$`)
	TableSeparatorRegex   = regexp.MustCompile(`^\s*\|?[\s:\-]+\|[\s:\-|]*$`)
	CodeFenceOpenRegex    = regexp.MustCompile("^\\s*```([A-Za-z0-9_+\\-.#]*)\\s*$")
	CodeFenceCloseRegex   = regexp.MustCompile("^\\s*```\\s*$")
	InlineCodeRegex       = regexp.MustCompile("`([^`\\r\\n]+)`")
	MarkdownLinkRegex     = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	BoldRegex             = regexp.MustCompile(`\*\*(.+?)\*\*|__(.+?)__`)
	StrikeRegex           = regexp.MustCompile(`~~(.+?)~~`)
	ItalicStarRegex       = regexp.MustCompile(`(^|[^*])\*([^\s*](?:.*?[^\s*])?)\*([^*]|$)`)
	ItalicUnderscoreRegex = regexp.MustCompile(`(^|[^A-Za-z0-9_])_([^\s_](?:.*?[^\s_])?)_([^A-Za-z0-9_]|$)`)
)

func ChannelMarkdownConvert(markdown, format string) string {
	if markdown == "" {
		return ""
	}

	replacer := strings.NewReplacer("\r\n", "\n", "\r", "\n")
	normalized := replacer.Replace(markdown)
	fmt := ChannelTextFormatNormalize(format)

	switch fmt {
	case ChannelTextPlain:
		return convertToPlain(normalized)
	case ChannelTextTelegramHtml:
		return convertToTelegramHtml(normalized)
	case ChannelTextLarkMd:
		return convertToLarkMd(normalized)
	case ChannelTextDingTalkMd:
		return convertToDingTalkMd(normalized)
	case ChannelTextWeComMd:
		return convertToWeComMd(normalized)
	case ChannelTextSlackMrkdwn:
		return convertToSlackMrkdwn(normalized)
	default:
		return convertToNormalizedMarkdown(normalized)
	}
}

func convertToLarkMd(input string) string {
	// Lark/Feishu CardKit markdown supports **bold**, *italic*, ~~strike~~, `code`, fenced code, [text](url),
	// but headings and GFM tables are safer downgraded to bold and key-value lists.
	return convertToNormalizedMarkdown(input)
}

func appendLine(sb *strings.Builder, line string) {
	if sb.Len() > 0 {
		sb.WriteString("\n")
	}
	sb.WriteString(line)
	sb.WriteString("\n")
}

func splitTableRow(line string) []string {
	trimmed := strings.TrimSpace(line)
	trimmed = strings.TrimPrefix(trimmed, "|")
	trimmed = strings.TrimSuffix(trimmed, "|")
	cells := strings.Split(trimmed, "|")
	result := make([]string, len(cells))
	for i, cell := range cells {
		result[i] = strings.TrimSpace(cell)
	}
	return result
}

func tryConsumeTable(lines []string, index int) (ok bool, idx int, headers []string, rows [][]string) {
	if index+1 >= len(lines) {
		return
	}

	headerLine := lines[index]
	sepLine := lines[index+1]
	if !strings.Contains(headerLine, "|") || !TableSeparatorRegex.MatchString(sepLine) {
		return
	}

	parsedHeaders := splitTableRow(headerLine)
	if len(parsedHeaders) == 0 {
		return
	}

	parsedRows := [][]string{}
	j := index + 2
	for j < len(lines) && strings.Contains(lines[j], "|") && lines[j] != "" {
		parsedRows = append(parsedRows, splitTableRow(lines[j]))
		j++
	}

	headers = parsedHeaders
	rows = parsedRows
	idx = j - 1
	ok = true
	return
}

func formatTableAsKeyValueList(headers []string, rows [][]string, boldKeys bool) string {
	if len(rows) == 0 {
		return strings.Join(headers, " | ")
	}

	sb := strings.Builder{}
	for r := 0; r < len(rows); r++ {
		if r > 0 {
			sb.WriteString("\n")
		}
		row := rows[r]
		if len(headers) == 2 {
			k := ""
			v := ""
			if len(row) > 0 {
				k = row[0]
			}
			if len(row) > 1 {
				v = row[1]
			}
			if boldKeys {
				fmt.Fprintf(&sb, "- **%s**：%s", k, v)
			} else {
				fmt.Fprintf(&sb, "- %s：%s", k, v)
			}
		} else {
			parts := []string{}
			for c := range headers {
				key := headers[c]
				val := ""
				if c < len(row) {
					val = row[c]
				}
				if boldKeys {
					parts = append(parts, fmt.Sprintf("**%s**：%s", key, val))
				} else {
					parts = append(parts, fmt.Sprintf("%s：%s", key, val))
				}
			}
			sb.WriteString("- ")
			sb.WriteString(strings.Join(parts, " · "))
		}
	}
	return sb.String()
}

func convertToNormalizedMarkdown(input string) string {
	lines := strings.Split(input, "\n")
	sb := &strings.Builder{}
	inCode := false
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if !inCode && CodeFenceOpenRegex.MatchString(line) {
			inCode = true
			appendLine(sb, line)
			continue
		}
		if inCode {
			if CodeFenceCloseRegex.MatchString(line) {
				inCode = false
			}
			appendLine(sb, line)
			continue
		}

		ok, index, headers, rows := tryConsumeTable(lines, i)
		if ok {
			appendLine(sb, formatTableAsKeyValueList(headers, rows, true))
			continue
		}
		i = index

		matches := HeadingRegex.FindStringSubmatch(line)
		if len(matches) > 3 {
			titleText := matches[3]
			appendLine(sb, fmt.Sprintf("**%s**", titleText))
			continue
		}

		appendLine(sb, line)
	}

	return sb.String()
}

func convertToSlackMrkdwn(input string) string {
	// Slack mrkdwn: *bold*, _italic_, ~strike~, `code`, ```code``` (no lang), <url|label>, > quote.
	lines := strings.Split(input, "\n")
	sb := &strings.Builder{}
	inCode := false

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if !inCode && CodeFenceOpenRegex.MatchString(line) {
			inCode = true
			appendLine(sb, "```")
			continue
		}
		if inCode {
			if CodeFenceCloseRegex.MatchString(line) {
				inCode = false
			}
			appendLine(sb, line)
			continue
		}

		ok, index, headers, rows := tryConsumeTable(lines, i)
		if ok {
			appendLine(sb, formatTableAsKeyValueList(headers, rows, false))
			continue
		}
		i = index
		matches := HeadingRegex.FindStringSubmatch(line)
		if len(matches) > 3 {
			titleText := matches[3]
			appendLine(sb, fmt.Sprintf("*%s*", convertInlineSlackMrkdwn(titleText)))
			continue
		}

		appendLine(sb, convertInlineSlackMrkdwn(line))
	}

	return sb.String()
}

func convertInlineSlackMrkdwn(line string) string {
	if line == "" {
		return ""
	}

	placeholders := []string{}
	s := InlineCodeRegex.ReplaceAllStringFunc(line, func(match string) string {
		sub := InlineCodeRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		idx := len(placeholders)
		placeholders = append(placeholders, "`"+escapeSlackMrkdwn(sub[1])+"`")
		return fmt.Sprintf("\x00SLK%d\x00", idx)
	})

	s = MarkdownLinkRegex.ReplaceAllStringFunc(s, func(match string) string {
		sub := MarkdownLinkRegex.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}
		idx := len(placeholders)
		label := escapeSlackMrkdwn(sub[1])
		url := escapeSlackMrkdwn(sub[2])
		placeholders = append(placeholders, fmt.Sprintf("<%s|%s>", url, label))
		return fmt.Sprintf("\x00SLK%d\x00", idx)
	})

	s = escapeSlackMrkdwn(s)
	// Protect bold markers before italic star replacement so *bold* doesn't turn into _bold_.
	s = BoldRegex.ReplaceAllStringFunc(s, func(match string) string {
		sub := BoldRegex.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}

		inner := sub[1]
		if inner == "" {
			inner = sub[2]
		}

		idx := len(placeholders)
		placeholders = append(placeholders, "*"+inner+"*")
		return fmt.Sprintf("\x00SLK%d\x00", idx)
	})

	s = StrikeRegex.ReplaceAllString(s, "~$1~")
	s = ItalicStarRegex.ReplaceAllString(s, "_$1_")

	for i := len(placeholders) - 1; i >= 0; i-- {
		s = strings.ReplaceAll(s, fmt.Sprintf("\x00SLK%d\x00", i), placeholders[i])
	}

	return s
}

func escapeSlackMrkdwn(text string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(text)
}

func convertToPlain(input string) string {
	lines := strings.Split(input, "\n")
	sb := &strings.Builder{}
	inCode := false

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if !inCode && CodeFenceOpenRegex.MatchString(line) {
			inCode = true
			continue
		}
		if inCode {
			if CodeFenceCloseRegex.MatchString(line) {
				inCode = false
				continue
			}
			appendLine(sb, line)
			continue
		}

		ok, idx, headers, rows := tryConsumeTable(lines, i)
		if ok {
			appendLine(sb, formatTableAsKeyValueList(headers, rows, false))
			continue
		}
		i = idx

		matches := HeadingRegex.FindStringSubmatch(line)
		if len(matches) > 3 {
			appendLine(sb, stripInlinePlain(matches[3]))
			continue
		}

		trimmed := strings.TrimLeft(line, "\r\n")
		if strings.HasPrefix(trimmed, "> ") {
			appendLine(sb, "│ "+stripInlinePlain(trimmed[2:]))
			continue
		}

		appendLine(sb, stripInlinePlain(line))
	}

	return sb.String()
}

func stripInlinePlain(line string) string {
	s := MarkdownLinkRegex.ReplaceAllStringFunc(line, func(match string) string {
		sub := MarkdownLinkRegex.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}
		label := sub[1]
		url := sub[2]
		if strings.EqualFold(label, url) {
			return url
		}
		return fmt.Sprintf("%s (%s)", label, url)
	})
	s = InlineCodeRegex.ReplaceAllString(s, "$1")
	s = BoldRegex.ReplaceAllStringFunc(s, func(match string) string {
		sub := BoldRegex.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}

		inner := sub[1]
		if inner == "" {
			inner = sub[2]
		}
		return inner
	})
	s = StrikeRegex.ReplaceAllString(s, "$1")
	s = ItalicStarRegex.ReplaceAllString(s, "$1")
	s = ItalicUnderscoreRegex.ReplaceAllString(s, "$1")
	return s
}

func convertToTelegramHtml(input string) string {
	lines := strings.Split(input, "\n")
	sb := &strings.Builder{}
	inCode := false
	codeLang := ""
	codeBuf := &strings.Builder{}
	quoteLines := []string{}

	flushQuote := func() {
		if len(quoteLines) == 0 {
			return
		}
		appendLine(sb, fmt.Sprintf("<blockquote>%s</blockquote>", strings.Join(quoteLines, "\n")))
		quoteLines = nil
	}

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if !inCode {
			openMatch := CodeFenceOpenRegex.FindStringSubmatch(line)
			if len(openMatch) > 1 {
				flushQuote()
				inCode = true
				codeLang = openMatch[1]
				codeBuf.Reset()
				continue
			}
		} else {
			if CodeFenceCloseRegex.MatchString(line) {
				inCode = false
				escapedCode := escapeHtml(codeBuf.String())
				block := fmt.Sprintf("<pre><code>%s</code></pre>", escapedCode)
				if codeLang != "" {
					block = fmt.Sprintf("<pre><code class=\"language-%s\">%s</code></pre>", escapeHtml(codeLang), escapedCode)
				}

				appendLine(sb, block)
				codeLang = ""
				codeBuf.Reset()
				continue
			}
			if codeBuf.Len() > 0 {
				codeBuf.WriteString("\n")
			}
			codeBuf.WriteString(line)
			continue
		}

		ok, idx, headers, rows := tryConsumeTable(lines, i)
		if ok {
			flushQuote()
			kvText := formatTableAsKeyValueList(headers, rows, false)
			appendLine(sb, fmt.Sprintf("<pre>%s</pre>", escapeHtml(kvText)))
			continue
		}
		i = idx

		trimmedStart := strings.TrimLeft(line, "\r\n")
		if strings.HasPrefix(trimmedStart, "> ") || trimmedStart == ">" {
			content := ""
			if len(trimmedStart) > 1 {
				content = trimmedStart[2:]
			}
			quoteLines = append(quoteLines, convertInlineTelegramHtml(content))
			continue
		}
		flushQuote()

		matches := HeadingRegex.FindStringSubmatch(line)
		if len(matches) > 3 {
			appendLine(sb, fmt.Sprintf("<b>%s</b>", convertInlineTelegramHtml(matches[3])))
			continue
		}

		appendLine(sb, convertInlineTelegramHtml(line))
	}

	if inCode {
		escapedCode := escapeHtml(codeBuf.String())
		block := fmt.Sprintf("<pre><code>%s</code></pre>", escapedCode)
		if codeLang != "" {
			block = fmt.Sprintf("<pre><code class=\"language-%s\">%s</code></pre>", escapeHtml(codeLang), escapedCode)
		}
		appendLine(sb, block)
	}

	flushQuote()
	return sb.String()
}

func escapeHtml(text string) string {
	return strings.ReplaceAll(html.EscapeString(text), "&#39;", "'")
}

func convertInlineTelegramHtml(line string) string {
	if line == "" {
		return ""
	}

	// Protect inline code spans with placeholders first so HTML escaping and formatting don't touch them.
	placeholders := []string{}
	protectedLine := InlineCodeRegex.ReplaceAllStringFunc(line, func(match string) string {
		sub := InlineCodeRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}

		idx := len(sub)
		placeholders = append(placeholders, fmt.Sprintf("<code>%s</code>", escapeHtml(sub[1])))
		return fmt.Sprintf("\u0000CODE%d\u0000", idx)
	})

	// Protect links next so URL characters aren't broken by italic underscores.
	protectedLine = MarkdownLinkRegex.ReplaceAllStringFunc(protectedLine, func(match string) string {
		sub := MarkdownLinkRegex.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}

		idx := len(sub)
		label := escapeHtml(sub[1])
		url := escapeHtml(sub[2])
		placeholders = append(placeholders, fmt.Sprintf("<a href=\"%s\">%s</a>", url, label))
		return fmt.Sprintf("\u0000CODE%d\u0000", idx)
	})

	escaped := escapeHtml(protectedLine)
	escaped = BoldRegex.ReplaceAllStringFunc(escaped, func(match string) string {
		sub := BoldRegex.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}

		inner := sub[1]
		if inner == "" {
			inner = sub[2]
		}

		return inner
	})

	escaped = StrikeRegex.ReplaceAllString(escaped, "<s>$1</s>")
	escaped = ItalicStarRegex.ReplaceAllString(escaped, "<i>$1</i>")
	escaped = ItalicUnderscoreRegex.ReplaceAllString(escaped, "<i>$1</i>")

	// Restore in reverse order so nested placeholders such as [`code`](url) expand outer links first, then inner code spans.
	for i := len(placeholders) - 1; i >= 0; i-- {
		escaped = strings.ReplaceAll(escaped, fmt.Sprintf("\u0000CODE%d\u0000", i), placeholders[i])
	}

	return escaped
}

func convertToDingTalkMd(input string) string {
	// DingTalk AI Card & markdown messages support **bold**, *italic*, `code`, fenced code, [text](url), > quote, lists;
	// GFM tables are downgraded to key-value lists, headings to bold, and ~~strike~~ is stripped (inconsistently rendered).
	lines := strings.Split(input, "\n")
	sb := &strings.Builder{}
	inCode := false

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if !inCode && CodeFenceOpenRegex.MatchString(line) {
			inCode = true
			appendLine(sb, line)
			continue
		}
		if inCode {
			if CodeFenceCloseRegex.MatchString(line) {
				inCode = false
			}
			appendLine(sb, line)
			continue
		}

		ok, idx, headers, rows := tryConsumeTable(lines, i)
		if ok {
			appendLine(sb, formatTableAsKeyValueList(headers, rows, true))
			continue
		}
		i = idx

		heading := HeadingRegex.FindStringSubmatch(line)
		if len(heading) > 3 {
			appendLine(sb, fmt.Sprintf("**%s**", StrikeRegex.ReplaceAllString(heading[3], "$1")))
			continue
		}

		appendLine(sb, StrikeRegex.ReplaceAllString(line, "$1"))
	}

	return sb.String()
}

func convertToWeComMd(input string) string {
	// WeCom intelligent bot stream markdown supports #, ##, ###, **bold**, *italic*, `code`, fenced code, [text](url), > quote;
	// h4-h6 and GFM tables are downgraded cleanly so cards stay readable within 20480-byte UTF-8 streams.
	lines := strings.Split(input, "\n")
	sb := &strings.Builder{}
	inCode := false
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if !inCode && CodeFenceOpenRegex.MatchString(line) {
			inCode = true
			appendLine(sb, line)
			continue
		}
		if inCode {
			if CodeFenceCloseRegex.MatchString(line) {
				inCode = false
			}
			appendLine(sb, line)
			continue
		}

		ok, idx, headers, rows := tryConsumeTable(lines, i)
		if ok {
			appendLine(sb, formatTableAsKeyValueList(headers, rows, true))
			continue
		}
		i = idx

		heading := HeadingRegex.FindStringSubmatch(line)
		if len(heading) > 3 {
			level := len(heading[2])
			text := strings.TrimSpace(heading[3])
			if level <= 3 {
				appendLine(sb, fmt.Sprintf("#%d %s", level, text))
			} else {
				appendLine(sb, fmt.Sprintf("**%s**", text))
			}
			continue
		}

		appendLine(sb, line)
	}

	return sb.String()
}

var markdownFenceRegex = regexp.MustCompile(`^\s*` + "```" + `([A-Za-z0-9_+\-.#]*)\s*$`)

func ChannelMessageChunk(text string, maxLength int, format string) []string {
	if text == "" {
		return []string{}
	}
	replacer := strings.NewReplacer("\r\n", "\n", "\r", "\n")
	normalized := replacer.Replace(text)
	if maxLength <= 0 {
		maxLength = 4096
	}

	// Reserve 5% headroom for formatting overhead / multi-byte expansion.
	targetLimit := int(max(32, math.Floor(float64(maxLength)*0.95)))
	if len(normalized) <= targetLimit {
		return []string{normalized}
	}

	fm := ChannelTextFormatNormalize(format)
	var isTelegramHtml = fm == ChannelTextTelegramHtml

	// Reserve room for part marker "\n(99/99)" plus closing code fence overhead.
	markerReserve := 12
	fenceReserve := 24
	bodyLimit := max(20, targetLimit-markerReserve-fenceReserve)

	rawChunks := []string{}
	if isTelegramHtml {
		rawChunks = splitTelegramHtml(normalized, bodyLimit)
	} else {
		rawChunks = splitMarkdownOrPlain(normalized, bodyLimit)
	}

	if len(rawChunks) <= 1 {
		return rawChunks
	}

	total := len(rawChunks)
	numbered := make([]string, total)
	for i := 0; i < total; i++ {
		marker := fmt.Sprintf("\n(%d/%d)", i+1, total)
		chunk := rawChunks[i]
		if len(chunk)+len(marker) > maxLength {
			allowed := max(1, maxLength-len(marker))
			chunk = safeTruncate(chunk, allowed)
		}
		numbered[i] = chunk + marker
	}
	return numbered
}

func splitTelegramHtml(remaining string, bodyLimit int) []string {
	chunks := []string{}
	openPreTag := ""

	for len(remaining) > 0 {
		prefix := openPreTag
		available := max(16, bodyLimit-len(prefix))

		if len(remaining) <= available {
			chunks = append(chunks, prefix+remaining)
			break
		}

		splitAt := findBestSplitIndex(remaining, available, true)
		slice := strings.TrimRight(remaining[:splitAt], "\n")
		if len(slice) == 0 {
			slice = safeHtmlSlice(remaining, available)
			splitAt = len(slice)
		}

		nextOpenPre := trackTelegramPreState(openPreTag, slice)
		chunkText := prefix + slice
		if nextOpenPre != "" {
			if strings.Contains(nextOpenPre, "<code") {
				chunkText += "</code></pre>"
			} else {
				chunkText += "</pre>"
			}
		}

		chunks = append(chunks, chunkText)
		openPreTag = nextOpenPre
		remaining = strings.TrimLeft(remaining[splitAt:], "\n")
	}

	return chunks
}

func splitMarkdownOrPlain(remaining string, bodyLimit int) []string {
	chunks := []string{}
	openFenceLang := ""

	for len(remaining) > 0 {
		prefix := ""
		if openFenceLang != "" {
			prefix = fmt.Sprintf("```%s\n", openFenceLang)
		}
		available := max(16, bodyLimit-len(prefix))

		if len(remaining) <= available {
			last := prefix + remaining
			chunks = append(chunks, last)
			break
		}

		splitAt := findBestSplitIndex(remaining, available, false)
		slice := strings.TrimRight(remaining[:splitAt], "\n")
		if len(slice) == 0 {
			slice = remaining[:min(available, len(remaining))]
			splitAt = len(slice)
		}

		// Compute fence state after this slice.
		nextOpenLang := trackMarkdownFenceState(openFenceLang, slice)
		chunkText := prefix + slice
		if nextOpenLang != "" {
			chunkText += "\n```"
		}

		chunks = append(chunks, chunkText)
		openFenceLang = nextOpenLang
		remaining = strings.TrimLeft(remaining[splitAt:], "\n")
	}

	return chunks
}

const (
	surrogateHighMin uint16 = 0xD800
	surrogateHighMax uint16 = 0xDBFF
)

func isHighSurrogate(r uint16) bool {
	return r >= surrogateHighMin && r <= surrogateHighMax
}

func safeTruncate(text string, maxChars int) string {
	runes := []rune(text)
	n := len(runes)
	if n <= maxChars {
		return text
	}

	if maxChars > n {
		maxChars = n
	}

	return string(runes[:maxChars])
}

func findBestSplitIndex(text string, maxChars int, avoidHtmlTag bool) int {
	limit := min(maxChars, len(text))
	if limit >= len(text) {
		return len(text)
	}

	if avoidHtmlTag {
		limit = adjustOutOfHtmlTagOrEntity(text, limit)
	}

	// 1. Prefer paragraph boundary ("\n\n") in the back 60% of the window.
	minAcceptable := max(1, limit/3)
	paraIdx := strings.LastIndex(text[:limit], "\n\n")
	if paraIdx >= minAcceptable {
		return paraIdx + 2
	}

	// 2. Prefer line boundary ("\n").
	lineIdx := strings.LastIndex(text[:limit], "\n")
	if lineIdx >= minAcceptable {
		return lineIdx + 1
	}

	// 3. Space boundary.
	spaceIdx := strings.LastIndex(text[:limit], " ")
	if spaceIdx >= minAcceptable {
		return spaceIdx + 1
	}

	// 4. Hard boundary (avoid splitting surrogate pair).
	t := utf16.Encode([]rune(text))
	if limit > 1 && isHighSurrogate(t[limit-1]) {
		limit--
	}
	return max(1, limit)
}

func safeHtmlSlice(text string, maxChars int) string {
	limit := adjustOutOfHtmlTagOrEntity(text, min(maxChars, len(text)))
	return safeTruncate(text, limit)
}

func trackTelegramPreState(state, slice string) string {
	pos := 0
	for pos < len(slice) {
		if state == "" {
			openPre := strings.Index(slice, "<pre>")
			if openPre < 0 {
				break
			}
			afterPre := openPre + 5
			if afterPre < len(slice) && strings.HasPrefix(slice[afterPre:], "<code") {
				closeAngle := strings.Index(slice, ">")
				if closeAngle > afterPre {
					state = slice[openPre:(closeAngle + 1)]
					pos = closeAngle + 1
					continue
				}
			}
			state = "<pre>"
			pos = afterPre
		} else {
			closePre := strings.Index(slice[pos:], "</pre>")
			if closePre < 0 {
				break
			}
			state = ""
			pos = closePre + 6
		}
	}
	return state
}

func trackMarkdownFenceState(state, slice string) string {
	for _, line := range strings.Split(slice, "\n") {
		matches := markdownFenceRegex.FindStringSubmatch(line)
		if matches == nil {
			continue
		}
		lang := strings.TrimSpace(matches[1])
		if state == "" {
			state = lang
		} else if lang == "" {
			state = ""
		}
	}
	return state
}

func adjustOutOfHtmlTagOrEntity(text string, limit int) int {
	// Don't split inside "<...>"
	lastLt := strings.LastIndex(text[:limit], "<")
	lastGt := strings.LastIndex(text[:limit], ">")
	if lastLt > lastGt && lastLt > 0 {
		limit = lastLt
	}

	// Don't split inside "&...;"
	lastAmp := strings.LastIndex(text[:limit], "&")
	lastSemi := strings.LastIndex(text[:limit], ";")
	if lastAmp > lastSemi && limit-lastAmp <= 10 && lastAmp > 0 {
		limit = lastAmp
	}

	return max(1, limit)
}

type ChannelPairingVerifyOutcome string

var ChannelPairingVerifySuccess ChannelPairingVerifyOutcome = "Success"
var ChannelPairingVerifyInvalidCode ChannelPairingVerifyOutcome = "InvalidCode"
var ChannelPairingVerifyExpired ChannelPairingVerifyOutcome = "Expired"
var ChannelPairingVerifyRateLimited ChannelPairingVerifyOutcome = "RateLimited"

type ChannelPairingVerifyResult struct {
	Outcome        ChannelPairingVerifyOutcome
	MatchedRequest *ChannelPendingRequest
}

const ChannelPairingAlphabet string = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
const ChannelPairingCodeLength int = 8
const ChannelPairingMaxPendingPerChannel int = ChannelAccessMaxPendingRequests
const ChannelPairingMaxAttemptsPerSenderPerHour int = 5

var ChannelPairingCodeLifetime = time.Duration(time.Hour)
var ChannelPairingRateLimitWindow = time.Duration(time.Hour)

type ChannelPairingManager struct {
	attemptLog map[string][]time.Time
	mu         sync.Mutex
}

func ChannelPairingNormalizeCode(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}

	raw = strings.TrimPrefix(raw, "pair-")
	clean := []rune{}
	len := 0
	for _, ch := range raw {
		if ch == '-' || ch == ' ' || ch == '_' {
			continue
		}

		if len >= ChannelPairingCodeLength {
			return ""
		}
		clean[len] = unicode.ToUpper(ch)
		len++
	}
	if len != ChannelPairingCodeLength {
		return ""
	}
	return fmt.Sprintf("%s-%s", string(clean[:4]), string(clean[4:]))
}

func (c *ChannelPairingManager) TryVerify(
	bindingId string,
	access *ChannelAccess,
	sender ChannelIdentity,
	rawCode string,
	now time.Time) ChannelPairingVerifyResult {
	senderKey := fmt.Sprintf("%s:%s", bindingId, sender.Id)

	c.mu.Lock()
	attempts, ok := c.attemptLog[senderKey]
	if !ok {
		attempts = []time.Time{}
		c.attemptLog[senderKey] = attempts
	}
	cutoff := now.Add(-ChannelPairingCodeLifetime)
	attempts = slices.DeleteFunc(attempts, func(t time.Time) bool {
		if t.Before(cutoff) {
			return true
		}
		return false
	})
	if len(attempts) >= ChannelPairingMaxAttemptsPerSenderPerHour {
		return ChannelPairingVerifyResult{Outcome: ChannelPairingVerifyRateLimited}
	}

	attempts = append(attempts, now)
	c.attemptLog[senderKey] = attempts
	c.mu.Unlock()

	normalized := ChannelPairingNormalizeCode(rawCode)
	if normalized == "" {
		return ChannelPairingVerifyResult{Outcome: ChannelPairingVerifyInvalidCode}
	}

	var match *ChannelPendingRequest
	for _, v := range access.PendingRequests {
		if ChannelPairingNormalizeCode(v.Code) == normalized {
			match = &v
			break
		}
	}
	if match == nil {
		return ChannelPairingVerifyResult{Outcome: ChannelPairingVerifyInvalidCode}
	}

	if match.ExpiresAt.Before(now) {
		access.PendingRequests = slices.DeleteFunc(access.PendingRequests, func(a ChannelPendingRequest) bool {
			if a.Code == match.Code {
				return true
			}
			return false
		})
		return ChannelPairingVerifyResult{Outcome: ChannelPairingVerifyExpired}
	}

	// If the request was bound to a specific sender, verify it matches (host-issued codes have empty Sender.Id).
	if match.Sender.Id != "" && !strings.EqualFold(match.Sender.Id, sender.Id) {
		return ChannelPairingVerifyResult{Outcome: ChannelPairingVerifyInvalidCode}
	}

	// Single-use: remove immediately on match.
	access.PendingRequests = slices.DeleteFunc(access.PendingRequests, func(a ChannelPendingRequest) bool {
		if a.Code == match.Code {
			return true
		}
		return false
	})

	identity := ChannelIdentity{
		Id:      sender.Id,
		Name:    sender.Name,
		Handle:  sender.Handle,
		AddedAt: now,
	}

	// Host-issued pairing with no owners yet promotes the first paired user to owner; otherwise add to Allowed.
	if match.Sender.Id == "" && len(access.Owners) == 0 {
		access.Owners = append(access.Owners, identity)
	} else if !access.IsAllowed(sender.Id) {
		access.Allowed = append(access.Allowed, identity)
	}

	return ChannelPairingVerifyResult{Outcome: ChannelPairingVerifySuccess, MatchedRequest: match}
}

func ChannelPairingGenerateCode() (string, error) {
	var buf [ChannelPairingCodeLength + 1]byte
	max := big.NewInt(int64(len(ChannelPairingAlphabet)))

	for i := range ChannelPairingCodeLength {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		target := i
		if i >= 4 {
			target = i + 1
		}
		buf[target] = ChannelPairingAlphabet[n.Int64()]
	}
	buf[4] = '-'
	return string(buf[:]), nil
}

func ChannelPairingPruneExpired(access *ChannelAccess, now time.Time) {
	access.PendingRequests = slices.DeleteFunc(access.PendingRequests, func(a ChannelPendingRequest) bool {
		if a.ExpiresAt.Before(now) {
			return true
		}
		return false
	})
}

func CreateOrReusePendingRequest(
	access *ChannelAccess,
	sender ChannelIdentity,
	conversationKey,
	sampleMessage string,
	now time.Time) *ChannelPendingRequest {
	ChannelPairingPruneExpired(access, now)
	var existing *ChannelPendingRequest
	for _, v := range access.PendingRequests {
		if v.Sender.Id == sender.Id {
			existing = &v
			break
		}
	}

	if existing != nil {
		if sender.Name != "" {
			existing.Sender.Name = sender.Name
		}
		if sender.Handle != "" {
			existing.Sender.Handle = sender.Handle
		}

		if conversationKey != "" {
			existing.ConversationKey = conversationKey
		}
		return existing
	}

	if len(access.PendingRequests) >= ChannelPairingMaxPendingPerChannel {
		return nil
	}

	code, err := ChannelPairingGenerateCode()
	if err != nil {
		return nil
	}
	for {
		if !slices.ContainsFunc(access.PendingRequests, func(a ChannelPendingRequest) bool {
			if a.Code == code {
				return true
			}
			return false
		}) {
			break
		}
		code, err = ChannelPairingGenerateCode()
		if err != nil {
			return nil
		}
	}

	excerpt := strings.TrimSpace(sampleMessage)
	if len(excerpt) > 80 {
		excerpt = excerpt[:80]
	}

	request := &ChannelPendingRequest{
		Code: code,
		Sender: ChannelIdentity{
			Id:      sender.Id,
			Name:    sender.Name,
			Handle:  sender.Handle,
			AddedAt: now,
		},
		ConversationKey: conversationKey,
		SampleMessage:   excerpt,
		CreatedAt:       now,
		ExpiresAt:       now.Add(ChannelPairingCodeLifetime),
	}
	access.PendingRequests = append(access.PendingRequests, *request)
	return request
}

func ChannelPairingCreateHostIssuedCode(access *ChannelAccess, now time.Time) *ChannelPendingRequest {
	ChannelPairingPruneExpired(access, now)
	for len(access.PendingRequests) >= ChannelPairingMaxPendingPerChannel {
		access.PendingRequests = slices.Delete(access.PendingRequests, 0, 1)
	}

	code, err := ChannelPairingGenerateCode()
	if err != nil {
		return nil
	}
	for {
		if !slices.ContainsFunc(access.PendingRequests, func(a ChannelPendingRequest) bool {
			if a.Code == code {
				return true
			}
			return false
		}) {
			break
		}
		code, err = ChannelPairingGenerateCode()
		if err != nil {
			return nil
		}
	}

	request := &ChannelPendingRequest{
		Code:      code,
		Sender:    ChannelIdentity{Name: "Pending pairing", AddedAt: now},
		CreatedAt: now,
		ExpiresAt: now.Add(ChannelPairingCodeLifetime),
	}
	access.PendingRequests = append(access.PendingRequests, *request)
	return request
}

type ChannelPromptAttachment struct {
	RelativePath string
	Kind         string
}

type ParsedChannelEnvelope struct {
	Platform     string
	Conversation string
	SenderName   string
	IsOwner      bool
	MessageId    string
	Body         string
}

func channelPromptSanitizeMeta(value, fallback string) string {
	if value == "" {
		return ""
	}
	r := strings.NewReplacer("\r", " ",
		"\n", " ",
		"[", "(",
		"]", ")",
		"·", "-")
	clean := strings.TrimSpace(r.Replace(value))
	if len(clean) > 120 {
		clean = clean[:120]
	}
	if len(clean) == 0 {
		return fallback
	}
	return clean
}

const ChannelPromptHeaderPrefix = "[Octopus channel message · "

func ChannelPromptEnvelopeBuild(
	platform,
	conversation,
	senderName string,
	isOwner bool,
	messageId,
	body string,
	attachments []ChannelPromptAttachment) string {
	roleTag := "guest, not owner"
	if isOwner {
		roleTag = "owner"
	}
	header :=
		fmt.Sprintf("[Octopus channel message · %s · %s · from %s (%s) · msg %s]",
			channelPromptSanitizeMeta(platform, "channel"),
			channelPromptSanitizeMeta(conversation, "dm"),
			channelPromptSanitizeMeta(senderName, "unknown"),
			roleTag,
			channelPromptSanitizeMeta(messageId, "-"),
		)

	sb := &strings.Builder{}
	sb.WriteString(header)

	if body != "" {
		sb.WriteString("\n")
		sb.WriteString(body)
	}

	if len(attachments) > 0 {
		items := []string{}
		r := strings.NewReplacer("\\", "/", "\r", " ", "\n", " ")
		for _, att := range attachments {
			if att.RelativePath == "" {
				continue
			}
			kind := "file"
			if att.Kind != "" {
				kind = channelPromptSanitizeMeta(att.Kind, "file")
			}
			rel := strings.TrimSpace(r.Replace(att.RelativePath))
			items = append(items, fmt.Sprintf("%s (%s)", rel, kind))
		}
		if len(items) > 0 {
			sb.WriteString("\n[attachments: ")
			sb.WriteString(strings.Join(items, ", "))
			sb.WriteString("]")
		}
	}

	return sb.String()
}

func ChannelPromptEnvelopeTryParse(text string) *ParsedChannelEnvelope {
	if text == "" || !strings.HasPrefix(text, ChannelPromptHeaderPrefix) {
		return nil
	}

	lineEnd := strings.Index(text, "\n")
	headerLine := text
	if lineEnd >= 0 {
		headerLine = text[:lineEnd]
	}
	headerLine = strings.TrimRight(headerLine, "\r")
	if !strings.HasSuffix(headerLine, "]") {
		return nil
	}

	inner := headerLine[len(ChannelPromptHeaderPrefix) : len(headerLine)-1]
	parts := strings.Split(inner, " · ")
	if len(parts) < 4 {
		return nil
	}

	platform := strings.TrimSpace(parts[0])
	conversation := strings.TrimSpace(parts[1])
	fromPart := strings.TrimSpace(parts[2])
	msgPart := strings.TrimSpace(parts[3])

	if !strings.HasPrefix(fromPart, "from ") || !strings.HasPrefix(msgPart, "msg ") {
		return nil
	}

	fromRest := strings.TrimSpace(fromPart[len("from "):])
	isOwner := false
	senderName := ""
	if strings.HasSuffix(fromRest, " (owner)") {
		isOwner = true
		senderName = strings.TrimSpace(fromRest[:len(fromRest)-len(" (owner)")])
	} else if strings.HasSuffix(fromRest, " (guest, not owner)") {
		isOwner = false
		senderName = strings.TrimSpace(fromRest[:len(fromRest)-len(" (guest, not owner)")])
	} else {
		return nil
	}

	messageId := strings.TrimSpace(msgPart[len("msg "):])
	body := ""
	if lineEnd >= 0 && lineEnd+1 < len(text) {
		body = text[(lineEnd + 1):]
	}
	// Strip trailing "[attachments: ...]" line from display body since attachment chips render separately.
	attIdx := strings.LastIndex(body, "\n[attachments: ")
	if attIdx >= 0 && strings.HasSuffix(strings.TrimRight(body, "\r\n"), "]") {
		body = body[:attIdx]
	} else if strings.HasPrefix(body, "[attachments: ") && strings.HasSuffix(strings.TrimRight(body, "\r\n"), "]") {
		body = ""
	}

	return &ParsedChannelEnvelope{
		Platform:     platform,
		Conversation: conversation,
		SenderName:   senderName,
		IsOwner:      isOwner,
		MessageId:    messageId,
		Body:         strings.TrimRight(body, "\r\n"),
	}
}

var (
	// OpenAI / Anthropic / Stripe-like secret keys: sk-..., sk-ant-..., sk-proj-...
	skKeyRegex = regexp.MustCompile(`\bsk-(?:ant-|proj-|live-|test-)?[A-Za-z0-9_\-]{20,}\b`)

	// GitHub personal/OAuth/fine-grained tokens
	githubTokenRegex = regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b|\bgithub_pat_[A-Za-z0-9_]{20,}\b`)

	// Telegram Bot API token: <bot_id>:<secret>
	telegramTokenRegex = regexp.MustCompile(`(^|[^0-9])(\d{6,12}:[A-Za-z0-9_\-]{20,})`)

	// Slack tokens
	slackTokenRegex = regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9\-]{16,}\b`)

	// AWS Access Key ID
	awsAccessKeyRegex = regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)

	// Bearer / Basic Authorization headers
	bearerTokenRegex = regexp.MustCompile(`(?i)(Bearer\s+)[A-Za-z0-9\-._~+/]{16,}=*`)

	// PEM private key blocks (Go 中 [\s\S]*? 同样可以跨行匹配)
	pemPrivateKeyRegex = regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----`)
)

// Redact 对文本中的各类敏感渠道密钥进行脱敏处理
func ChannelSecretRedact(text string) string {
	if text == "" {
		return ""
	}

	result := DeepLinkRedactText(text)
	result = pemPrivateKeyRegex.ReplaceAllString(result, "[REDACTED]")
	result = skKeyRegex.ReplaceAllString(result, "[REDACTED]")
	result = githubTokenRegex.ReplaceAllString(result, "[REDACTED]")
	result = telegramTokenRegex.ReplaceAllString(result, "${1}"+"[REDACTED]")
	result = slackTokenRegex.ReplaceAllString(result, "[REDACTED]")
	result = awsAccessKeyRegex.ReplaceAllString(result, "[REDACTED]")
	result = bearerTokenRegex.ReplaceAllString(result, "${1}"+"[REDACTED]")

	return result
}
