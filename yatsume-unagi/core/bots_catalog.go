package core

import (
	"strings"
)

// BotTemplateDefinition A built-in starter template offered when creating a new Bot.
type BotTemplateDefinition struct {
	ID            string
	DefaultName   string
	EnglishName   string
	DefaultSoulZh string
	DefaultSoulEn string
	Color         string
	IconName      string
}

// ConnectorCategoryDefinition A category in the Bot Connector Catalog dialog.
type ConnectorCategoryDefinition struct {
	ID       string
	NameZh   string
	NameEn   string
	IconName string
}

// ConnectorUrlVariable Optional URL template parameter for a Remote MCP connector.
type ConnectorUrlVariable struct {
	Key          string
	LabelZh      string
	LabelEn      string
	DefaultValue string
	Placeholder  string
	Choices      []string
}

// ConnectorAppDefinition An external app or integration available in the Bot Connector Catalog.
type ConnectorAppDefinition struct {
	ID                string
	Name              string
	CategoryID        string
	DescriptionZh     string
	DescriptionEn     string
	AccentColor       string
	BadgeText         string
	IconName          string
	ViaComposio       bool
	McpURL            string
	Transport         string
	AuthMode          string
	UrlVariable       *ConnectorUrlVariable
	NameZh            string
	AgentInstructions string
	TokenURL          string
}

// DisplayName returns the localized display name.
func (a *ConnectorAppDefinition) DisplayName(isZh bool) string {
	if isZh && strings.TrimSpace(a.NameZh) != "" {
		return a.NameZh
	}
	return a.Name
}

// Built-in avatar colors.
var AvatarPalette = []string{
	"#93c5fd",
	"#5b5bd6",
	"#c4b5fd",
	"#f9a8d4",
	"#fdba74",
	"#fde047",
	"#86efac",
	"#5eead4",
	"#2f9e63",
	"#3b82d6",
	"#64748b",
	"#1e293b",
}

// Built-in Lucide icon presets.
var AvatarIcons = []string{
	"",
	"Bot",
	"Sparkles",
	"Cat",
	"Dog",
	"Bird",
	"Bug",
	"Cpu",
	"Terminal",
	"Shield",
	"Compass",
	"Flame",
}

// Built-in Bot templates.
var Templates = []BotTemplateDefinition{
	{
		ID:       "blank",
		Color:    "#5b5bd6",
		IconName: "Sparkles",
	},
	{
		ID:            "pr",
		DefaultName:   "PR 审查员",
		EnglishName:   "PR Reviewer",
		DefaultSoulZh: "盯住仓库里新开的 PR 和失败的 CI，给出简洁、可执行的审查意见，需要合并或改动前先向我确认。",
		DefaultSoulEn: "Watch new pull requests and failing CI runs, post concise actionable reviews, and ask before merging or pushing changes.",
		Color:         "#3b82d6",
		IconName:      "GitPullRequest",
	},
	{
		ID:            "ci",
		DefaultName:   "巡检值班",
		EnglishName:   "On-call Watcher",
		DefaultSoulZh: "定期检查构建、告警和关键服务健康状态，只在我需要介入时打扰我，平时保持静默。",
		DefaultSoulEn: "Monitor builds, alerts, and service health on a schedule; stay quiet when healthy and escalate only when action is needed.",
		Color:         "#d97757",
		IconName:      "Activity",
	},
	{
		ID:            "daily",
		DefaultName:   "日报助手",
		EnglishName:   "Daily Digest",
		DefaultSoulZh: "汇总昨天合并的提交、还在等我审的 PR 和待处理问题，每天早上给我一份简短清单。",
		DefaultSoulEn: "Summarize merged commits, PRs waiting on me, and open blockers into a concise morning digest.",
		Color:         "#2f9e63",
		IconName:      "CalendarClock",
	},
}

// Connector categories.
var ConnectorCategories = []ConnectorCategoryDefinition{
	{"all", "所有应用", "All apps", "LayoutGrid"},
	{"coding", "编程", "Coding", "Code"},
	{"chat", "聊天", "Chat", "MessageSquare"},
	{"monitoring", "监控", "Monitoring", "Activity"},
	{"docs", "文档和项目", "Docs & Projects", "FileText"},
	{"mail", "邮件和会议", "Mail & Meetings", "Mail"},
	{"support", "销售和支持", "Sales & Support", "Store"},
	{"maps", "地图与位置", "Maps & Location", "MapPin"},
	{"life", "生活服务", "Life", "Coffee"},
	{"composio", "通过 Composio", "Via Composio", "Plug"},
}

// Connector applications.
var ConnectorApps = []ConnectorAppDefinition{
	// Coding
	{
		ID: "github", Name: "GitHub", CategoryID: "coding",
		DescriptionZh: "议题和 PR 中的提及与事件",
		DescriptionEn: "Mentions and events in issues and PRs",
		AccentColor:   "#24292e", BadgeText: "GH", IconName: "GitBranch",
		McpURL:    "https://api.githubcopilot.com/mcp/",
		Transport: "http", AuthMode: "bearer",
		TokenURL: "https://github.com/settings/personal-access-tokens/new",
	},
	{
		ID: "gitee", Name: "Gitee", CategoryID: "coding",
		DescriptionZh: "管理码云代码仓库、Issue 与 Pull Request",
		DescriptionEn: "Manage Gitee repositories, issues and pull requests",
		AccentColor:   "#c71d23", BadgeText: "GT", IconName: "GitBranch",
		McpURL:    "https://api.gitee.com/mcp",
		Transport: "http", AuthMode: "bearer",
		NameZh:   "Gitee 码云",
		TokenURL: "https://gitee.com/profile/personal_access_tokens",
	},
	{
		ID: "yunxiao", Name: "Aliyun Yunxiao", CategoryID: "coding",
		DescriptionZh: "访问云效 Codeup 代码库、Projex 协作与 Flow 流水线",
		DescriptionEn: "Access Yunxiao Codeup repos, Projex and Flow pipelines",
		AccentColor:   "#ff6a00", BadgeText: "YX", IconName: "Cloud",
		McpURL:    "https://openapi-rdc.aliyuncs.com/ai/mcp",
		Transport: "http", AuthMode: "bearer",
		NameZh:   "阿里云云效",
		TokenURL: "https://account-devops.aliyun.com/settings/personalAccessToken",
	},
	{
		ID: "jihulab", Name: "JihuLab", CategoryID: "coding",
		DescriptionZh: "连接极狐 GitLab，处理议题、合并请求与流水线",
		DescriptionEn: "Connect JihuLab for issues, merge requests and pipelines",
		AccentColor:   "#fc6d26", BadgeText: "JH", IconName: "GitMerge",
		McpURL:    "https://jihulab.com/api/v4/mcp",
		Transport: "http", AuthMode: "oauth",
		NameZh: "极狐 GitLab",
	},
	{
		ID: "vercel", Name: "Vercel", CategoryID: "coding",
		DescriptionZh: "查看部署状态并读取构建日志",
		DescriptionEn: "Check deployments and read their logs",
		AccentColor:   "#111111", BadgeText: "▲", IconName: "Triangle",
		McpURL:    "https://mcp.vercel.com",
		Transport: "http", AuthMode: "oauth",
	},
	{
		ID: "cloudflare", Name: "Cloudflare", CategoryID: "coding",
		DescriptionZh: "管理 Workers、DNS 和账户资源",
		DescriptionEn: "Manage Workers, DNS and the rest of an account",
		AccentColor:   "#f38020", BadgeText: "CF", IconName: "Cloud",
		McpURL:    "https://mcp.cloudflare.com/mcp",
		Transport: "http", AuthMode: "oauth",
	},
	{
		ID: "supabase", Name: "Supabase", CategoryID: "coding",
		DescriptionZh: "查询数据库并管理项目",
		DescriptionEn: "Query databases and manage projects",
		AccentColor:   "#3ecf8e", BadgeText: "SB", IconName: "Database",
		McpURL:    "https://mcp.supabase.com/mcp",
		Transport: "http", AuthMode: "oauth",
	},
	{
		ID: "neon", Name: "Neon", CategoryID: "coding",
		DescriptionZh: "运行 SQL 并管理 Postgres 分支",
		DescriptionEn: "Run SQL and manage Postgres branches",
		AccentColor:   "#00e599", BadgeText: "NE", IconName: "Server",
		McpURL:    "https://mcp.neon.tech/mcp",
		Transport: "http", AuthMode: "oauth",
	},
	{
		ID: "netlify", Name: "Netlify", CategoryID: "coding",
		DescriptionZh: "部署站点并检查构建结果",
		DescriptionEn: "Deploy sites and check their builds",
		AccentColor:   "#00c7b7", BadgeText: "NL", IconName: "Globe",
		McpURL:    "https://mcp.netlify.com/mcp",
		Transport: "http", AuthMode: "oauth",
	},
	{
		ID: "gitlab", Name: "GitLab", CategoryID: "coding",
		DescriptionZh: "读取并更新议题与合并请求",
		DescriptionEn: "Read and update issues and merge requests",
		AccentColor:   "#fc6d26", BadgeText: "GL", IconName: "GitMerge",
		McpURL:    "https://{host}/api/v4/mcp",
		Transport: "http", AuthMode: "oauth",
		UrlVariable: &ConnectorUrlVariable{
			Key: "host", LabelZh: "GitLab 主机", LabelEn: "GitLab Host",
			DefaultValue: "gitlab.com", Placeholder: "gitlab.com",
		},
	},
	{
		ID: "context7", Name: "Context7", CategoryID: "coding",
		DescriptionZh: "查询最新文档与代码库示例",
		DescriptionEn: "Current docs and examples for code libraries",
		AccentColor:   "#22c55e", BadgeText: "C7", IconName: "BookOpen",
		McpURL:    "https://mcp.context7.com/mcp",
		Transport: "http", AuthMode: "none",
	},

	// Chat
	{
		ID: "feishu", Name: "Feishu", CategoryID: "chat",
		DescriptionZh: "读写飞书云文档、检索群聊消息与通讯录",
		DescriptionEn: "Read & edit Feishu docs, search chats and directory",
		AccentColor:   "#3370ff", BadgeText: "FS", IconName: "MessageSquare",
		McpURL:    "https://mcp.feishu.cn/mcp",
		Transport: "http", AuthMode: "oauth",
		NameZh: "飞书",
	},
	{
		ID: "dingtalk", Name: "DingTalk", CategoryID: "chat",
		DescriptionZh: "接入钉钉 MCP 广场，操作钉钉文档、日程与待办",
		DescriptionEn: "Connect DingTalk MCP Plaza for docs, calendar and tasks",
		AccentColor:   "#0089ff", BadgeText: "DT", IconName: "MessageSquare",
		Transport: "http", AuthMode: "bearer",
		NameZh:   "钉钉",
		TokenURL: "https://mcp.dingtalk.com",
	},
	{
		ID: "slack", Name: "Slack", CategoryID: "chat",
		DescriptionZh: "通过 MCP 读写 Slack 频道消息、检索历史与发送通知",
		DescriptionEn: "Read and post Slack messages, search history and send notifications via MCP",
		AccentColor:   "#4a154b", BadgeText: "SL", IconName: "Hash",
		Transport: "http", AuthMode: "bearer",
		TokenURL: "https://api.slack.com/apps",
	},

	// Monitoring
	{
		ID: "sentry", Name: "Sentry", CategoryID: "monitoring",
		DescriptionZh: "跟踪异常告警并分析堆栈",
		DescriptionEn: "Track error alerts and inspect stack traces",
		AccentColor:   "#362d59", BadgeText: "SE", IconName: "Bug",
		McpURL:    "https://mcp.sentry.dev/mcp",
		Transport: "http", AuthMode: "oauth",
	},
	{
		ID: "datadog", Name: "Datadog", CategoryID: "monitoring",
		DescriptionZh: "查询指标、日志和监控告警",
		DescriptionEn: "Query metrics, logs and monitors",
		AccentColor:   "#632ca6", BadgeText: "DD", IconName: "BarChart3",
		McpURL:    "https://mcp.{site}/v1/mcp",
		Transport: "http", AuthMode: "oauth",
		UrlVariable: &ConnectorUrlVariable{
			Key: "site", LabelZh: "Datadog 站点", LabelEn: "Datadog Site",
			DefaultValue: "datadoghq.com", Placeholder: "datadoghq.com",
			Choices: []string{
				"datadoghq.com", "us3.datadoghq.com", "us5.datadoghq.com",
				"datadoghq.eu", "ap1.datadoghq.com", "ap2.datadoghq.com",
				"ddog-gov.com",
			},
		},
	},
	{
		ID: "pagerduty", Name: "PagerDuty", CategoryID: "monitoring",
		DescriptionZh: "处理值班告警与事件升级",
		DescriptionEn: "Handle on-call incidents and escalations",
		AccentColor:   "#06ac38", BadgeText: "PD", IconName: "Bell",
		McpURL:    "https://mcp.pagerduty.com/mcp",
		Transport: "http", AuthMode: "bearer",
		TokenURL: "https://docs.pagerduty.com/account-admin/api-access-keys",
	},

	// Docs & Projects
	{
		ID: "tencentdocs", Name: "Tencent Docs", CategoryID: "docs",
		DescriptionZh: "读取、创建并协作管理腾讯文档",
		DescriptionEn: "Read, create and manage Tencent Docs",
		AccentColor:   "#1e6fff", BadgeText: "TD", IconName: "FileText",
		McpURL:    "https://docs.qq.com/openapi/mcp",
		Transport: "http", AuthMode: "oauth",
		NameZh: "腾讯文档",
	},
	{
		ID: "linear", Name: "Linear", CategoryID: "docs",
		DescriptionZh: "同步议题分配、状态和评论",
		DescriptionEn: "Sync assigned issues, statuses and comments",
		AccentColor:   "#5e6ad2", BadgeText: "LN", IconName: "CheckSquare",
		McpURL:    "https://mcp.linear.app/mcp",
		Transport: "http", AuthMode: "oauth",
	},
	{
		ID: "notion", Name: "Notion", CategoryID: "docs",
		DescriptionZh: "检索与更新知识库和文档页面",
		DescriptionEn: "Search and update wiki pages and databases",
		AccentColor:   "#1f1f1f", BadgeText: "NO", IconName: "FileText",
		McpURL:    "https://mcp.notion.com/mcp",
		Transport: "http", AuthMode: "oauth",
	},
	{
		ID: "jira", Name: "Jira", CategoryID: "docs",
		DescriptionZh: "跟踪工单状态与冲刺任务",
		DescriptionEn: "Track tickets and sprint tasks",
		AccentColor:   "#0052cc", BadgeText: "JR", IconName: "Kanban",
		McpURL:    "https://mcp.atlassian.com/v2/mcp",
		Transport: "http", AuthMode: "oauth",
	},

	// Mail & Meetings
	{
		ID: "google", Name: "Google Workspace", CategoryID: "mail",
		DescriptionZh: "读取邮件、日历安排与文档",
		DescriptionEn: "Work across Gmail, Calendar and Drive",
		AccentColor:   "#4285f4", BadgeText: "G", IconName: "Mail",
		Transport: "http", AuthMode: "oauth",
	},

	// Sales & Support
	{
		ID: "intercom", Name: "Intercom", CategoryID: "support",
		DescriptionZh: "跟进客户对话并整理工单",
		DescriptionEn: "Follow customer conversations and triage tickets",
		AccentColor:   "#286efa", BadgeText: "IC", IconName: "Headphones",
		McpURL:    "https://mcp.intercom.com/mcp",
		Transport: "http", AuthMode: "oauth",
	},

	// Maps & Location
	{
		ID: "amap", Name: "AMap", CategoryID: "maps",
		DescriptionZh: "高德地理编码、POI 搜索、天气与路径规划",
		DescriptionEn: "AMap geocoding, POI search, weather and route planning",
		AccentColor:   "#2e7cf6", BadgeText: "AM", IconName: "MapPin",
		McpURL:    "https://mcp.amap.com/mcp?key={key}",
		Transport: "http", AuthMode: "apikey",
		UrlVariable: &ConnectorUrlVariable{
			Key: "key", LabelZh: "高德 API Key", LabelEn: "AMap API Key",
			Placeholder: "高德开放平台 Web 服务 Key",
		},
		NameZh:   "高德地图",
		TokenURL: "https://console.amap.com/dev/key/app",
	},
	{
		ID: "baidumap", Name: "Baidu Maps", CategoryID: "maps",
		DescriptionZh: "百度地点检索、地理编码、天气与路线规划",
		DescriptionEn: "Baidu place search, geocoding, weather and route planning",
		AccentColor:   "#3385ff", BadgeText: "BM", IconName: "MapPin",
		McpURL:    "https://mcp.map.baidu.com/mcp?ak={ak}",
		Transport: "http", AuthMode: "apikey",
		UrlVariable: &ConnectorUrlVariable{
			Key: "ak", LabelZh: "百度地图 AK", LabelEn: "Baidu Maps AK",
			Placeholder: "百度地图开放平台服务端 AK",
		},
		NameZh:   "百度地图",
		TokenURL: "https://lbsyun.baidu.com/apiconsole/key",
	},
	{
		ID: "tencentmap", Name: "Tencent Maps", CategoryID: "maps",
		DescriptionZh: "腾讯位置服务地址解析、周边搜索与路径规划",
		DescriptionEn: "Tencent address parsing, nearby search and route planning",
		AccentColor:   "#1e80ff", BadgeText: "TM", IconName: "MapPin",
		McpURL:    "https://mcp.map.qq.com/mcp?key={key}&format=0",
		Transport: "http", AuthMode: "apikey",
		UrlVariable: &ConnectorUrlVariable{
			Key: "key", LabelZh: "腾讯位置服务 Key", LabelEn: "Tencent Maps Key",
			Placeholder: "腾讯位置服务控制台 Key",
		},
		NameZh:   "腾讯地图",
		TokenURL: "https://lbs.qq.com/dev/console/application/mine",
	},

	// Life
	{
		ID: "luckin", Name: "Luckin Coffee", CategoryID: "life",
		DescriptionZh: "查询附近门店、浏览菜单、预览并创建瑞幸订单；在瑞幸 AI 开放平台复制 Token",
		DescriptionEn: "Find nearby stores, browse drinks, preview and create Luckin Coffee orders; copy a token from the Luckin AI platform",
		AccentColor:   "#0022ab", BadgeText: "LK", IconName: "Coffee",
		McpURL:    "https://gwmcp.lkcoffee.com/order/user/mcp",
		Transport: "http", AuthMode: "bearer",
		NameZh:   "瑞幸咖啡",
		TokenURL: "https://open.lkcoffee.com/mcp",
		AgentInstructions: `
- Luckin MCP supports in-store self-pickup only. If the owner asks for delivery, explain that delivery is not supported and continue only after they accept self-pickup.
- Use queryShopList before ordering; it requires latitude and longitude, so ask the owner for a location or store name when neither is known. Confirm stores by name and address rather than exposing coordinates.
- Use searchProductForMcp to match drinks and queryProductDetailInfo before changing attributes; use switchProduct for size, temperature, sweetness, milk, beans, and other attributes. Follow the live tool schema when it differs from memory.
- Always call previewOrder before createOrder; show the itemized price and discount, get explicit owner confirmation, and pass any non-empty couponCodeList from the preview verbatim into createOrder. Never create an order or payment request without that confirmation.
- When product results contain pictureUrl, render each drink as a compact Markdown card with ![productName](pictureUrl) and include the name, selected attributes, price, and tags. Do not paste raw JSON or tool names into the owner-facing reply.
- After createOrder, render payOrderQrCodeUrl as a Markdown image such as ![微信支付二维码](payOrderQrCodeUrl) when present, include the payable amount and order ID, and provide the payment link as a clickable fallback. Never truncate payment URLs or invent a QR code; until payment is confirmed, do not present pickup codes or pickup QR codes as valid.
`,
	},
}

// FindTemplate finds a template by ID, ignoring case.
// Returns the blank template when no match is found.
func FindTemplate(id string) BotTemplateDefinition {
	for _, t := range Templates {
		if strings.EqualFold(t.ID, id) {
			return t
		}
	}
	return Templates[0]
}

// FindConnectorApp finds an app by ID, ignoring case.
func FindConnectorApp(id string) *ConnectorAppDefinition {
	if strings.TrimSpace(id) == "" {
		return nil
	}

	for i := range ConnectorApps {
		if strings.EqualFold(ConnectorApps[i].ID, id) {
			return &ConnectorApps[i]
		}
	}
	return nil
}

// ResolveMcpURL expands the URL variable placeholder using the provided value
// or its default value.
func ResolveMcpURL(app *ConnectorAppDefinition, variableValue string) string {
	if app == nil || strings.TrimSpace(app.McpURL) == "" {
		return ""
	}

	if app.UrlVariable == nil {
		return app.McpURL
	}

	v := app.UrlVariable
	val := strings.TrimSpace(variableValue)

	if val == "" {
		val = v.DefaultValue
	}

	if strings.HasPrefix(strings.ToLower(val), "https://") {
		val = val[8:]
	} else if strings.HasPrefix(strings.ToLower(val), "http://") {
		val = val[7:]
	}

	val = strings.TrimRight(val, "/")

	if strings.TrimSpace(val) == "" {
		val = v.DefaultValue
	}

	if strings.TrimSpace(val) == "" {
		return ""
	}

	return strings.ReplaceAll(
		app.McpURL,
		"{"+v.Key+"}",
		val,
	)
}

// NormalizeMcpServerName normalizes a display name or app ID
// into a safe MCP server identifier.
func NormalizeMcpServerName(name string, fallback string) string {
	if strings.TrimSpace(name) == "" {
		return fallback
	}

	name = strings.ToLower(strings.TrimSpace(name))

	var builder strings.Builder
	builder.Grow(len(name))

	for _, c := range name {
		if (c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '-' || c == '_' {
			builder.WriteRune(c)
		} else {
			builder.WriteByte('-')
		}
	}

	cleaned := strings.Trim(builder.String(), "-")

	for strings.Contains(cleaned, "--") {
		cleaned = strings.ReplaceAll(cleaned, "--", "-")
	}

	if cleaned == "" {
		return fallback
	}

	return cleaned
}
