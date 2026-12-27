package core

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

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
	BotScheduleRunStatusSent      = "sent"
	BotScheduleRunStatusMissed    = "missed"
	BotScheduleRunStatusFailed    = "failed"
	BotScheduleRunStatusCoalesced = "coalesced"
)

type BotWorkItemActivitySnapshot struct {
	HasActiveExecution bool
	ActiveExecutors    []string
	LastActivityAt     *time.Time
	HasBlocker         bool
	BlockerSummary     string
}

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
	CoalesceWhenActive     bool                   // true;
	StaleAfterMinutes      int                    //30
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
	CollabMode       BotGroupCollabMode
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
		CollabMode:    BotGroupCollabOrchestratorLed,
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
	OperationId               string
	BotId                     string
	Source                    *BotGroupMemberReference
	BotName                   string
	BotColor                  string
	BotIcon                   string
	AgentId                   string
	ChatId                    string
	Status                    BotGroupTurnStatus // BotGroupTurnQueued;
	Reply                     string
	Error                     string
	HandedOff                 []string
	ImpactedFiles             []BotGroupFileChange
	CreatedAt                 time.Time
	CompletedAt               *time.Time
	WorkItemId                string
	VerificationState         BotGroupTurnVerificationState //BotGroupTurnVerificationNone;
	VerificationNote          string
	RetryOfOperationId        string
	Usage                     *BotTurnTokenUsage
	DuplicateDispatchDetected bool
	DuplicateDispatchNote     string
	StartedAt                 *time.Time
	LastActivityAt            *time.Time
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
	WorkItemId               string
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

// Execution scope allowed or requested for a cross-host Bot task delegation.
type BotDelegationScope int

const (
	BotDelegationScopeReadOnly BotDelegationScope = iota
	BotDelegationScopeWorkspace
	BotDelegationScopeCustom
)

// Lifecycle state of a cross-host delegated Bot task.
type BotDelegationTaskStatus int

const (
	BotDelegationTaskStatusPendingAuthorization BotDelegationTaskStatus = iota
	BotDelegationTaskStatusQueued
	BotDelegationTaskStatusRunning
	BotDelegationTaskStatusCompleted
	BotDelegationTaskStatusFailed
	BotDelegationTaskStatusRejected
	BotDelegationTaskStatusCanceled
)

// Direction of a cross-host delegation audit event.
type BotDelegationDirection int

const (
	BotDelegationDirectionOutbound BotDelegationDirection = iota
	BotDelegationDirectionInbound
)

// Immutable audit action recorded for cross-host delegation events and grant changes.
type BotDelegationAuditAction int

const (
	BotDelegationAuditActionRequested BotDelegationAuditAction = iota
	BotDelegationAuditActionAuthorized
	BotDelegationAuditActionRejected
	BotDelegationAuditActionStarted
	BotDelegationAuditActionCompleted
	BotDelegationAuditActionFailed
	BotDelegationAuditActionCanceled
	BotDelegationAuditActionResultReturned
	BotDelegationAuditActionGrantCreated
	BotDelegationAuditActionGrantUpdated
	BotDelegationAuditActionGrantRevoked
)

// Reachability and authorization classification for a paired remote host Bot.
type RemoteBotDiscoveryStatus int

const (
	RemoteBotDiscoveryStatusAuthorized RemoteBotDiscoveryStatus = iota
	RemoteBotDiscoveryStatusUnauthorized
	RemoteBotDiscoveryStatusHostOffline
	RemoteBotDiscoveryStatusUnsupported

	// This computer has no connection to the host and must not open one by itself.
	RemoteBotDiscoveryStatusHostNotConnected
)

// Explicit owner authorization rule permitting a source Bot to delegate tasks
// to a target Bot on another host.
type BotDelegationGrant struct {
	ID               string             `json:"id"`
	SourceHostID     string             `json:"sourceHostId"`
	SourceBotID      string             `json:"sourceBotId"`
	TargetHostID     string             `json:"targetHostId"`
	TargetBotID      string             `json:"targetBotId"`
	AllowedScope     BotDelegationScope `json:"allowedScope"`
	ScopeDescription string             `json:"scopeDescription"`
	CreatedAt        time.Time          `json:"createdAt"`
	ExpiresAt        *time.Time         `json:"expiresAt"`
	RevokedAt        *time.Time         `json:"revokedAt"`
	Note             string             `json:"note"`
}

func NewBotDelegationGrant() BotDelegationGrant {
	return BotDelegationGrant{
		ID:           newID(),
		SourceHostID: "local",
		AllowedScope: BotDelegationScopeReadOnly,
		CreatedAt:    time.Now().UTC(),
	}
}

// IsActive reports whether the grant is currently active.
func (g BotDelegationGrant) IsActive() bool {
	return g.IsActiveAt(time.Now())
}

func (g BotDelegationGrant) IsActiveAt(now time.Time) bool {
	return g.RevokedAt == nil &&
		(g.ExpiresAt == nil || g.ExpiresAt.After(now))
}

func (g BotDelegationGrant) AllowsScope(requestedScope BotDelegationScope) bool {
	switch g.AllowedScope {
	case BotDelegationScopeWorkspace:
		return requestedScope == BotDelegationScopeReadOnly ||
			requestedScope == BotDelegationScopeWorkspace

	case BotDelegationScopeReadOnly:
		return requestedScope == BotDelegationScopeReadOnly

	case BotDelegationScopeCustom:
		return requestedScope == BotDelegationScopeCustom ||
			requestedScope == BotDelegationScopeReadOnly

	default:
		return false
	}
}

func (g BotDelegationGrant) Matches(
	sourceHostID string,
	sourceBotID string,
	targetHostID string,
	targetBotID string,
	requestedScope BotDelegationScope,
	now time.Time,
	localDeviceID string,
) bool {
	if !g.IsActiveAt(now) || !g.AllowsScope(requestedScope) {
		return false
	}

	if !matchesSourceHost(g.SourceHostID, sourceHostID, localDeviceID) {
		return false
	}

	if g.SourceBotID != "*" && g.SourceBotID != sourceBotID {
		return false
	}

	if g.TargetHostID != targetHostID {
		return false
	}

	return g.TargetBotID == "*" || g.TargetBotID == targetBotID
}

func matchesSourceHost(
	grantSourceHostID string,
	requestSourceHostID string,
	localDeviceID string,
) bool {
	if grantSourceHostID == requestSourceHostID {
		return true
	}

	if localDeviceID == "" {
		return false
	}

	if strings.EqualFold(grantSourceHostID, "local") &&
		requestSourceHostID == localDeviceID {
		return true
	}

	if grantSourceHostID == localDeviceID &&
		strings.EqualFold(requestSourceHostID, "local") {
		return true
	}

	return false
}

// Persisted state for a single cross-host delegated Bot task.
type BotDelegationTask struct {
	TaskID              string                  `json:"taskId"`
	SourceHostID        string                  `json:"sourceHostId"`
	SourceBotID         string                  `json:"sourceBotId"`
	SourceBotName       string                  `json:"sourceBotName"`
	SourceChatID        string                  `json:"sourceChatId"`
	TargetHostID        string                  `json:"targetHostId"`
	TargetHostName      string                  `json:"targetHostName"`
	TargetBotID         string                  `json:"targetBotId"`
	TargetBotName       string                  `json:"targetBotName"`
	TargetChatID        string                  `json:"targetChatId"`
	Title               string                  `json:"title"`
	Prompt              string                  `json:"prompt"`
	Scope               BotDelegationScope      `json:"scope"`
	ScopeDescription    string                  `json:"scopeDescription"`
	Status              BotDelegationTaskStatus `json:"status"`
	CreatedAt           time.Time               `json:"createdAt"`
	StartedAt           *time.Time              `json:"startedAt"`
	CompletedAt         *time.Time              `json:"completedAt"`
	RedactedReport      string                  `json:"redactedReport"`
	Error               string                  `json:"error"`
	AutoReturnDelivered bool                    `json:"autoReturnDelivered"`
	AutoReturnPending   bool                    `json:"autoReturnPending"`
	GrantID             string                  `json:"grantId"`
}

func NewBotDelegationTask() BotDelegationTask {
	return BotDelegationTask{
		TaskID:       newID(),
		SourceHostID: "local",
		Scope:        BotDelegationScopeReadOnly,
		Status:       BotDelegationTaskStatusPendingAuthorization,
		CreatedAt:    time.Now().UTC(),
	}
}

// Immutable audit trail record persisted on the local host.
type BotDelegationAuditEntry struct {
	ID           string                   `json:"id"`
	Timestamp    time.Time                `json:"timestamp"`
	Direction    BotDelegationDirection   `json:"direction"`
	TaskID       string                   `json:"taskId"`
	SourceHostID string                   `json:"sourceHostId"`
	SourceBotID  string                   `json:"sourceBotId"`
	TargetHostID string                   `json:"targetHostId"`
	TargetBotID  string                   `json:"targetBotId"`
	Scope        BotDelegationScope       `json:"scope"`
	Action       BotDelegationAuditAction `json:"action"`
	Detail       string                   `json:"detail"`
}

// One entry returned by bidirectional remote Bot discovery.
type RemoteBotDiscoveryItem struct {
	HostID   string                   `json:"hostId"`
	HostName string                   `json:"hostName"`
	IsCloud  bool                     `json:"isCloud"`
	BotID    string                   `json:"botId"`
	BotName  string                   `json:"botName"`
	AgentID  string                   `json:"agentId"`
	Status   RemoteBotDiscoveryStatus `json:"status"`
	Reason   string                   `json:"reason"`
}

// Persisted document stored in bot-delegations.json.
type BotDelegationsDocument struct {
	Version int                       `json:"version"`
	Grants  []BotDelegationGrant      `json:"grants"`
	Tasks   []BotDelegationTask       `json:"tasks"`
	Audit   []BotDelegationAuditEntry `json:"audit"`
}

func NewBotDelegationsDocument() BotDelegationsDocument {
	return BotDelegationsDocument{
		Version: 1,
		Grants:  []BotDelegationGrant{},
		Tasks:   []BotDelegationTask{},
		Audit:   []BotDelegationAuditEntry{},
	}
}

// newID should use the project's existing ID generation implementation.
func newID() string {
	return uuid.NewString()
}

type BotGroupCollabMode string

var BotGroupCollabOrchestratorLed BotGroupCollabMode = "OrchestratorLed"
var BotGroupCollabParallelByNeed BotGroupCollabMode = "ParallelByNeed"
var BotGroupCollabIndependentReview BotGroupCollabMode = "IndependentReview"

// Verification status separating evidence-backed completions from bare replies and unconfirmable turns
type BotGroupTurnVerificationState string

var BotGroupTurnVerificationNone BotGroupTurnVerificationState = "None"
var BotGroupTurnVerificationVerified BotGroupTurnVerificationState = "Verified"
var BotGroupTurnVerificationNeedsVerification BotGroupTurnVerificationState = "NeedsVerification"
var BotGroupTurnVerificationUnconfirmed BotGroupTurnVerificationState = "Unconfirmed"

// Per-turn token and cost accounting, distinguishing isolated incremental usage from shared sessions
type BotTurnTokenUsage struct {
	ModelId string
	// Non-cached input tokens attributed to this turn.
	InputTokens         int64
	CacheReadTokens     int64
	CacheCreationTokens int64
	OutputTokens        int64
	EstimatedCostUsd    int64
	// True when tokens are isolated to this turn. False when collected from a shared long session that cannot
	// isolate per-task delta, so aggregators never falsely double-count it.
	IsIncremental   bool // true;
	AttributionNote string
}

// Audit entry for a single turn settled by <c>ReconcileGroupAsync</c>
type BotGroupReconcileItem struct {
	MessageId         string
	OperationId       string
	BotId             string
	BotName           string
	PreviousStatus    BotGroupTurnStatus
	NewStatus         BotGroupTurnStatus
	VerificationState BotGroupTurnVerificationState
	Reason            string
}

// Result returned by <c>ReconcileGroupAsync</c> summarizing live vs settled turns
type BotGroupReconcileResult struct {
	GroupId            string
	ActiveCount        int
	SettledCount       int
	SettledTurns       []BotGroupReconcileItem
	ActiveOperationIds []string
}

var ProviderErrorRegex = regexp.MustCompile(
	`(?i)(\b(?:region\s+(?:is\s+)?not\s+supported|unsupported\s+region|not\s+available\s+in\s+your\s+(?:country|region)|country,\s*region,\s*or\s*territory\s+not\s+supported|insufficient_quota|rate[\s_-]?limit(?:\s+exceeded|\s+reached)?|quota\s+exceeded|invalid_api_key|authentication\s+failed|unauthorized\s+access)\b|(?:\b(?:api|http|provider|request|upstream)\s*(?:error|failed(?:\s+with)?)\b.*?\b(?:401|403|429|500|502|503|504)\b)|(?:\b(?:401|403|429|502|503)\b.*?\b(?:forbidden|unauthorized|too\s+many\s+requests|bad\s+gateway|service\s+unavailable|region)\b)|(?:地区限制|不支持当前地区|所在地区不可用|额度不足|配额已用尽|请求频率超限))`,
)

var DeliveryEvidencePatterns = []*regexp.Regexp{
	// URL
	regexp.MustCompile(`(?i)https?://\S+`),

	// Git commit
	regexp.MustCompile(`(?i)\bcommit\s+[0-9a-f]{7,40}\b`),

	// Commit hash
	regexp.MustCompile(`(?i)\b[0-9a-f]{7,40}\s+\(`),

	// Issue / PR
	regexp.MustCompile(`(?i)#[0-9]{1,6}\b|\bPR\s*#?\d+\b`),

	// Build / Test commands
	regexp.MustCompile(`(?i)\b(?:dotnet\s+(?:build|test)|npm\s+(?:test|run\s+build)|pytest|cargo\s+test|go\s+(?:test|build)|git\s+(?:commit|diff|push))\b`),

	// Test results
	regexp.MustCompile(`(?i)\b\d+\s+(?:tests?\s+)?(?:passed|succeeded|failed|skipped)\b`),

	// Chinese test results
	regexp.MustCompile(`(?:通过|成功)\s*\d+\s*(?:个|项)?\s*(?:测试|用例)`),

	// File paths
	regexp.MustCompile(`(?i)\b[\w./\\-]+\.(?:cs|awaui|xaml|axaml|ts|tsx|js|jsx|json|xlf|md|yml|yaml|py|rs|go|sh|csproj|slnx|sql)\b`),

	// Diff statistics
	regexp.MustCompile(`[+-]\d+\s*/\s*[+-]\d+|\+\d+\s+-\d+`),

	// Metadata
	regexp.MustCompile(`(?i)(?:sha|提交|分支|产物|链接|diff|补丁)\s*[:：]\s*\S+`),
}

// HasDeliveryEvidence checks whether text contains delivery evidence.
func HasDeliveryEvidence(s string) bool {
	if s == "" {
		return false
	}

	if strings.Contains(s, "```") {
		return true
	}

	for _, pattern := range DeliveryEvidencePatterns {
		matches := pattern.FindAllStringIndex(s, -1)
		for _, match := range matches {
			// Simulate (?<!\w) for issue numbers.
			// Ignore #123 when preceded by an ASCII word character.
			if s[match[0]] == '#' && match[0] > 0 {
				prev := s[match[0]-1]
				if isWordByte(prev) {
					continue
				}
			}

			return true
		}
	}

	return false
}

func isWordByte(b byte) bool {
	return b == '_' ||
		b >= 'a' && b <= 'z' ||
		b >= 'A' && b <= 'Z' ||
		b >= '0' && b <= '9'
}

type BotGroupReplyAssessment struct {
	IsProviderError   bool
	Error             string
	VerificationState BotGroupTurnVerificationState
	VerificationNote  string
}

func BotGroupReplyAssessReply(reply string, impactedFiles []BotGroupFileChange) BotGroupReplyAssessment {
	providerError := TryExtractProviderError(reply)
	if providerError != "" {
		return BotGroupReplyAssessment{
			IsProviderError:   true,
			Error:             providerError,
			VerificationState: BotGroupTurnVerificationNone,
			VerificationNote:  providerError,
		}
	}

	if len(impactedFiles) > 0 {
		return BotGroupReplyAssessment{
			VerificationState: BotGroupTurnVerificationVerified,
			VerificationNote:  fmt.Sprintf("%d file(s) changed.", len(impactedFiles)),
		}
	}

	reply = strings.TrimSpace(reply)
	if reply != "" {
		return BotGroupReplyAssessment{
			VerificationState: BotGroupTurnVerificationNeedsVerification,
			VerificationNote:  "Empty reply; no delivery evidence recorded.",
		}
	}

	if HasDeliveryEvidence(reply) {
		return BotGroupReplyAssessment{
			VerificationState: BotGroupTurnVerificationVerified,
			VerificationNote:  "Reply contains concrete delivery evidence.",
		}
	}

	return BotGroupReplyAssessment{
		VerificationState: BotGroupTurnVerificationNeedsVerification,
		VerificationNote:  "Reply lacks concrete delivery evidence (files, test results, commit, or artifact).",
	}
}

const MaxErrorOnlyReplyLength = 420

func TryExtractProviderError(reply string) string {
	reply = strings.TrimSpace(reply)
	if reply == "" {
		return ""
	}

	if len(reply) > MaxErrorOnlyReplyLength || strings.Contains(reply, "```") {
		return ""
	}

	if !ProviderErrorRegex.MatchString(reply) {
		return ""
	}

	firstLine := reply
	s := strings.Split(reply, "\r\n")
	if len(s) > 0 {
		firstLine = s[0]
	}
	if len(firstLine) > 200 {
		return firstLine[:200] + "..."
	}
	return firstLine
}

type BotTokenUsageBucket struct {
	NonCachedInputTokens int64
	CacheReadTokens      int64
	CacheCreationTokens  int64
	OutputTokens         int64
	EstimatedCostUsd     int64
}

func (b *BotTokenUsageBucket) TotalTokens() int64 {
	return b.NonCachedInputTokens + b.CacheReadTokens + b.CacheCreationTokens + b.OutputTokens
}

func (b *BotTokenUsageBucket) HasUsage() bool {
	return b.TotalTokens() > 0 || b.EstimatedCostUsd > 0
}

func (b *BotTokenUsageBucket) Add(usage BotTurnTokenUsage) BotTokenUsageBucket {
	cost := usage.EstimatedCostUsd + b.EstimatedCostUsd
	return BotTokenUsageBucket{
		NonCachedInputTokens: b.NonCachedInputTokens + max(0, usage.InputTokens),
		CacheReadTokens:      b.CacheReadTokens + max(0, usage.CacheReadTokens),
		CacheCreationTokens:  b.CacheCreationTokens + max(0, usage.CacheCreationTokens),
		OutputTokens:         b.OutputTokens + max(0, usage.OutputTokens),
		EstimatedCostUsd:     cost,
	}
}

type BotRoleUsageEntry struct {
	BotId           string
	BotName         string
	AgentId         string
	TurnCount       int
	RetryCount      int
	FailedCount     int
	ExecutionTime   time.Duration
	AttributedUsage BotTokenUsageBucket
}

type BotModelUsageEntry struct {
	ModelId         string
	TurnCount       int
	AttributedUsage BotTokenUsageBucket
}

func NewBotModelUsageEntry(modelId string,
	turnCount int,
	attributedUsage BotTokenUsageBucket) *BotModelUsageEntry {
	return &BotModelUsageEntry{
		ModelId:         modelId,
		TurnCount:       turnCount,
		AttributedUsage: attributedUsage,
	}
}

type BotUnattributedSessionEntry struct {
	OperationId   string
	BotId         string
	BotName       string
	ModelId       string
	Note          string
	SessionTokens BotTokenUsageBucket
}

type BotWorkItemSubRunEntry struct {
	Id          string
	BotId       string
	BotName     string
	AgentId     string
	CreatedAt   time.Time
	StartedAt   *time.Time
	CompletedAt *time.Time
	IsFailed    bool
	IsRetry     bool
	Usage       *BotTurnTokenUsage
}

type BotWorkItemMetrics struct {
	WorkItemId             string
	WorkItemNumber         int
	Title                  string
	WallElapsed            time.Duration
	EffectiveExecutionTime time.Duration
	QueuedTime             time.Duration
	WaitingTime            time.Duration
	RetryTime              time.Duration
	TotalTurns             int
	CompletedTurns         int
	VerifiedTurns          int
	NeedsVerificationTurns int
	UnconfirmedTurns       int
	FailedTurns            int
	RetryCount             int
	DuplicateDispatchCount int
	ScheduledSentCount     int
	CoalescedWakeupCount   int
	ScheduledFailedCount   int
	ScheduledMissedCount   int
	AttributedUsage        BotTokenUsageBucket
	UnattributedSessions   []BotUnattributedSessionEntry
	ByBot                  []BotRoleUsageEntry
	ByModel                []BotModelUsageEntry
}

func (b *BotWorkItemMetrics) HasAnyActivity() bool {
	return b.TotalTurns > 0 || b.ScheduledSentCount > 0 || b.CoalescedWakeupCount > 0 || b.ScheduledFailedCount > 0 || b.ScheduledMissedCount > 0 || b.AttributedUsage.HasUsage() || len(b.UnattributedSessions) > 0
}

func (b *BotWorkItemMetrics) FormatCompactSummary(zh bool) string {
	parts := []string{}
	if b.EffectiveExecutionTime > 0 {
		if zh {
			parts = append(parts, fmt.Sprintf("执行 %s", BotWorkItemMetricsFormatDuration(b.EffectiveExecutionTime)))
		} else {
			parts = append(parts, fmt.Sprintf("exec %s", BotWorkItemMetricsFormatDuration(b.EffectiveExecutionTime)))
		}
	} else if b.WallElapsed > 0 && b.HasAnyActivity() {
		if zh {
			parts = append(parts, fmt.Sprintf("耗时 %s", BotWorkItemMetricsFormatDuration(b.WallElapsed)))
		} else {
			parts = append(parts, fmt.Sprintf("elapsed %s", BotWorkItemMetricsFormatDuration(b.WallElapsed)))
		}
	}

	if b.CoalescedWakeupCount > 0 {
		if zh {
			parts = append(parts, fmt.Sprintf("已合并唤醒 %d", b.CoalescedWakeupCount))
		} else {
			parts = append(parts, fmt.Sprintf("coalesced %d", b.CoalescedWakeupCount))
		}
	}

	if b.AttributedUsage.HasUsage() {
		parts = append(parts, fmt.Sprintf("%s tok", BotWorkItemMetricsFormatTokens(b.AttributedUsage.TotalTokens())))
	} else if len(b.UnattributedSessions) > 0 {
		if zh {
			parts = append(parts, fmt.Sprintf("共享会话×%d", len(b.UnattributedSessions)))
		} else {
			parts = append(parts, fmt.Sprintf("%d shared", len(b.UnattributedSessions)))
		}
	}

	return strings.Join(parts, " · ")
}

func BotWorkItemMetricsFormatTokens(tokens int64) string {
	if tokens >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(tokens)/1_000_000.0)
	}
	if tokens >= 1_000 {
		return fmt.Sprintf("%.1fk", float64(tokens)/1_000.0)
	}
	return fmt.Sprintf("%d", tokens)
}

func BotWorkItemMetricsFormatDuration(span time.Duration) string {
	if span < 0 {
		span = 0
	}

	if span >= time.Hour {
		return fmt.Sprintf("%dh %dm", int(span.Hours()), int(span.Minutes())%60)
	}

	if span >= time.Minute {
		return fmt.Sprintf("%dm %ds", int(span.Minutes()), int(span.Seconds())%60)
	}

	return fmt.Sprintf("%ds", int(math.Round(span.Seconds())))
}

type BotRoleAccumulator struct {
	BotId         string
	BotName       string
	AgentId       string
	TurnCount     int
	RetryCount    int
	FailedCount   int
	ExecutionTime time.Duration
	Usage         BotTokenUsageBucket
}

func (b *BotRoleAccumulator) AttributedUsageTotal() int64 {
	return b.Usage.TotalTokens()
}

func NewBotRoleAccumulator(botId, botName, agentId string) *BotRoleAccumulator {
	return &BotRoleAccumulator{
		BotId:   botId,
		BotName: botName,
		AgentId: agentId,
	}
}

type ModelAccumulator struct {
	ModelId   string
	TurnCount int
	Usage     BotTokenUsageBucket
}

func NewModelAccumulator(modelId string) *ModelAccumulator {
	return &ModelAccumulator{
		ModelId: modelId,
	}
}

type BotWorkItemMetricsTimeDto struct {
	Start time.Time
	End   time.Time
}

func BotWorkItemMetricsMergeAndSum(intervals []BotWorkItemMetricsTimeDto) time.Duration {
	if len(intervals) == 0 {
		return 0
	}

	slices.SortFunc(intervals, func(a, b BotWorkItemMetricsTimeDto) int {
		return a.Start.Compare(b.Start)
	})

	currentStart := intervals[0].Start
	currentEnd := intervals[0].End
	var total time.Duration

	for i := 1; i < len(intervals); i++ {
		next := intervals[i]
		if next.End.Before(next.Start) {
			continue
		}
		if next.Start.Before(currentEnd) {
			if next.End.After(currentEnd) {
				currentEnd = next.End
			}
		} else {
			if currentEnd.After(currentStart) {
				total += currentEnd.Sub(currentStart)
			}
			currentStart = next.Start
			currentEnd = next.End
		}
	}

	if currentEnd.After(currentStart) {
		total += currentEnd.Sub(currentStart)
	}
	return total
}

func BotWorkItemMetricsAggregate(
	item BotWorkItem,
	linkedTurns []BotGroupTurn,
	linkedSchedules []BotSchedule,
	subRuns []BotWorkItemSubRunEntry,
	now *time.Time) BotWorkItemMetrics {
	clockNow := time.Now()
	if now != nil {
		clockNow = *now
	}

	executionIntervals := []BotWorkItemMetricsTimeDto{}
	activeOrQueuedIntervals := []BotWorkItemMetricsTimeDto{}
	var queuedTime time.Duration
	var retryTime time.Duration

	totalTurns := 0
	completedTurns := 0
	verifiedTurns := 0
	needsVerificationTurns := 0
	unconfirmedTurns := 0
	failedTurns := 0
	retryCount := 0
	duplicateCount := 0

	attributedTotal := BotTokenUsageBucket{}
	unattributed := []BotUnattributedSessionEntry{}
	byBot := map[string]BotRoleAccumulator{}
	byModel := map[string]ModelAccumulator{}

	earliest := item.CreatedAt
	latest := item.CompletedAt
	if latest.IsZero() {
		latest = item.UpdatedAt
	}

	if latest.Before(earliest) {
		latest = earliest
	}

	considerBounds := func(start, end time.Time) {
		if start.Before(earliest) {
			earliest = start
		}
		if end.After(latest) {
			latest = end
		}
	}

	recordUsage := func(
		operationId,
		botId,
		botName string,
		usage *BotTurnTokenUsage,
		botAcc *BotRoleAccumulator) {
		if usage == nil {
			return
		}

		if !usage.IsIncremental {
			note := "Shared session token usage cannot be isolated to this work item; excluded from totals to prevent double-counting."
			if usage.AttributionNote == "" {
				note = usage.AttributionNote
			}

			e := BotTokenUsageBucket{}
			unattributed = append(unattributed, BotUnattributedSessionEntry{
				OperationId:   operationId,
				BotId:         botId,
				BotName:       botName,
				ModelId:       usage.ModelId,
				Note:          note,
				SessionTokens: e.Add(*usage),
			})
			return
		}

		attributedTotal = attributedTotal.Add(*usage)
		botAcc.Usage = botAcc.Usage.Add(*usage)

		modelKey := "unknown"
		if usage.ModelId != "" {
			modelKey = strings.TrimSpace(usage.ModelId)
		}

		modelAcc, ok := byModel[modelKey]
		if ok {
			modelAcc = *NewModelAccumulator(modelKey)
		}
		modelAcc.TurnCount++
		modelAcc.Usage = modelAcc.Usage.Add(*usage)
		byModel[modelKey] = modelAcc
	}

	for i := range linkedTurns {
		turn := linkedTurns[i]
		totalTurns++

		isRetry := turn.RetryOfOperationId != ""
		if isRetry {
			retryCount++
		}
		if turn.DuplicateDispatchDetected {
			duplicateCount++
		}

		if turn.Status == BotGroupTurnCompleted {
			completedTurns++
		}
		if turn.Status == BotGroupTurnFailed {
			failedTurns++
		}

		switch turn.VerificationState {
		case BotGroupTurnVerificationVerified:
			verifiedTurns++
		case BotGroupTurnVerificationNeedsVerification:
			needsVerificationTurns++
		case BotGroupTurnVerificationUnconfirmed:
			unconfirmedTurns++
		}

		created := turn.CreatedAt
		started := turn.StartedAt
		ended := turn.CompletedAt
		if ended == nil {
			if turn.Status == BotGroupTurnRunning || turn.Status == BotGroupTurnQueued {
				ended = new(clockNow)
			} else {
				ended = turn.LastActivityAt
			}
		}
		if ended == nil {
			ended = started
		}
		if ended == nil {
			ended = new(created)
		}

		if ended.Before(created) {
			ended = new(created)
		}
		considerBounds(created, *ended)

		if started != nil && started.After(created) {
			qEnd := started
			if started.After(*ended) {
				qEnd = ended
			}
			queuedTime += qEnd.Sub(created)
			activeOrQueuedIntervals = append(activeOrQueuedIntervals, BotWorkItemMetricsTimeDto{
				Start: created,
				End:   *qEnd,
			})
		}

		execStart := started
		if execStart == nil {
			execStart = new(created)
		}
		if execStart.After(*ended) {
			execStart = ended
		}
		var execDuration = ended.Sub(*execStart)
		if turn.Status != BotGroupTurnQueued && execDuration > 0 {
			executionIntervals = append(executionIntervals, BotWorkItemMetricsTimeDto{
				Start: *execStart,
				End:   *ended,
			})
			activeOrQueuedIntervals = append(activeOrQueuedIntervals, BotWorkItemMetricsTimeDto{
				Start: *execStart,
				End:   *ended,
			})
			if isRetry {
				retryTime += execDuration
			}
		}

		botKey := turn.BotId
		if turn.BotId == "" {
			botKey = turn.BotName
		}
		botAcc, ok := byBot[botKey]
		if !ok {
			botAcc = *NewBotRoleAccumulator(turn.BotId, turn.BotName, turn.AgentId)
		}
		botAcc.TurnCount++
		if isRetry {
			botAcc.RetryCount++
		}
		if turn.Status == BotGroupTurnFailed {
			botAcc.FailedCount++
		}
		if turn.Status != BotGroupTurnQueued && execDuration > 0 {
			botAcc.ExecutionTime += execDuration
		}
		recordUsage(turn.OperationId, turn.BotId, turn.BotName, turn.Usage, &botAcc)
		byBot[botKey] = botAcc
	}

	for i := range subRuns {
		sub := subRuns[i]
		totalTurns++
		if sub.IsRetry {
			retryCount++
		}
		if sub.IsFailed {
			failedTurns++
		} else if sub.CompletedAt != nil {
			completedTurns++
		}

		created := sub.CreatedAt
		ended := sub.CompletedAt
		if ended == nil {
			ended = new(clockNow)
		}
		if ended.Before(created) {
			ended = new(created)
		}
		considerBounds(created, *ended)

		if sub.StartedAt != nil && sub.StartedAt.After(created) {
			qEnd := sub.StartedAt
			if sub.StartedAt.After(*ended) {
				qEnd = ended
			}
			queuedTime += qEnd.Sub(created)
			activeOrQueuedIntervals = append(activeOrQueuedIntervals, BotWorkItemMetricsTimeDto{
				Start: created,
				End:   *qEnd,
			})
		}

		execStart := sub.StartedAt
		if execStart == nil {
			execStart = new(created)
		}
		if execStart.After(*ended) {
			execStart = ended
		}
		var execDuration = ended.Sub(*execStart)
		if execDuration > 0 {
			executionIntervals = append(executionIntervals, BotWorkItemMetricsTimeDto{
				Start: *execStart,
				End:   *ended,
			})
			activeOrQueuedIntervals = append(activeOrQueuedIntervals, BotWorkItemMetricsTimeDto{
				Start: *execStart,
				End:   *ended,
			})
			if sub.IsRetry {
				retryTime += execDuration
			}
		}

		botKey := sub.BotId
		if botKey == "" {
			botKey = sub.BotName
		}
		botAcc, ok := byBot[botKey]
		if !ok {
			botAcc = *NewBotRoleAccumulator(sub.BotId, sub.BotName, sub.AgentId)
		}
		botAcc.TurnCount++
		if sub.IsRetry {
			botAcc.RetryCount++
		}
		if sub.IsFailed {
			botAcc.FailedCount++
		}
		if execDuration > 0 {
			botAcc.ExecutionTime += execDuration
		}
		recordUsage(sub.Id, sub.BotId, sub.BotName, sub.Usage, &botAcc)
		byBot[botKey] = botAcc
	}

	var sentCount = 0
	var coalescedCount = 0
	var schedFailedCount = 0
	var missedCount = 0
	for i := range linkedSchedules {
		var runs = linkedSchedules[i].RecentRuns
		for r := range runs {
			var run = runs[r]
			runEnd := run.ExecutedAt
			if run.DurationMs > 0 {
				runEnd = runEnd.Add(time.Duration(run.DurationMs) * time.Millisecond)
			}

			considerBounds(run.ExecutedAt, runEnd)

			switch run.Status {
			case BotScheduleRunStatusSent:
				sentCount++
			case BotScheduleRunStatusCoalesced:
				coalescedCount++
			case BotScheduleRunStatusFailed:
				schedFailedCount++
			case BotScheduleRunStatusMissed:
				missedCount++
			}
		}
	}

	var wallEnd = item.CompletedAt
	if wallEnd.IsZero() {
		if item.IsClosed() {
			wallEnd = latest
		} else {
			if clockNow.After(latest) {
				wallEnd = clockNow
			} else {
				wallEnd = latest
			}
		}
	}
	if wallEnd.Before(earliest) {
		wallEnd = earliest
	}
	var wallElapsed = wallEnd.Sub(earliest)
	var effectiveExec = BotWorkItemMetricsMergeAndSum(executionIntervals)
	var coveredByWorkOrQueue = BotWorkItemMetricsMergeAndSum(activeOrQueuedIntervals)
	var waitingTime time.Duration
	if wallElapsed > coveredByWorkOrQueue {
		waitingTime = wallElapsed - coveredByWorkOrQueue
	}

	botEntries := []BotRoleUsageEntry{}
	byBots := slices.Collect(maps.Values(byBot))

	slices.SortFunc(byBots, func(a, b BotRoleAccumulator) int {
		i := cmp.Compare(b.AttributedUsageTotal(), a.AttributedUsageTotal())
		if i != 0 {
			return i
		}
		i = cmp.Compare(b.ExecutionTime, a.ExecutionTime)
		if i != 0 {
			return i
		}
		return strings.Compare(a.BotName, b.BotName)
	})

	for _, b := range byBots {
		botEntries = append(botEntries, BotRoleUsageEntry{
			BotId:           b.BotId,
			BotName:         b.BotName,
			AgentId:         b.AgentId,
			TurnCount:       b.TurnCount,
			RetryCount:      b.RetryCount,
			FailedCount:     b.FailedCount,
			ExecutionTime:   b.ExecutionTime,
			AttributedUsage: b.Usage,
		})
	}

	byModels := slices.Collect(maps.Values(byModel))
	slices.SortFunc(byModels, func(a, b ModelAccumulator) int {
		i := cmp.Compare(b.Usage.TotalTokens(), a.Usage.TotalTokens())
		if i != 0 {
			return i
		}
		return strings.Compare(a.ModelId, b.ModelId)
	})

	modelEntries := []BotModelUsageEntry{}
	for _, m := range byModels {
		modelEntries = append(modelEntries, *NewBotModelUsageEntry(m.ModelId, m.TurnCount, m.Usage))
	}

	return BotWorkItemMetrics{
		WorkItemId:             item.Id,
		WorkItemNumber:         item.Number,
		Title:                  item.Title,
		WallElapsed:            wallElapsed,
		EffectiveExecutionTime: effectiveExec,
		QueuedTime:             queuedTime,
		WaitingTime:            waitingTime,
		RetryTime:              retryTime,
		TotalTurns:             totalTurns,
		CompletedTurns:         completedTurns,
		VerifiedTurns:          verifiedTurns,
		NeedsVerificationTurns: needsVerificationTurns,
		UnconfirmedTurns:       unconfirmedTurns,
		FailedTurns:            failedTurns,
		RetryCount:             retryCount,
		DuplicateDispatchCount: duplicateCount,
		ScheduledSentCount:     sentCount,
		CoalescedWakeupCount:   coalescedCount,
		ScheduledFailedCount:   schedFailedCount,
		ScheduledMissedCount:   missedCount,
		AttributedUsage:        attributedTotal,
		UnattributedSessions:   unattributed,
		ByBot:                  botEntries,
		ByModel:                modelEntries,
	}
}
