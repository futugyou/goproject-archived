package core

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/futugyou/yatsume-unagi/cron"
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

// a<b
func compareDateOnly(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()

	return ay < by ||
		(ay == by && am < bm) ||
		(ay == by && am == bm && ad < bd)
}

// false.CompareTo(false)	0
// false.CompareTo(true)	-1
// true.CompareTo(false)	1
// true.CompareTo(true)	0
func compareBool(a, b bool) int {
	if a == b {
		return 0
	}
	if !a {
		return -1
	}
	return 1
}

func ProjectBotCalendarSnapshot(bots []*BotDefinition, query BotCalendarQuery, today time.Time) BotCalendarSnapshot {
	scheduledTasks := []BotCalendarTaskBar{}
	unscheduledTasks := []BotCalendarUnscheduledTask{}
	standaloneCheckpoints := []BotCalendarCheckpoint{}
	totalActiveToday := 0
	totalOverdue := 0
	totalNeedsYou := 0

	for _, bot := range bots {
		if query.ScopeBotId != "" && !strings.EqualFold(bot.Id, query.ScopeBotId) {
			continue
		}

		schedulesByWorkItem := map[string][]BotSchedule{}
		for _, schedule := range bot.Schedules {
			if schedule.WorkItemId != "" {
				list, ok := schedulesByWorkItem[schedule.WorkItemId]
				if !ok {
					list = []BotSchedule{}
				}
				list = append(list, schedule)
				schedulesByWorkItem[schedule.WorkItemId] = list
			}
		}

		liveWorkItemIds := []string{}
		for _, v := range bot.Items {
			if !slices.Contains(liveWorkItemIds, v.Id) {
				liveWorkItemIds = append(liveWorkItemIds, v.Id)
			}
		}

		for _, item := range bot.Items {
			overdue := item.IsOverdue(today)
			if overdue {
				totalOverdue++
			}
			if item.Status == BotWorkItemNeedsYou {
				totalNeedsYou++
			}

			if item.HasScheduleDates() && !item.IsClosed() {
				s, e := item.ResolveEffectiveRange(today)
				if compareDateOnly(s, today) && compareDateOnly(today, e) || overdue {
					totalActiveToday++
				}
			}

			if !item.MatchesFilters(overdue, query) {
				continue
			}

			if !item.HasScheduleDates() {
				unscheduledTasks = append(unscheduledTasks, BotCalendarUnscheduledTask{
					BotID:    bot.Id,
					BotName:  bot.Name,
					BotColor: bot.Color,
					Item:     item,
				})
				continue
			}

			effStart, effEnd := item.ResolveEffectiveRange(today)
			linked := schedulesByWorkItem[item.Id]
			if linked == nil {
				linked = []BotSchedule{}
			}
			cps := []BotCalendarCheckpoint{}
			for _, sch := range linked {
				if !query.IncludeBuiltIn && sch.IsBuiltIn() {
					continue
				}
				cps = collectScheduleCheckpoints(bot, sch, query, today, cps)
			}

			slices.SortFunc(cps, func(a, b BotCalendarCheckpoint) int {
				return a.At.Compare(b.At)
			})

			intersectsRange := effEnd.After(query.RangeStart) && effStart.Before(query.RangeEnd)
			overdueVisible := overdue && today.After(query.RangeStart) && effStart.Before(query.RangeEnd)
			if intersectsRange || overdueVisible || len(cps) > 0 {
				scheduledTasks = append(scheduledTasks, BotCalendarTaskBar{
					BotID:            bot.Id,
					BotName:          bot.Name,
					BotColor:         bot.Color,
					Item:             item,
					EffectiveStart:   effStart,
					EffectiveEnd:     effEnd,
					HasExplicitStart: !item.StartAt.IsZero(),
					HasExplicitDue:   !item.DueAt.IsZero(),
					IsOverdue:        overdue,
					Checkpoints:      cps,
					LinkedSchedules:  linked,
				})
			}
		}

		// Standalone schedules (not bound to an existing work item).
		for _, schedule := range bot.Schedules {
			if schedule.WorkItemId != "" && slices.Contains(liveWorkItemIds, schedule.WorkItemId) {
				continue
			}

			if !query.IncludeBuiltIn && schedule.IsBuiltIn() {
				continue
			}
			if !query.IncludeCompleted && schedule.IsCompleted {
				continue
			}
			if query.OverdueOnly {
				continue
			}
			standaloneCheckpoints = collectScheduleCheckpoints(bot, schedule, query, today, standaloneCheckpoints)
		}
	}

	slices.SortFunc(scheduledTasks, func(a, b BotCalendarTaskBar) int {
		closedCmp := compareBool(a.Item.IsClosed(), b.Item.IsClosed())
		if closedCmp != 0 {
			return closedCmp
		}
		overdueCmp := compareBool(b.IsOverdue, a.IsOverdue)
		if overdueCmp != 0 {
			return overdueCmp
		}
		startCmp := a.EffectiveStart.Compare(b.EffectiveStart)
		if startCmp != 0 {
			return startCmp
		}
		return cmp.Compare(a.Item.Number, b.Item.Number)
	})

	slices.SortFunc(standaloneCheckpoints, func(a, b BotCalendarCheckpoint) int {
		return a.At.Compare(b.At)
	})

	days := buildDaySummaries(scheduledTasks, standaloneCheckpoints, query)
	return BotCalendarSnapshot{
		ScheduledTasks:        scheduledTasks,
		UnscheduledTasks:      unscheduledTasks,
		StandaloneCheckpoints: standaloneCheckpoints,
		Days:                  days,
		TotalActiveToday:      totalActiveToday,
		TotalOverdue:          totalOverdue,
		TotalNeedsYou:         totalNeedsYou,
	}
}

func collectScheduleCheckpoints(bot *BotDefinition, schedule BotSchedule, query BotCalendarQuery, now time.Time, raw []BotCalendarCheckpoint) []BotCalendarCheckpoint {
	target := slices.Clone(raw)
	firstLine := func(text string) string {
		if text == "" {
			return ""
		}
		lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
		line := ""
		if len(lines) > 0 {
			line = lines[0]
		}
		if len(line) > 80 {
			return line[:80]
		}
		return line
	}

	title := strings.TrimSpace(schedule.Title)
	if title == "" {
		title = firstLine(schedule.Prompt)
	}
	chatId := schedule.ChatId
	if chatId == "" {
		chatId = bot.HomeChatId
	}

	seenPastMinutes := []int64{}
	for _, run := range schedule.RecentRuns {
		ts := run.ExecutedAt
		if ts.IsZero() {
			ts = run.ScheduledAt
		}
		if ts.Before(query.RangeStart) || ts.After(query.RangeEnd) {
			continue
		}

		seenPastMinute := ts.Unix() / 60
		if !slices.Contains(seenPastMinutes, seenPastMinute) {
			seenPastMinutes = append(seenPastMinutes, seenPastMinute)
		}

		target = append(target, BotCalendarCheckpoint{
			BotID:        bot.Id,
			BotName:      bot.Name,
			BotColor:     bot.Color,
			ScheduleId:   schedule.Id,
			WorkItemId:   schedule.WorkItemId,
			Title:        title,
			At:           now,
			IsPast:       true,
			IsBuiltIn:    schedule.IsBuiltIn(),
			RunStatus:    run.Status,
			Summary:      run.Summary,
			Error:        run.Error,
			TargetChatId: chatId,
		})
	}

	// Backward compatibility for schedules created before RecentRuns existed.
	if len(schedule.RecentRuns) == 0 && !schedule.LastRunAt.IsZero() && schedule.LastRunAt.After(query.RangeStart) && schedule.LastRunAt.Before(query.RangeEnd) {
		seenPastMinute := schedule.LastRunAt.Unix() / 60
		if !slices.Contains(seenPastMinutes, seenPastMinute) {
			seenPastMinutes = append(seenPastMinutes, seenPastMinute)
		}
		target = append(target, BotCalendarCheckpoint{
			BotID:        bot.Id,
			BotName:      bot.Name,
			BotColor:     bot.Color,
			ScheduleId:   schedule.Id,
			WorkItemId:   schedule.WorkItemId,
			Title:        title,
			At:           schedule.LastRunAt,
			IsPast:       true,
			IsBuiltIn:    schedule.IsBuiltIn(),
			RunStatus:    schedule.LastRunStatus,
			Error:        schedule.LastRunError,
			TargetChatId: chatId,
		})
	}

	if !schedule.Enabled || schedule.IsCompleted {
		return target
	}

	if !schedule.IsRecurring() {
		runAt := schedule.NextRunAt
		if runAt.IsZero() {
			runAt = schedule.RunAt
		}
		if !runAt.IsZero() && runAt.After(query.RangeStart) && runAt.Before(query.RangeEnd) && !slices.Contains(seenPastMinutes, runAt.Unix()/60) {
			target = append(target, BotCalendarCheckpoint{
				BotID:        bot.Id,
				BotName:      bot.Name,
				BotColor:     bot.Color,
				ScheduleId:   schedule.Id,
				WorkItemId:   schedule.WorkItemId,
				Title:        title,
				At:           runAt,
				IsPast:       runAt.Before(now),
				IsBuiltIn:    schedule.IsBuiltIn(),
				TargetChatId: chatId,
			})
		}
		return target
	}

	expr, err := cron.Parse(schedule.Cron)
	if err != nil {
		return target
	}

	var futureStart time.Time
	if now.After(query.RangeStart) {
		futureStart = now
	} else {
		futureStart = query.RangeStart
	}

	if !schedule.StartsAt.IsZero() && schedule.StartsAt.After(futureStart) {
		futureStart = schedule.StartsAt
	}

	futureEnd := query.RangeEnd
	if !schedule.EndsAt.IsZero() && schedule.EndsAt.Before(futureEnd) {
		futureEnd = schedule.EndsAt
	}
	if futureEnd.Before(futureStart) {
		return target
	}

	remainingQuota := query.MaxOccurrencesPerSchedule
	if schedule.MaxRuns >= 0 {
		remainingQuota = max(0, schedule.MaxRuns-schedule.RunCount)
	}

	limit := min(query.MaxOccurrencesPerSchedule, remainingQuota)
	if limit <= 0 {
		return target
	}

	for _, occ := range expr.Occurrences(futureStart, futureEnd, limit) {
		if slices.Contains(seenPastMinutes, occ.Unix()/60) {
			continue
		}
		target = append(target, BotCalendarCheckpoint{
			BotID:        bot.Id,
			BotName:      bot.Name,
			BotColor:     bot.Color,
			ScheduleId:   schedule.Id,
			WorkItemId:   schedule.WorkItemId,
			Title:        title,
			At:           occ,
			IsPast:       false,
			IsBuiltIn:    schedule.IsBuiltIn(),
			TargetChatId: chatId,
		})
	}

	return target
}

func buildDaySummaries(tasks []BotCalendarTaskBar, standalone []BotCalendarCheckpoint, query BotCalendarQuery) map[time.Time]BotCalendarDaySummary {
	activeCounts := map[time.Time]int{}
	cpCounts := map[time.Time]int{}
	needsCounts := map[time.Time]int{}
	overdueCounts := map[time.Time]int{}
	startDay := query.RangeStart
	endDay := query.RangeEnd

	getValueOrDefault := func(a map[time.Time]int, k time.Time) int {
		if v, ok := a[k]; ok {
			return v
		}
		return 0
	}

	for _, bar := range tasks {
		s := bar.EffectiveStart
		e := bar.EffectiveEnd
		if s.Before(startDay) {
			s = startDay
		}
		if e.After(endDay) {
			e = endDay
		}

		for d := s; d.Before(e); d = d.Add(24 * time.Hour) {
			if !bar.Item.IsClosed() {
				activeCounts[d] = getValueOrDefault(activeCounts, d) + 1
			}
			if bar.Item.Status == BotWorkItemNeedsYou {
				needsCounts[d] = getValueOrDefault(needsCounts, d) + 1
			}
		}
		if bar.IsOverdue {
			dueDay := bar.EffectiveEnd
			if dueDay.After(startDay) && dueDay.Before(endDay) {
				overdueCounts[dueDay] = getValueOrDefault(overdueCounts, dueDay) + 1
			}
		}
		for _, cp := range bar.Checkpoints {
			cpCounts[cp.At] = getValueOrDefault(cpCounts, cp.At) + 1
		}
	}

	for _, cp := range standalone {
		cpCounts[cp.At] = getValueOrDefault(cpCounts, cp.At) + 1
	}

	result := map[time.Time]BotCalendarDaySummary{}
	for d := startDay; d.Before(endDay); d = d.Add(24 * time.Hour) {
		a := getValueOrDefault(activeCounts, d)
		c := getValueOrDefault(cpCounts, d)
		n := getValueOrDefault(needsCounts, d)
		o := getValueOrDefault(overdueCounts, d)
		if a > 0 || c > 0 || n > 0 || o > 0 {
			result[d] = BotCalendarDaySummary{
				Date:            d,
				ActiveTaskCount: a,
				CheckpointCount: c,
				NeedsYouCount:   n,
				OverdueCount:    o,
			}
		}
	}
	return result
}

func BotCalendarIcsExport(bots []BotDefinition, scopeBotId string, now time.Time) string {
	escape := strings.NewReplacer("\\", "\\\\", ";", "\\;", ",", "\\,", "\r\n", "\\n", "\n", "\\n")
	if now.IsZero() {
		now = time.Now()
	}

	stamp := now.Format("20060102T150405Z")
	sb := strings.Builder{}
	sb.WriteString("BEGIN:VCALENDAR\r\n")
	sb.WriteString("VERSION:2.0\r\n")
	sb.WriteString("PRODID:-//Octopus//Bot Calendar//EN\r\n")
	sb.WriteString("CALSCALE:GREGORIAN\r\n")

	for _, bot := range bots {
		if scopeBotId != "" && !strings.EqualFold(bot.Id, scopeBotId) {
			continue
		}

		for _, item := range bot.Items {
			if !item.HasScheduleDates() {
				continue
			}
			start, end := item.ResolveEffectiveRange(now)
			sb.WriteString("BEGIN:VEVENT\r\n")
			sb.WriteString("UID:workitem-")
			sb.WriteString(item.Id)
			sb.WriteString("@octopus\r\n")
			sb.WriteString("DTSTAMP:")
			sb.WriteString(stamp)
			sb.WriteString("\r\n")
			if item.IsAllDay {
				sDate := start
				eDate := end
				sb.WriteString("DTSTART;VALUE=DATE:")
				sb.WriteString(sDate.Format("20060102"))
				sb.WriteString("\r\n")
				sb.WriteString("DTEND;VALUE=DATE:")
				sb.WriteString(eDate.Format("20060102"))
				sb.WriteString("\r\n")
			} else {
				sb.WriteString("DTSTART:")
				sb.WriteString(start.Format("20060102T150405Z"))
				sb.WriteString("\r\n")
				sb.WriteString("DTEND:")
				sb.WriteString(end.Format("20060102T150405Z"))
				sb.WriteString("\r\n")
			}
			sb.WriteString("SUMMARY:")
			sb.WriteString(escape.Replace(fmt.Sprintf("[%s] #%d %s", bot.Name, item.Number, item.Title)))
			sb.WriteString("\r\n")
			desc := fmt.Sprintf("Status: %s", item.Status)
			if item.Question != "" {
				desc += fmt.Sprintf("\n%s", item.Question)
			}
			if item.Meta != "" {
				desc += fmt.Sprintf("\nNote: %s", item.Meta)
			}

			sb.WriteString("DESCRIPTION:")
			sb.WriteString(escape.Replace(desc))
			sb.WriteString("\r\n")
			sb.WriteString("END:VEVENT\r\n")
		}

		for _, sch := range bot.Schedules {
			if sch.IsBuiltIn() || sch.IsCompleted || !sch.Enabled {
				continue
			}
			if sch.WorkItemId != "" {
				continue
			}
			when := sch.NextRunAt
			if when.IsZero() {
				when = sch.RunAt
			}
			if when.IsZero() {
				continue
			}
			sb.WriteString("BEGIN:VEVENT\r\n")
			sb.WriteString("UID:schedule-")
			sb.WriteString(sch.Id)
			sb.WriteString("@octopus\r\n")
			sb.WriteString("DTSTAMP:")
			sb.WriteString(stamp)
			sb.WriteString("\r\n")
			sb.WriteString("DTSTART:")
			sb.WriteString(when.Format("20060102T150405Z"))
			sb.WriteString("\r\n")
			sb.WriteString("DTEND:")
			sb.WriteString(when.Add(15 * time.Minute).Format("20060102T150405Z"))
			sb.WriteString("\r\n")
			label := sch.Title
			if label == "" {
				label = sch.Prompt
			}
			sb.WriteString("SUMMARY:")
			sb.WriteString(escape.Replace(fmt.Sprintf("[%s] %s", bot.Name, label)))
			sb.WriteString("\r\n")
			sb.WriteString("DESCRIPTION:")
			sb.WriteString(escape.Replace(sch.Prompt))
			sb.WriteString("\r\n")
			sb.WriteString("END:VEVENT\r\n")
		}
	}

	sb.WriteString("END:VCALENDAR\r\n")
	return sb.String()
}
