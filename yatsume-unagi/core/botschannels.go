package core

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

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
	for _, mode := range orderedModes {
		supported := IsChannelDeliveryModeSupported(capabilities, mode, isGroup)
		option := ChannelDeliveryModeOption{
			Mode:        mode,
			Supported:   supported,
			Recommended: supported && mode == recommended,
		}
		if !supported {
			option.DisabledReason = GetChannelDeliveryDisabledReason(capabilities, mode, isGroup)
		}
		list = append(list, option)
	}
	return list
}
