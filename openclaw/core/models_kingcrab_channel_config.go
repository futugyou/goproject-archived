package core

// FeishuChannelConfig 飞书渠道配置。
type FeishuChannelConfig struct {
	Enabled bool `json:"enabled" yaml:"enabled"`

	// AppId 飞书 App ID（直接值）。设置时优先于 AppIdRef。
	AppId string `json:"appId" yaml:"appId"`

	// AppIdRef App ID 的密钥引用（例如 "env:FEISHU_APP_ID"）。当 AppId 为 nil 时使用。
	AppIdRef string `json:"appIdRef" yaml:"appIdRef"`

	// AppSecret 飞书 App Secret（直接值）。生产环境建议避免明文，优先使用 AppSecretRef。
	AppSecret string `json:"appSecret" yaml:"appSecret"`

	// AppSecretRef App Secret 的密钥引用（例如 "env:FEISHU_APP_SECRET"）。
	AppSecretRef string `json:"appSecretRef" yaml:"appSecretRef"`

	// GroupPolicy 群聊策略："open" 允许所有群，"allowlist" 限制为 AllowedGroupIds，"disabled" 丢弃群消息。
	GroupPolicy string `json:"groupPolicy" yaml:"groupPolicy"`

	// AllowedFromUserIds 允许的发送者 open_id 列表。为空表示允许全部（受 DmPolicy/GroupPolicy 约束）。
	AllowedFromUserIds []string `json:"allowedFromUserIds" yaml:"allowedFromUserIds"`

	// AllowedGroupIds 允许的群聊 chat_id（oc_xxx）列表。仅在 GroupPolicy 为 "allowlist" 时生效。
	AllowedGroupIds []string `json:"allowedGroupIds" yaml:"allowedGroupIds"`

	MaxInboundChars int `json:"maxInboundChars" yaml:"maxInboundChars"`

	// RequireMentionInGroup 为 true 时，仅在群消息显式 @机器人 时响应。多机器人共处同一群聊时建议开启。
	RequireMentionInGroup bool `json:"requireMentionInGroup" yaml:"requireMentionInGroup"`

	// ExposeInboundMediaUrls 为 true 时，入站媒体文件 key 会以 feishu-resource:// URL 形式放入 MediaUrl。
	ExposeInboundMediaUrls bool `json:"exposeInboundMediaUrls" yaml:"exposeInboundMediaUrls"`

	// TypingIndicator 为 true 时，Gateway typing 钩子会在入站消息上添加/移除 Typing 表情（思考图标）。
	TypingIndicator bool `json:"typingIndicator" yaml:"typingIndicator"`
}

// DefaultFeishuChannelConfig 返回带默认值的 FeishuChannelConfig。
func DefaultFeishuChannelConfig() FeishuChannelConfig {
	return FeishuChannelConfig{
		AppIdRef:               "env:FEISHU_APP_ID",
		AppSecretRef:           "env:FEISHU_APP_SECRET",
		GroupPolicy:            "open",
		AllowedFromUserIds:     []string{},
		AllowedGroupIds:        []string{},
		MaxInboundChars:        4096,
		ExposeInboundMediaUrls: true,
		TypingIndicator:        true,
	}
}

// SetDefaults 在现有配置上补全零值字段的默认值。
func (c *FeishuChannelConfig) SetDefaults() {
	def := DefaultFeishuChannelConfig()
	if c.AppIdRef == "" {
		c.AppIdRef = def.AppIdRef
	}
	if c.AppSecretRef == "" {
		c.AppSecretRef = def.AppSecretRef
	}
	if c.GroupPolicy == "" {
		c.GroupPolicy = def.GroupPolicy
	}
	if c.AllowedFromUserIds == nil {
		c.AllowedFromUserIds = []string{}
	}
	if c.AllowedGroupIds == nil {
		c.AllowedGroupIds = []string{}
	}
	if c.MaxInboundChars == 0 {
		c.MaxInboundChars = def.MaxInboundChars
	}
}

// DingTalkChannelConfig 钉钉渠道配置。
type DingTalkChannelConfig struct {
	Enabled bool `json:"enabled" yaml:"enabled"`

	AppId    string `json:"appId" yaml:"appId"`
	AppIdRef string `json:"appIdRef" yaml:"appIdRef"`

	AppKey    string `json:"appKey" yaml:"appKey"`
	AppKeyRef string `json:"appKeyRef" yaml:"appKeyRef"`

	AppSecret    string `json:"appSecret" yaml:"appSecret"`
	AppSecretRef string `json:"appSecretRef" yaml:"appSecretRef"`

	// RobotCode 机器人 RobotCode，默认回退到 AppKey，发送消息时必需。
	RobotCode    string `json:"robotCode" yaml:"robotCode"`
	RobotCodeRef string `json:"robotCodeRef" yaml:"robotCodeRef"`

	GroupPolicy            string   `json:"groupPolicy" yaml:"groupPolicy"`
	AllowedFromUserIds     []string `json:"allowedFromUserIds" yaml:"allowedFromUserIds"`
	AllowedGroupIds        []string `json:"allowedGroupIds" yaml:"allowedGroupIds"`
	MaxInboundChars        int      `json:"maxInboundChars" yaml:"maxInboundChars"`
	RequireMentionInGroup  bool     `json:"requireMentionInGroup" yaml:"requireMentionInGroup"`
	ExposeInboundMediaUrls bool     `json:"exposeInboundMediaUrls" yaml:"exposeInboundMediaUrls"`
	StreamPollIntervalMs   int      `json:"streamPollIntervalMs" yaml:"streamPollIntervalMs"`
}

// DefaultDingTalkChannelConfig 返回带默认值的 DingTalkChannelConfig。
func DefaultDingTalkChannelConfig() DingTalkChannelConfig {
	return DingTalkChannelConfig{
		AppIdRef:               "env:DINGTALK_APP_ID",
		AppKeyRef:              "env:DINGTALK_APP_KEY",
		AppSecretRef:           "env:DINGTALK_APP_SECRET",
		RobotCodeRef:           "env:DINGTALK_ROBOT_CODE",
		GroupPolicy:            "open",
		AllowedFromUserIds:     []string{},
		AllowedGroupIds:        []string{},
		MaxInboundChars:        4096,
		RequireMentionInGroup:  true,
		ExposeInboundMediaUrls: true,
		StreamPollIntervalMs:   500,
	}
}

// SetDefaults 在现有配置上补全零值字段的默认值。
func (c *DingTalkChannelConfig) SetDefaults() {
	def := DefaultDingTalkChannelConfig()
	if c.AppIdRef == "" {
		c.AppIdRef = def.AppIdRef
	}
	if c.AppKeyRef == "" {
		c.AppKeyRef = def.AppKeyRef
	}
	if c.AppSecretRef == "" {
		c.AppSecretRef = def.AppSecretRef
	}
	if c.RobotCodeRef == "" {
		c.RobotCodeRef = def.RobotCodeRef
	}
	if c.GroupPolicy == "" {
		c.GroupPolicy = def.GroupPolicy
	}
	if c.AllowedFromUserIds == nil {
		c.AllowedFromUserIds = []string{}
	}
	if c.AllowedGroupIds == nil {
		c.AllowedGroupIds = []string{}
	}
	if c.MaxInboundChars == 0 {
		c.MaxInboundChars = def.MaxInboundChars
	}
	if c.StreamPollIntervalMs == 0 {
		c.StreamPollIntervalMs = def.StreamPollIntervalMs
	}
}

// WeComChannelConfig 企业微信（WeCom）AI Bot 渠道配置。
// 使用 WebSocket 长连接接收消息，使用 REST API 发送消息。
type WeComChannelConfig struct {
	Enabled bool `json:"enabled" yaml:"enabled"`

	// ── WebSocket 长连接凭据（AI Bot） ──

	// BotId AI Bot 的 BotId，格式：aib-xxxxx
	BotId    string `json:"botId" yaml:"botId"`
	BotIdRef string `json:"botIdRef" yaml:"botIdRef"`

	// BotSecret AI Bot 长连接专用 Secret
	BotSecret    string `json:"botSecret" yaml:"botSecret"`
	BotSecretRef string `json:"botSecretRef" yaml:"botSecretRef"`

	// ── REST API 凭据（自建应用，用于主动发消息和媒体上传） ──

	// CorpId 企业 ID
	CorpId    string `json:"corpId" yaml:"corpId"`
	CorpIdRef string `json:"corpIdRef" yaml:"corpIdRef"`

	// AgentId 自建应用 AgentId
	AgentId    int    `json:"agentId" yaml:"agentId"`
	AgentIdRef string `json:"agentIdRef" yaml:"agentIdRef"`

	// CorpSecret 自建应用 Secret，用于获取 access_token
	CorpSecret    string `json:"corpSecret" yaml:"corpSecret"`
	CorpSecretRef string `json:"corpSecretRef" yaml:"corpSecretRef"`

	// ── 通用设置 ──

	// GroupPolicy 群聊策略：open（允许全部）、allowlist（白名单）、disabled（丢弃群消息）
	GroupPolicy string `json:"groupPolicy" yaml:"groupPolicy"`

	// AllowedFromUserIds 允许的发送者 userid 列表，空切片表示允许全部
	AllowedFromUserIds []string `json:"allowedFromUserIds" yaml:"allowedFromUserIds"`

	// AllowedGroupIds 允许的群聊 chatid 列表，仅在 GroupPolicy=allowlist 时生效
	AllowedGroupIds []string `json:"allowedGroupIds" yaml:"allowedGroupIds"`

	// MaxInboundChars 入站消息最大字符数
	MaxInboundChars int `json:"maxInboundChars" yaml:"maxInboundChars"`

	// RequireMentionInGroup 群聊中是否需要 @机器人
	RequireMentionInGroup bool `json:"requireMentionInGroup" yaml:"requireMentionInGroup"`
}

// DefaultWeComChannelConfig 返回带默认值的 WeComChannelConfig。
func DefaultWeComChannelConfig() WeComChannelConfig {
	return WeComChannelConfig{
		Enabled:               true,
		BotIdRef:              "env:WECOM_BOT_ID",
		BotSecretRef:          "env:WECOM_BOT_SECRET",
		CorpIdRef:             "env:WECOM_CORP_ID",
		AgentIdRef:            "env:WECOM_AGENT_ID",
		CorpSecretRef:         "env:WECOM_CORP_SECRET",
		GroupPolicy:           "open",
		AllowedFromUserIds:    []string{},
		AllowedGroupIds:       []string{},
		MaxInboundChars:       4096,
		RequireMentionInGroup: true,
	}
}

// SetDefaults 在现有配置上补全零值字段的默认值。
func (c *WeComChannelConfig) SetDefaults() {
	def := DefaultWeComChannelConfig()
	if c.BotIdRef == "" {
		c.BotIdRef = def.BotIdRef
	}
	if c.BotSecretRef == "" {
		c.BotSecretRef = def.BotSecretRef
	}
	if c.CorpIdRef == "" {
		c.CorpIdRef = def.CorpIdRef
	}
	if c.AgentIdRef == "" {
		c.AgentIdRef = def.AgentIdRef
	}
	if c.CorpSecretRef == "" {
		c.CorpSecretRef = def.CorpSecretRef
	}
	if c.GroupPolicy == "" {
		c.GroupPolicy = def.GroupPolicy
	}
	if c.AllowedFromUserIds == nil {
		c.AllowedFromUserIds = []string{}
	}
	if c.AllowedGroupIds == nil {
		c.AllowedGroupIds = []string{}
	}
	if c.MaxInboundChars == 0 {
		c.MaxInboundChars = def.MaxInboundChars
	}
}
