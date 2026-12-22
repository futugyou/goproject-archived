package core

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/google/uuid"
)

type BotChatKind string

const (
	BotChatKindHome        BotChatKind = "Home"
	BotChatKindChat        BotChatKind = "Chat"
	BotChatKindAutomation  BotChatKind = "Automation"
	BotChatKindConnector   BotChatKind = "Connector"
	BotChatKindGroupMember BotChatKind = "GroupMember"
	BotChatKindChannel     BotChatKind = "Channel"
)

type BotChatStatus string

const (
	BotChatIdle     BotChatStatus = "Idle"
	BotChatWorking  BotChatStatus = "Working"
	BotChatNeedsYou BotChatStatus = "NeedsYou"
	BotChatDone     BotChatStatus = "Done"
	BotChatClosed   BotChatStatus = "Closed"
)

type BotWorkItemStatus string

const (
	BotWorkItemPlanned  BotWorkItemStatus = "Planned"
	BotWorkItemWorking  BotWorkItemStatus = "Working"
	BotWorkItemNeedsYou BotWorkItemStatus = "NeedsYou"
	BotWorkItemDone     BotWorkItemStatus = "Done"
	BotWorkItemCanceled BotWorkItemStatus = "Canceled"
)

type BotWorkItemPriority string

const (
	BotWorkItemPriorityLow    BotWorkItemPriority = "Low"
	BotWorkItemPriorityNormal BotWorkItemPriority = "Normal"
	BotWorkItemPriorityHigh   BotWorkItemPriority = "High"
)

const (
	BotScheduleKindCustom            = "custom"
	BotScheduleKindLookAround        = "look_around"
	BotScheduleKindMemoryMaintenance = "memory_maintenance"
)

const (
	BotScheduleRunStatusSent   = "sent"
	BotScheduleRunStatusMissed = "missed"
	BotScheduleRunStatusFailed = "failed"
)

type BotDefinition struct {
	Id                          string                `json:"id"`
	Name                        string                `json:"name"`
	Slug                        string                `json:"slug"`
	AgentId                     string                `json:"agentId"`
	Model                       string                `json:"model"`
	BackendRef                  string                `json:"backendRef"`
	HostDeviceKey               string                `json:"hostDeviceKey"`
	WorkingDirectory            string                `json:"workingDirectory"`
	Group                       string                `json:"group"`
	Color                       string                `json:"color"`
	Icon                        string                `json:"icon"`
	Image                       string                `json:"image"`
	Soul                        string                `json:"soul"`
	TemplateId                  string                `json:"templateId"`
	IsPaused                    bool                  `json:"isPaused"`
	AllowLocalBotDelegation     bool                  `json:"allowLocalBotDelegation"`
	IsUnread                    bool                  `json:"isUnread"`
	PermissionMode              string                `json:"permissionMode"`
	LookAroundEnabled           bool                  `json:"lookAroundEnabled"`
	LookAroundIntervalHours     int                   `json:"lookAroundIntervalHours"`
	TidyUpMemoryEnabled         bool                  `json:"tidyUpMemoryEnabled"`
	AutoCompactEnabled          bool                  `json:"autoCompactEnabled"`
	AutoCompactThresholdPercent int                   `json:"autoCompactThresholdPercent"`
	StaleAfterDays              int                   `json:"staleAfterDays"`
	WhoCanAsk                   string                `json:"whoCanAsk"`
	NotifyNeedsPermission       bool                  `json:"notifyNeedsPermission"`
	NotifyTaskCompleted         bool                  `json:"notifyTaskCompleted"`
	NotifyUnableToComplete      bool                  `json:"notifyUnableToComplete"`
	SetupNotes                  string                `json:"setupNotes"`
	IsExpanded                  bool                  `json:"isExpanded"`
	HomeChatId                  string                `json:"homeChatId"`
	ActiveChatId                string                `json:"activeChatId"`
	DockLayout                  string                `json:"dockLayout"`
	Chats                       []BotChat             `json:"chats"`
	Connectors                  []BotConnectorBinding `json:"connectors"`
	Channels                    []BotChannelBinding   `json:"channels"`
	Items                       []BotWorkItem         `json:"items"`
	Schedules                   []BotSchedule         `json:"schedules"`
	CreatedAt                   time.Time             `json:"createdAt"`
}

func DefaultBotDefinition() BotDefinition {
	return BotDefinition{
		Slug:                        "bot",
		AgentId:                     "claude",
		HostDeviceKey:               "local",
		Color:                       "#5b5bd6",
		PermissionMode:              "same_as_chat",
		LookAroundEnabled:           true,
		LookAroundIntervalHours:     4,
		TidyUpMemoryEnabled:         true,
		AutoCompactEnabled:          true,
		AutoCompactThresholdPercent: 80,
		StaleAfterDays:              5,
		WhoCanAsk:                   "only_you",
		NotifyNeedsPermission:       true,
		NotifyTaskCompleted:         true,
		NotifyUnableToComplete:      true,
		IsExpanded:                  true,
		Chats:                       []BotChat{},
		Connectors:                  []BotConnectorBinding{},
		Channels:                    []BotChannelBinding{},
		Items:                       []BotWorkItem{},
		Schedules:                   []BotSchedule{},
		CreatedAt:                   time.Now().UTC(),
	}
}

type BotChat struct {
	Id                     string            `json:"id"`
	Kind                   BotChatKind       `json:"kind"`
	Title                  string            `json:"title"`
	CustomTitle            string            `json:"customTitle"`
	AgentId                string            `json:"agentId"`
	Model                  string            `json:"model"`
	Effort                 string            `json:"effort"`
	Fast                   *bool             `json:"fast"`
	Permission             string            `json:"permission"`
	AccountId              string            `json:"accountId"`
	BackendRef             string            `json:"backendRef"`
	Env                    map[string]string `json:"env"`
	McpServers             []string          `json:"mcpServers"`
	Subtitle               string            `json:"subtitle"`
	SessionId              string            `json:"sessionId"`
	AcpSessionId           string            `json:"acpSessionId"`
	Surface                AgentSurface      `json:"surface"`
	Status                 BotChatStatus     `json:"status"`
	IsOpen                 bool              `json:"isOpen"`
	CreatedAt              time.Time         `json:"createdAt"`
	LastActivityAt         time.Time         `json:"lastActivityAt"`
	ClosedAt               time.Time         `json:"closedAt"`
	GroupId                string            `json:"groupId"`
	GroupThreadId          string            `json:"groupThreadId"`
	ChannelBindingId       string            `json:"channelBindingId"`
	ChannelConversationKey string            `json:"channelConversationKey"`
	ParentChatId           string            `json:"parentChatId"`
	ProjectId              string            `json:"projectId"`
	WorkingDirectory       string            `json:"workingDirectory"`
}

func (c BotChat) DisplayTitle() string {
	if c.CustomTitle != "" {
		return c.CustomTitle
	}
	return c.Title
}

func DefaultBotChat() BotChat {
	now := time.Now().UTC()
	return BotChat{
		Kind:           BotChatKindChat,
		Status:         BotChatIdle,
		IsOpen:         true,
		CreatedAt:      now,
		LastActivityAt: now,
	}
}

type BotConnectorBinding struct {
	Id            string    `json:"id"`
	AppId         string    `json:"appId"`
	DisplayName   string    `json:"displayName"`
	Category      string    `json:"category"`
	Description   string    `json:"description"`
	Url           string    `json:"url"`
	Transport     string    `json:"transport"`
	AuthMode      string    `json:"authMode"`
	HasSecret     bool      `json:"hasSecret"`
	VariableValue string    `json:"variableValue"`
	Enabled       bool      `json:"enabled"`
	StatusText    string    `json:"statusText"`
	ConnectedAt   time.Time `json:"connectedAt"`
}

func DefaultBotConnectorBinding() BotConnectorBinding {
	return BotConnectorBinding{
		Category:    "coding",
		Transport:   "http",
		AuthMode:    "none",
		Enabled:     true,
		ConnectedAt: time.Now().UTC(),
	}
}

type BotWorkItem struct {
	Id          string              `json:"id"`
	Number      int                 `json:"number"`
	Title       string              `json:"title"`
	Status      BotWorkItemStatus   `json:"status"`
	Question    string              `json:"question"`
	Options     []string            `json:"options"`
	ChatId      string              `json:"chatId"`
	Meta        string              `json:"meta"`
	StartAt     time.Time           `json:"startAt"`
	DueAt       time.Time           `json:"dueAt"`
	CompletedAt time.Time           `json:"completedAt"`
	IsAllDay    bool                `json:"isAllDay"`
	Priority    BotWorkItemPriority `json:"priority"`
	Progress    int                 `json:"progress"`
	DependsOn   []string            `json:"dependsOn"`
	CreatedAt   time.Time           `json:"createdAt"`
	UpdatedAt   time.Time           `json:"updatedAt"`
}

func (b *BotWorkItem) IsOverdue(now time.Time) bool {
	if b == nil {
		return false
	}

	return b.DueAt.Before(now) && !b.IsClosed()
}

func (b *BotWorkItem) MatchesFilters(overdue bool, query BotCalendarQuery) bool {
	if !query.IncludeCompleted && b.IsClosed() && (query.StatusFilter != BotWorkItemDone && query.StatusFilter != BotWorkItemCanceled) {
		return false
	}
	if query.OverdueOnly && !overdue {
		return false
	}
	if b.Status != query.StatusFilter {
		return false
	}
	return true
}

func (b *BotWorkItem) ResolveEffectiveRange(now time.Time) (Start, end time.Time) {
	if !b.StartAt.IsZero() && !b.DueAt.IsZero() {
		if b.StartAt.Before(b.DueAt) {
			return b.StartAt, b.DueAt
		} else {
			return b.DueAt, b.StartAt
		}
	}

	if !b.DueAt.IsZero() {
		if b.CreatedAt.Before(b.DueAt) {
			return b.CreatedAt, b.DueAt
		} else {
			return b.DueAt, b.DueAt
		}
	}
	if !b.StartAt.IsZero() {
		if !b.CompletedAt.IsZero() && b.CompletedAt.After(b.StartAt) {
			return b.StartAt, b.CompletedAt
		}
		if now.After(b.StartAt) {
			return b.StartAt, now
		}

		return b.StartAt, b.StartAt.Add(time.Hour * 24)
	}
	if b.UpdatedAt.After(b.CompletedAt) {
		return b.CreatedAt, b.UpdatedAt
	}
	return b.CreatedAt, b.CreatedAt
}

func (w *BotWorkItem) IsClosed() bool {
	return w.Status == BotWorkItemDone || w.Status == BotWorkItemCanceled
}

func (w *BotWorkItem) HasScheduleDates() bool {
	return !w.StartAt.IsZero() || !w.DueAt.IsZero()
}

func DefaultBotWorkItem() BotWorkItem {
	now := time.Now().UTC()
	return BotWorkItem{
		Status:    BotWorkItemPlanned,
		Options:   []string{},
		Priority:  BotWorkItemPriorityNormal,
		DependsOn: []string{},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

type BotScheduleRunRecord struct {
	ScheduledAt time.Time `json:"scheduledAt"`
	ExecutedAt  time.Time `json:"executedAt"`
	Status      string    `json:"status"`
	Summary     string    `json:"summary"`
	Error       string    `json:"error"`
	DurationMs  int       `json:"durationMs"`
}

func DefaultBotScheduleRunRecord() BotScheduleRunRecord {
	return BotScheduleRunRecord{
		Status: BotScheduleRunStatusSent,
	}
}

type BotSchedule struct {
	Id                     string                 `json:"id"`
	Kind                   string                 `json:"kind"`
	Title                  string                 `json:"title"`
	Prompt                 string                 `json:"prompt"`
	Cron                   string                 `json:"cron"`
	RunAt                  time.Time              `json:"runAt"`
	ChatId                 string                 `json:"chatId"`
	DeliverToChannel       string                 `json:"deliverToChannel"`
	WorkItemId             string                 `json:"workItemId"`
	StartsAt               time.Time              `json:"startsAt"`
	EndsAt                 time.Time              `json:"endsAt"`
	MaxRuns                int                    `json:"maxRuns"`
	StopWhenWorkItemClosed bool                   `json:"stopWhenWorkItemClosed"`
	IsCompleted            bool                   `json:"isCompleted"`
	Enabled                bool                   `json:"enabled"`
	CreatedBy              string                 `json:"createdBy"`
	CreatedAt              time.Time              `json:"createdAt"`
	NextRunAt              time.Time              `json:"nextRunAt"`
	LastRunAt              time.Time              `json:"lastRunAt"`
	LastRunStatus          string                 `json:"lastRunStatus"`
	LastRunError           string                 `json:"lastRunError"`
	RunCount               int                    `json:"runCount"`
	RecentRuns             []BotScheduleRunRecord `json:"recentRuns"`
}

func (s BotSchedule) IsRecurring() bool {
	return s.Cron != ""
}

func (s BotSchedule) IsBuiltIn() bool {
	return s.Kind != BotScheduleKindCustom
}

func DefaultBotSchedule() BotSchedule {
	return BotSchedule{
		Kind:                   BotScheduleKindCustom,
		StopWhenWorkItemClosed: true,
		Enabled:                true,
		CreatedBy:              "agent",
		CreatedAt:              time.Now().UTC(),
		RecentRuns:             []BotScheduleRunRecord{},
	}
}

type BotsDocument struct {
	Version             int             `json:"version"`
	IsBotMode           bool            `json:"isBotMode"`
	ActiveBotId         string          `json:"activeBotId"`
	ActiveChatId        string          `json:"activeChatId"`
	ActiveGroupId       string          `json:"activeGroupId"`
	ActiveGroupThreadId string          `json:"activeGroupThreadId"`
	Bots                []BotDefinition `json:"bots"`
}

func DefaultBotsDocument() BotsDocument {
	return BotsDocument{
		Version: 1,
		Bots:    []BotDefinition{},
	}
}

type BotHomeManifest struct {
	Version       int       `json:"version"`
	Id            string    `json:"id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	AgentId       string    `json:"agentId"`
	Model         string    `json:"model"`
	HostDeviceKey string    `json:"hostDeviceKey"`
	Color         string    `json:"color"`
	IsPaused      bool      `json:"isPaused"`
	HomeChatId    string    `json:"homeChatId"`
	Connectors    []string  `json:"connectors"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func DefaultBotHomeManifest() BotHomeManifest {
	return BotHomeManifest{
		Version:    1,
		Connectors: []string{},
	}
}

type BotShareConnectorDto struct {
	AppId         string `json:"appId"`
	DisplayName   string `json:"displayName"`
	Url           string `json:"url"`
	Transport     string `json:"transport"`
	AuthMode      string `json:"authMode"`
	VariableValue string `json:"variableValue"`
}

func DefaultBotShareConnectorDto() BotShareConnectorDto {
	return BotShareConnectorDto{
		Transport: "http",
		AuthMode:  "none",
	}
}

type BotSharePayload struct {
	Version                 int                    `json:"version"`
	Name                    string                 `json:"name"`
	AgentId                 string                 `json:"agentId"`
	Model                   string                 `json:"model"`
	Color                   string                 `json:"color"`
	Icon                    string                 `json:"icon"`
	TemplateId              string                 `json:"templateId"`
	PermissionMode          string                 `json:"permissionMode"`
	LookAroundEnabled       bool                   `json:"lookAroundEnabled"`
	LookAroundIntervalHours int                    `json:"lookAroundIntervalHours"`
	TidyUpMemoryEnabled     bool                   `json:"tidyUpMemoryEnabled"`
	StaleAfterDays          int                    `json:"staleAfterDays"`
	SetupNotes              string                 `json:"setupNotes"`
	SoulMarkdown            string                 `json:"soulMarkdown"`
	MemoryMarkdown          string                 `json:"memoryMarkdown"`
	Connectors              []BotShareConnectorDto `json:"connectors"`
	Channels                []BotShareChannelDto   `json:"channels"`
}

func DefaultBotSharePayload() BotSharePayload {
	return BotSharePayload{
		Version:                 1,
		AgentId:                 "claude",
		Color:                   "#5b5bd6",
		PermissionMode:          "same_as_chat",
		LookAroundEnabled:       true,
		LookAroundIntervalHours: 4,
		TidyUpMemoryEnabled:     true,
		StaleAfterDays:          5,
		Connectors:              []BotShareConnectorDto{},
		Channels:                []BotShareChannelDto{},
	}
}

type BotMcpServerEntry struct {
	Type    string            `json:"type"`
	Url     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

func DefaultBotMcpServerEntry() BotMcpServerEntry {
	return BotMcpServerEntry{
		Type: "http",
	}
}

type BotMcpFileDocument struct {
	McpServers map[string]BotMcpServerEntry `json:"mcpServers"`
}

type BotCalendarQuery struct {
	RangeStart                time.Time
	RangeEnd                  time.Time
	TimeZone                  *time.Location
	ScopeBotId                string
	IncludeCompleted          bool
	IncludeBuiltIn            bool
	StatusFilter              BotWorkItemStatus
	OverdueOnly               bool
	MaxOccurrencesPerSchedule int //default 200
}

type BotCalendarCheckpoint struct {
	BotID        string
	BotName      string
	BotColor     string
	ScheduleId   string
	WorkItemId   string
	Title        string
	At           time.Time
	IsPast       bool
	IsBuiltIn    bool
	RunStatus    string
	Summary      string
	Error        string
	TargetChatId string
}

type BotCalendarTaskBar struct {
	BotID            string
	BotName          string
	BotColor         string
	Item             BotWorkItem
	EffectiveStart   time.Time
	EffectiveEnd     time.Time
	HasExplicitStart bool
	HasExplicitDue   bool
	IsOverdue        bool
	Checkpoints      []BotCalendarCheckpoint
	LinkedSchedules  []BotSchedule
}

type BotCalendarUnscheduledTask struct {
	BotID    string
	BotName  string
	BotColor string
	Item     BotWorkItem
}

type BotCalendarDaySummary struct {
	Date            time.Time
	ActiveTaskCount int
	CheckpointCount int
	NeedsYouCount   int
	OverdueCount    int
}

type BotCalendarSnapshot struct {
	ScheduledTasks        []BotCalendarTaskBar
	UnscheduledTasks      []BotCalendarUnscheduledTask
	StandaloneCheckpoints []BotCalendarCheckpoint
	Days                  map[time.Time]BotCalendarDaySummary
	TotalActiveToday      int
	TotalOverdue          int
	TotalNeedsYou         int
}

type BotGroupPermissionMode string

const BotGroupPermissionAuto BotGroupPermissionMode = "auto"
const BotGroupPermissionAcceptEdits BotGroupPermissionMode = "accept_edits"
const BotGroupPermissionAsk BotGroupPermissionMode = "ask"
const BotGroupPermissionReadOnly BotGroupPermissionMode = "read_only"
const BotGroupPermissionNull BotGroupPermissionMode = "null"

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

type BotGroupReplyModeKind string

var BotGroupReplyModeBot BotGroupReplyModeKind = "Bot"
var BotGroupReplyModeAll BotGroupReplyModeKind = "All"
var BotGroupReplyModeMentions BotGroupReplyModeKind = "Mentions"

type BotGroupReplyMode struct {
	Kind  BotGroupReplyModeKind
	BotId string
}

func DefaultBotGroupReplyMode() *BotGroupReplyMode {
	return &BotGroupReplyMode{
		Kind: BotGroupReplyModeMentions,
	}
}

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

type BotGroupMemberReference struct {
	HostId   string
	BotId    string
	BotName  string
	BotColor string // "#5b5bd6";
	BotIcon  string
	BotImage string
	AgentId  string // "claude";
}

func (b *BotGroupMemberReference) MemberId() string {
	return CreateBotGroupMemberIdentity(b.HostId, b.BotId)
}

type BotGroupMember struct {
	BotId                  string
	Source                 *BotGroupMemberReference
	ChatId                 string
	StoppedThroughSequence int64
}

type BotGroupThread struct {
	Id            string
	Title         string
	Members       []BotGroupMember
	FormerChatIds []string
	CreatedAt     time.Time
}

type BotGroupLatestPreview struct {
	AuthorName string
	Text       string
	At         time.Time
}

const BotGroupDefinitionDefaultMaxHops = 6
const BotGroupDefinitionMaxMembers = 32

type BotGroupDefinition struct {
	Id               string
	Name             string
	HostDeviceKey    string
	WorkingDirectory string
	Revision         int
	ReplyMode        BotGroupReplyMode
	MaxHops          int
	PermissionMode   string
	Members          []BotGroupMember
	FormerChatIds    []string
	Threads          []BotGroupThread
	IsExpanded       bool
	IsUnread         bool
	Latest           *BotGroupLatestPreview
	CreatedAt        time.Time
}

func DefaultBotGroupDefinition() *BotGroupDefinition {
	return &BotGroupDefinition{
		Id:            uuid.NewString(),
		HostDeviceKey: "local",
		Revision:      1,
		MaxHops:       BotGroupDefinitionDefaultMaxHops,
		IsExpanded:    true,
	}
}

func (b *BotGroupDefinition) GetRoomMembers(threadId string) []BotGroupMember {
	if threadId == "" {
		return b.Members
	}
	for _, v := range b.Threads {
		if v.Id == threadId {
			return v.Members
		}
	}
	return b.Members
}

func (b *BotGroupDefinition) GetRoomFormerChatIds(threadId string) []string {
	if threadId == "" {
		return b.FormerChatIds
	}
	for _, v := range b.Threads {
		if v.Id == threadId {
			return v.FormerChatIds
		}
	}
	return b.FormerChatIds
}

type BotGroupTurnStatus string

var BotGroupTurnQueued BotGroupTurnStatus = "Queued"
var BotGroupTurnRunning BotGroupTurnStatus = "Running"
var BotGroupTurnCompleted BotGroupTurnStatus = "Completed"
var BotGroupTurnStopped BotGroupTurnStatus = "Stopped"
var BotGroupTurnFailed BotGroupTurnStatus = "Failed"

type BotGroupFileChange struct {
	Path         string
	Kind         string // "edit";
	AddedLines   int
	RemovedLines int
}

type BotGroupTurn struct {
	OperationId   string
	BotId         string
	Source        *BotGroupMemberReference
	BotName       string
	BotColor      string
	BotIcon       string
	AgentId       string
	ChatId        string
	Status        BotGroupTurnStatus // BotGroupTurnQueued;
	Reply         string
	Error         string
	HandedOff     []string
	ImpactedFiles []BotGroupFileChange
	CreatedAt     time.Time
	CompletedAt   *time.Time
}

type BotGroupMessage struct {
	Id                       string
	GroupId                  string
	ThreadId                 string
	Sequence                 int64
	IsOwner                  bool
	AuthorBotId              string
	AuthorBotName            string
	Text                     string
	RootRequestId            string
	RootSequence             int64
	HopDepth                 int
	RequesterBotId           string
	RequesterBotName         string
	IsMentionHandoff         bool
	HandoffContent           string
	HandoffSourceOperationId string
	PausedByHopLimit         bool
	PausedTargetBotIds       []string
	PausedSourceOperationId  string
	Turns                    []BotGroupTurn
	CreatedAt                time.Time
}

func (b *BotGroupMessage) EffectiveRootSequence() int64 {
	if b.RootSequence > 0 {
		return b.RootSequence
	}
	return b.Sequence
}

func (b *BotGroupMessage) EffectiveRootRequestId() string {
	if b.RootRequestId != "" {
		return b.RootRequestId
	}
	return b.Id
}

type BotGroupPendingDelivery struct {
	OperationId string
	MessageId   string
	GroupId     string
	ThreadId    string
	ContextJson string //"[]";
	CreatedAt   time.Time
}

type BotGroupsDocument struct {
	Version int // 1;
	Groups  []BotGroupDefinition
}

type BotGroupRoomDocument struct {
	Version           int // 1;
	GroupId           string
	NextSequence      int64 // 1;
	Messages          []BotGroupMessage
	PendingDeliveries []BotGroupPendingDelivery
}

const BotGroupContextBuilderMaxContextChars = 24_000
const BotGroupContextBuilderMaxSavedReplyChars = 16_000
const BotGroupContextBuilderHandoffExcerptBefore = 1_000
const BotGroupContextBuilderHandoffExcerptAfter = 3_000

type BotGroupContextBuilderContextEntry struct {
	AuthorKind string `json:"authorKind"`
	AuthorId   string `json:"authorId"`
	AuthorName string `json:"authorName"`
	Text       string `json:"text"`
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

func BuildTurnPromptEnvelope(groupName, selfBotName string, memberNames []string, incrementalContextJson string, message BotGroupMessage, originalOwnerMessage *BotGroupMessage) string {
	sb := strings.Builder{}
	sb.Grow(len(incrementalContextJson) + 512)

	sb.WriteString("[Octopus Bot Group: ")
	sb.WriteString(groupName)
	sb.WriteString(" | You are @")
	sb.WriteString(selfBotName)
	sb.WriteString(" | Members: ")
	for i := range memberNames {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString("@")
		sb.WriteString(memberNames[i])
	}
	sb.WriteString("]\n")
	sb.WriteString("Rules: Answer concisely as your role in this group. To hand off a follow-up to another member, address them with @MemberName outside code blocks. Do not address yourself or @everyone.\n")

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
