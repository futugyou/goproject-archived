package core

import (
	"encoding/json"
	"slices"
	"strings"
	"time"
)

type AccountMode string

var AccountModeEnvDir AccountMode = "envDir"
var AccountModeGlobalKeyring AccountMode = "globalKeyring"

type AgentAccountsCapability struct {
	Mode            AccountMode //AccountModeEnvDir
	Env             string
	DefaultDir      string
	LoginArgs       []string
	LogoutArgs      []string
	UnsetEnv        []string
	InitFiles       map[string]string
	IdentityFile    *AccountIdentityFileSpec
	Keyring         *KeyringSlotSpec
	CredentialFiles []string
}

type AccountIdentityFileSpec struct {
	Path             string
	FallbackHomePath string
	Kind             string
	JsonPaths        []string
	TierJsonPaths    []string
}

type KeyringSlotSpec struct {
	Service            string
	Account            string
	WindowsTarget      string
	LinuxUserAttribute string //"username";
}

type AccountOrigin string

var AccountOriginDefault AccountOrigin = "Default"
var AccountOriginManaged AccountOrigin = "Managed"
var AccountOriginExternal AccountOrigin = "External"

const AgentAccountRecordDefaultId string = "default"

type AgentAccountRecord struct {
	Id         string
	AgentId    string
	Label      string
	Origin     AccountOrigin // AccountOriginManaged;
	Directory  string
	Identity   string
	PlanTier   string
	CreatedAt  time.Time
	LastUsedAt *time.Time
}

func (a *AgentAccountRecord) IsDefaultOrigin() bool {
	return a.Origin == AccountOriginDefault || a.Id == AgentAccountRecordDefaultId
}

type AccountsDocument struct {
	Version              int //1;
	Accounts             []AgentAccountRecord
	ActiveGlobalAccounts map[string]string
}

type AgentSurface string

var AgentSurfaceTerminal AgentSurface = "Terminal"
var AgentSurfaceGui AgentSurface = "Gui"

type AcpAdapterPolicy string

var AcpAdapterPolicyNativeOnly AcpAdapterPolicy = "NativeOnly"
var AcpAdapterPolicyUseLocalRunners AcpAdapterPolicy = "UseLocalRunners"
var AcpAdapterPolicyManagedRegistry AcpAdapterPolicy = "ManagedRegistry"

type AcpPermissionStrategy string

var AcpPermissionStrategyClientApproval AcpPermissionStrategy = "ClientApproval"
var AcpPermissionStrategyAgentMode AcpPermissionStrategy = "AgentMode"

type AgentAcpDefinition struct {
	Transport          string // "stdio";
	Endpoint           string
	Headers            map[string]string
	Mode               string // "native";
	Args               []string
	FullAccessArgs     []string
	Env                map[string]string
	Dialect            string // "generic";
	MinVersion         string
	PermissionStrategy AcpPermissionStrategy //AcpPermissionStrategyClientApproval;
	PermissionConfigId string
	PermissionModes    map[string]string
	Adapter            *AgentAcpAdapterSpec
}

type AgentAcpAdapterSpec struct {
	RegistryId                   string
	Executables                  []string
	Args                         []string
	NpxPackage                   string
	NpxArgs                      []string
	NpxOmitOptionalWhenInstalled bool
	NativeExecutableEnvVar       string
	ResolveWindowsBatchShim      bool // true
	UvxPackage                   string
	UvxArgs                      []string
}

type AcpMcpServerConfig struct {
	Name      string
	Transport string // "stdio";
	Command   string
	Args      []string
	Env       map[string]string
	Url       string
	Headers   map[string]string
	Enabled   bool // true;
}

type AgentCliMcpCapability struct {
	Mode        string
	MinVersion  string
	Note        string
	ApproveArgs []string
}

const AgentCliMcpModesClaudeConfig string = "claudeConfig"
const AgentCliMcpModesCodexConfig string = "codexConfig"
const AgentCliMcpModesCursorPlugin string = "cursorPlugin"
const AgentCliMcpModesUnsupported string = "unsupported"

func IsAgentCliMcpModesSupported(mode string) bool {
	return mode == AgentCliMcpModesClaudeConfig || mode == AgentCliMcpModesCodexConfig || mode == AgentCliMcpModesCursorPlugin
}

type AgentDefinition struct {
	Schema                int //1;
	Id                    string
	Name                  string
	Icon                  string
	Homepage              string
	Verified              bool
	Detect                AgentDetect
	Capabilities          AgentCapabilities
	Signals               *AgentSignals
	Accounts              *AgentAccountsCapability
	ProviderSupport       *AgentProviderCapability
	ModelVendor           string
	Acp                   *AgentAcpDefinition
	CliMcp                *AgentCliMcpCapability
	Probes                map[string]AgentProbe
	IsCustom              bool   `json:"-"`
	HasMalformedDetection bool   `json:"-"`
	Origin                string `json:"-"`
	OriginName            string `json:"-"`
}

func (a *AgentDefinition) SupportsAcp() bool {
	return a.Acp != nil
}

func (a *AgentDefinition) SupportsManagedProviders() bool {
	return a.ProviderSupport != nil && len(a.ProviderSupport.Protocols) > 0
}

type AgentDetect struct {
	Executables  []string
	VersionArgs  []string // ["--version"];
	VersionRegex string
	Fingerprint  string
	ExtraDirs    []string
	ProbeEnv     map[string]string
	InstallHints []AgentInstallHint
}

type AgentInstallHint struct {
	Kind    string
	Command string
}

type AgentCapabilities struct {
	BaseArgs       []string
	BaseEnv        map[string]string
	Model          *ModelCapability
	Effort         *EffortCapability
	Fast           *FastCapability
	Permission     *PermissionCapability
	Prompt         *PromptCapability
	Resume         *ResumeCapability
	AdditionalDirs *AdditionalDirsCapability
	ExtraArgs      bool // true;
	Env            *EnvCapability
	Features       []AgentFeature
}

type AgentOption struct {
	Id        string
	Label     string
	Note      string
	Localized map[string]LocalizedText
	Args      []string
}

func (a *AgentOption) LabelFor(language string) string {
	result := pickLocalizedText(a.Localized, language, func(t LocalizedText) string {
		return t.Label
	})

	if result != "" {
		return result
	}

	return a.DisplayLabel()
}

func (a *AgentOption) NoteFor(language string) string {
	result := pickLocalizedText(a.Localized, language, func(t LocalizedText) string {
		return t.Note
	})

	if result != "" {
		return result
	}

	return a.Note
}

func (a *AgentOption) DisplayLabel() string {
	if a.Id != "" {
		return a.Id
	}

	return a.Label
}

type ModelCapability struct {
	Args        []string
	AllowCustom bool // true;
	Options     []AgentOption
	Discover    *ModelDiscoverySpec
}

type ModelDiscoverySpec struct {
	Kind   string // "command";
	Args   []string
	Parser string // "lines";
}

type EffortCapability struct {
	Label      string
	Args       []string
	ModelParam string
	Options    []AgentOption
	PerModel   map[string][]string
	Localized  map[string]LocalizedText
}

func (a *EffortCapability) LabelFor(language string) string {
	result := pickLocalizedText(a.Localized, language, func(t LocalizedText) string {
		return t.Label
	})

	if result != "" {
		return result
	}

	return a.Label
}

type FastCapability struct {
	Args       []string
	ModelParam string
}

type PermissionCapability struct {
	Default string // PermissionModesDefault;
	Modes   map[string]PermissionModeSpec
}

type PermissionModeSpec struct {
	Args      []string
	Env       map[string]string
	Danger    bool
	Label     string
	Localized map[string]LocalizedText
}

func (a *PermissionModeSpec) LabelFor(language string) string {
	result := pickLocalizedText(a.Localized, language, func(t LocalizedText) string {
		return t.Label
	})

	if result != "" {
		return result
	}

	return a.Label
}

const PermissionModesDefault string = "default"
const PermissionModesAcceptEdits string = "acceptEdits"
const PermissionModesPlan string = "plan"
const PermissionModesAuto string = "auto"
const PermissionModesDontAsk string = "dontAsk"
const PermissionModesFull string = "full"

func AllPermissionModes() []string {
	return []string{PermissionModesDefault, PermissionModesAcceptEdits, PermissionModesPlan, PermissionModesAuto, PermissionModesDontAsk, PermissionModesFull}
}

type PromptCapability struct {
	Mode      string //"positional";
	Args      []string
	Separator bool
}

type ResumeCapability struct {
	ContinueLatest []string
	ById           []string
}

type AdditionalDirsCapability struct {
	Mode     string //"repeat";
	Args     []string
	MaxCount int
}

type EnvCapability struct {
	Known       []KnownEnvVar
	AllowCustom bool // true;
}

type KnownEnvVar struct {
	Name        string
	Label       string
	Description string
	Secret      bool
	Localized   map[string]LocalizedText
}

func (a *KnownEnvVar) TitleFor(language string) string {
	result := pickLocalizedText(a.Localized, language, func(t LocalizedText) string {
		return t.Label
	})

	if result != "" {
		return result
	}

	if a.Label == "" {
		return a.Name
	}
	return a.Label
}

func (a *KnownEnvVar) DescriptionFor(language string) string {
	result := pickLocalizedText(a.Localized, language, func(t LocalizedText) string {
		return t.Description
	})

	if result != "" {
		return result
	}

	return a.Description
}

type AgentFeature struct {
	Id          string
	Type        string //"string";
	Label       string
	Description string
	Placeholder string
	Args        []string
	Env         string
	EnvValue    string
	Options     []AgentOption
	Localized   map[string]LocalizedText
}

func pickLocalizedText(localized map[string]LocalizedText, language string, member func(LocalizedText) string) string {
	text := LocalizedTextResolve(localized, language)
	if text == nil {
		return ""
	}
	return member(*text)
}

func (a *AgentFeature) LabelFor(language string) string {
	result := pickLocalizedText(a.Localized, language, func(t LocalizedText) string {
		return t.Label
	})

	if result != "" {
		return result
	}

	return a.Label
}

func (a *AgentFeature) DescriptionFor(language string) string {
	result := pickLocalizedText(a.Localized, language, func(t LocalizedText) string {
		return t.Description
	})

	if result != "" {
		return result
	}

	return a.Description
}

func (a *AgentFeature) PlaceholderFor(language string) string {
	result := pickLocalizedText(a.Localized, language, func(t LocalizedText) string {
		return t.Placeholder
	})

	if result != "" {
		return result
	}

	return a.Placeholder
}

type LocalizedText struct {
	Label       string
	Description string
	Placeholder string
	Note        string
}

type AgentSignals struct {
	MinVersion      string
	Dialect         string
	Account         *SignalAccountSpec
	Attach          []SignalAttachSpec
	Channels        map[string]SignalChannelSpec
	Status          *SignalStatusSpec
	CredentialFiles []string
}

type SignalAccountSpec struct {
	Env     string
	Default string
}

type SignalAttachSpec struct {
	Args     []string
	Env      map[string]string
	Verified bool
	Note     string
}

type SignalChannelSpec struct {
	Via              string // SignalViaHook;
	Event            string
	Matcher          string
	ChainUserCommand bool
	RefreshInterval  int
}

const SignalViaStatusLine string = "statusLine"
const SignalViaHook string = "hook"
const SignalViaNotify string = "notify"
const SignalViaPlugin string = "plugin"

type SignalStatusSpec struct {
	Working []string
	Waiting []string
	Done    []string
	Error   []string
}

type AgentProbe struct {
	Kind           string // ProbeKindsCommand;
	Framing        string
	Args           []string
	Requests       []ProbeRpcRequest
	Parse          string //"json";
	Select         []string
	TimeoutMs      int // 10_000;
	MinIntervalSec int
	ExclusivePer   string
}

type ProbeRpcRequest struct {
	Method string
	Params json.RawMessage
	Result bool
}

const ProbeKindsCommand string = "command"
const ProbeKindsJsonRpcStdio string = "jsonRpcStdio"
const ProbeKindsCursorUsagestring = "cursorUsage"

const ProbeFramingsLine string = "line"
const ProbeFramingsContentLength string = "contentLength"

type ProviderProtocol string

var ProviderProtocolAnthropic ProviderProtocol = "Anthropic"
var ProviderProtocolOpenAIResponses ProviderProtocol = "OpenAIResponses"
var ProviderProtocolOpenAIChat ProviderProtocol = "OpenAIChat"
var ProviderProtocolGemini ProviderProtocol = "Gemini"
var ProviderProtocolGeminiOfficialKey ProviderProtocol = "GeminiOfficialKey"

type ModelSlotTier string

var ModelSlotTierNone ModelSlotTier = "None"
var ModelSlotTierFlagship ModelSlotTier = "Flagship"
var ModelSlotTierBalanced ModelSlotTier = "Balanced"
var ModelSlotTierFast ModelSlotTier = "Fast"

type AgentProviderCapability struct {
	Protocols                  []string
	Strategy                   string // ProviderMaterializeStrategiesEnv;
	BaseUrlEnv                 string
	ApiKeyEnv                  string
	AltApiKeyEnv               string
	ModelEnv                   string
	TierModelEnvs              map[string]string
	IsolateConfigDirEnv        string
	ModelPrefix                string
	ProtocolModelPrefixes      map[string]string
	ProtocolBaseUrlEnvs        map[string]string
	ProtocolApiKeyEnvs         map[string]string
	ProtocolExtraEnv           map[string]map[string]string
	UnsetEnv                   []string
	ExtraArgs                  []string
	ApplyModelPrefixToModelEnv bool
}

func (a *AgentProviderCapability) SupportsProtocol(protocol ProviderProtocol) bool {
	token := ProviderProtocolToConfigName(protocol)
	return slices.Contains(a.Protocols, token)
}

const ProviderMaterializeStrategiesEnv string = "env"
const ProviderMaterializeStrategiesCodexHomeOverlay string = "codexHomeOverlay"
const ProviderMaterializeStrategiesOpenCodeConfigOverlay string = "opencodeConfigOverlay"
const ProviderMaterializeStrategiesKimiHomeOverlay string = "kimiHomeOverlay"
const ProviderMaterializeStrategiesPiAgentDirOverlay string = "piAgentDirOverlay"
const ProviderMaterializeStrategiesVibeHomeOverlay string = "vibeHomeOverlay"
const ProviderMaterializeStrategiesCrushConfigOverlay string = "crushConfigOverlay"
const ProviderMaterializeStrategiesGrokHomeOverlay string = "grokHomeOverlay"
const ProviderMaterializeStrategiesNanocoderEnvOverlay string = "nanocoderEnvOverlay"
const ProviderMaterializeStrategiesContinueConfigOverlay string = "continueConfigOverlay"
const ProviderMaterializeStrategiesVtCodeConfigOverlay string = "vtcodeConfigOverlay"
const ProviderMaterializeStrategiesMinimaxDataDirOverlay string = "minimaxDataDirOverlay"

const ProviderProtocolNameAnthropic string = "anthropic"
const ProviderProtocolNameOpenAIResponses string = "openaiResponses"
const ProviderProtocolNameOpenAIChat string = "openaiChat"
const ProviderProtocolNameGemini string = "gemini"
const ProviderProtocolNameGeminiOfficialKey string = "geminiOfficialKey"

func ProviderProtocolToConfigName(protocol ProviderProtocol) string {
	switch protocol {
	case ProviderProtocolAnthropic:
		return ProviderProtocolNameAnthropic
	case ProviderProtocolOpenAIResponses:
		return ProviderProtocolNameOpenAIResponses
	case ProviderProtocolOpenAIChat:
		return ProviderProtocolNameOpenAIChat
	case ProviderProtocolGemini:
		return ProviderProtocolNameGemini
	case ProviderProtocolGeminiOfficialKey:
		return ProviderProtocolNameGeminiOfficialKey
	default:
		return ProviderProtocolNameAnthropic
	}
}

func ProviderProtocolDisplayLabel(protocol ProviderProtocol) string {
	switch protocol {
	case ProviderProtocolAnthropic:
		return "Anthropic"
	case ProviderProtocolOpenAIResponses:
		return "OpenAI Responses"
	case ProviderProtocolOpenAIChat:
		return "OpenAI Chat"
	case ProviderProtocolGemini:
		return "Gemini"
	case ProviderProtocolGeminiOfficialKey:
		return "Gemini Official Key"
	default:
		return string(protocol)
	}
}

type AgentProfile struct {
	Enabled           bool // true;
	Command           string
	Model             string
	Effort            string
	Fast              *bool
	Permission        string
	Surface           *AgentSurface
	PromptSuggestions *bool
	DefaultAccountId  string
	DefaultBackend    string
	ExtraArgs         []string
	Env               map[string]string
	Features          map[string]string
}

type AgentLaunchOptions struct {
	Model                 string
	Effort                string
	ModelPinned           bool
	EffortPinned          bool
	BackendPinned         bool
	Fast                  *bool
	Permission            string
	AccountId             string
	BackendRef            string
	Surface               *AgentSurface
	Prompt                string `json:"-"`
	DraftText             string `json:"-"`
	DraftSourceItemId     string `json:"-"`
	CollabThreadId        string `json:"-"`
	CollabTaskId          string `json:"-"`
	CollabDeliveryId      string `json:"-"`
	Resume                bool   `json:"-"`
	SessionId             string
	Env                   map[string]string
	TunnelProvider        *RemoteTunnelProviderSpec `json:"-"`
	TunnelLoopbackBaseUrl string                    `json:"-"`
}

type AgentInstallation struct {
	AgentId           string
	Path              string
	Version           string
	RealPath          string
	FileLength        int64
	LastWriteUtcTicks int64
}

type AgentScanResult struct {
	ScannedAt     time.Time
	Installations []AgentInstallation
}

type AgentCommand struct {
	Executable                string
	Arguments                 []string
	Environment               map[string]string
	UnsetEnvironment          []string
	ForceEnvironment          []string
	ForceEnvironmentValues    map[string]string
	DefaultAccountEnvironment string
	DefaultAccountDirectory   string
}

type ModelProviderRecord struct {
	Id                   string
	Name                 string
	ModelVendor          string
	Protocol             ProviderProtocol // ProviderProtocolAnthropic;
	BaseUrl              string
	AuthEnvPreference    string
	Headers              map[string]string
	Enabled              bool // true;
	IsolateConfigDir     bool // true;
	AllowRemoteTunnel    bool // true;
	EnableAutoModeServer bool
	ExternalId           string
	Source               string
	Models               []ManagedModelSpec
	CreatedAt            time.Time
	ModelsSyncedAt       *time.Time
}

type ManagedModelSpec struct {
	Id               string
	DisplayName      string
	Enabled          bool          // true;
	Tier             ModelSlotTier //ModelSlotTierNone;
	SupportedEfforts []string
	ContextWindow    int
}

func (m *ManagedModelSpec) EffectiveLabel() string {
	if m.DisplayName == "" {
		return m.Id
	}

	return m.DisplayName
}

type PinnedLaunchPreset struct {
	Id          string
	AgentId     string
	BackendRef  string
	ModelId     string
	Effort      string
	CustomLabel string
}

type ProvidersDocument struct {
	Version       int //1;
	Providers     []ModelProviderRecord
	PinnedPresets []PinnedLaunchPreset
}

type RemoteTunnelProviderSpec struct {
	GrantToken           string
	DisplayName          string
	Protocol             ProviderProtocol // ProviderProtocolAnthropic;
	AuthEnvPreference    string
	IsolateConfigDir     bool // true;
	EnableAutoModeServer bool
	Models               []ManagedModelSpec
}

const AgentBackendRefAccountPrefix string = "account:"
const AgentBackendRefProviderPrefix string = "provider:"
const AgentBackendRefTunnelPrefix string = "tunnel:"

func AgentBackendRefAccount(accountId string) string {
	return AgentBackendRefAccountPrefix + accountId
}
func AgentBackendRefProvider(providerId string) string {
	return AgentBackendRefProviderPrefix + providerId
}
func AgentBackendRefTunnel(providerId string) string {
	return AgentBackendRefTunnelPrefix + providerId
}

func AgentBackendRefTryParseAccount(value string) (bool, string) {
	return agentBackendRefTryStripPrefix(value, AgentBackendRefAccountPrefix)
}
func AgentBackendRefTryParseProvider(value string) (bool, string) {
	return agentBackendRefTryStripPrefix(value, AgentBackendRefProviderPrefix)
}
func AgentBackendRefTryParseTunnel(value string) (bool, string) {
	return agentBackendRefTryStripPrefix(value, AgentBackendRefTunnelPrefix)
}

func agentBackendRefTryStripPrefix(value, prefix string) (bool, string) {
	if value != "" && strings.HasPrefix(value, prefix) {
		var rest = strings.TrimSpace(value[len(prefix):])
		if len(rest) > 0 {
			return true, rest
		}
	}
	return false, ""
}

type CollabIsolationMode string

var CollabIsolationModeShared CollabIsolationMode = "Shared"
var CollabIsolationModeWorktree CollabIsolationMode = "Worktree"
var CollabIsolationModeReadOnly CollabIsolationMode = "ReadOnly"

type CollabDeviceOptions struct {
	Mentionable bool
}

const CollabSettingsDefaultMaxNegotiationHops int = 6
const CollabSettingsMinNegotiationHops int = 2
const CollabSettingsMaxAllowedNegotiationHops int = 24
const CollabSettingsDefaultMaxDelegationDepth int = 2

type CollabSettings struct {
	Enabled                   bool                // true;
	DefaultIsolation          CollabIsolationMode // CollabIsolationModeShared;
	MaxNegotiationHops        int                 // CollabSettingsDefaultMaxNegotiationHops;
	MaxDelegationDepth        int                 // CollabSettingsDefaultMaxDelegationDepth;
	AutoWakeupCaller          bool                // true;
	EnableTerminalBridge      bool                // true;
	AllowRemoteHosts          bool                // true;
	DefaultRemotePermission   string              // PermissionModesFull;
	AllowRemoteFullAccess     bool                // true;
	AutoFetchDeviceWorkspaces bool                // true;
	Devices                   map[string]CollabDeviceOptions
}

func (c *CollabSettings) IsDeviceMentionable(hostId string) bool {
	if options, ok := c.Devices[hostId]; ok && options.Mentionable {
		return true
	}
	return false
}

const CollabMentionKindSession string = "session"
const CollabMentionKindAgent string = "agent"
const CollabMentionKindDeviceAgent string = "device-agent"

func CollabMentionKindIsCollab(kind string) bool {
	return kind == CollabMentionKindSession || kind == CollabMentionKindAgent || kind == CollabMentionKindDeviceAgent
}

func CollabMentionKindIsAgentLike(kind string) bool {
	return kind == CollabMentionKindAgent || kind == CollabMentionKindDeviceAgent
}

func CollabMentionKindDeviceAgentTarget(hostId, agentId string) string {
	return hostId + "/" + agentId
}

func CollabMentionKindTryParseDeviceAgent(target string) (ok bool, hostId, agentId string) {
	slash := strings.LastIndex(target, "/")
	if slash <= 0 || slash == len(target) {
		return
	}
	hostId = target[:slash]
	agentId = target[(slash + 1):]
	ok = true
	return
}

type CollabOriginKind string

var CollabOriginKindNone CollabOriginKind = "None"
var CollabOriginKindSameProjectParent CollabOriginKind = "SameProjectParent"
var CollabOriginKindLocalParentElsewhere CollabOriginKind = "LocalParentElsewhere"
var CollabOriginKindOtherDevice CollabOriginKind = "OtherDevice"

type DeviceParent struct {
	Title       string
	SameProject bool
	Host        string
}

type CollabOrigin struct {
	Kind    CollabOriginKind
	Device  string
	Session string
}

func CollabOriginIsSameDevice(candidateId, candidateName, viewingDeviceId, viewingDeviceName string) bool {
	if candidateId != "" && viewingDeviceId != "" {
		return strings.EqualFold(strings.TrimSpace(candidateId), strings.TrimSpace(viewingDeviceId))
	}
	if candidateName != "" && viewingDeviceName != "" {
		return strings.EqualFold(strings.TrimSpace(candidateName), strings.TrimSpace(viewingDeviceName))
	}
	return false
}

func CollabOriginDescribe(
	parent *DeviceParent,
	originDevice,
	originSession,
	originDeviceId,
	viewingDeviceId,
	viewingDeviceName string) *CollabOrigin {
	if parent != nil {
		kind := CollabOriginKindSameProjectParent
		if !parent.SameProject {
			kind = CollabOriginKindLocalParentElsewhere
		}
		if len(parent.Host) > 0 {
			if CollabOriginIsSameDevice(originDeviceId, parent.Host, viewingDeviceId, viewingDeviceName) {
				return &CollabOrigin{Kind: kind, Session: parent.Title}
			}
			return &CollabOrigin{Kind: CollabOriginKindOtherDevice, Device: parent.Host, Session: parent.Title}
		}
		return &CollabOrigin{Kind: kind, Session: parent.Title}
	}

	if originDevice == "" {
		return nil
	}

	if CollabOriginIsSameDevice(originDeviceId, originDevice, viewingDeviceId, viewingDeviceName) {
		return nil
	}
	return &CollabOrigin{Kind: CollabOriginKindOtherDevice, Device: originDevice, Session: originSession}
}

type ExecutionDeviceKind string

var ExecutionDeviceKindLocal ExecutionDeviceKind = "Local"
var ExecutionDeviceKindDesktop ExecutionDeviceKind = "Desktop"
var ExecutionDeviceKindCloud ExecutionDeviceKind = "Cloud"
var ExecutionDeviceKindSsh ExecutionDeviceKind = "Ssh"

type CollabPresentation struct {
	ShowExecutionDevice bool
	ExecutionHostId     string
	ExecutionHostName   string
	ExecutionKind       ExecutionDeviceKind
	ShowOrigin          bool
	Origin              CollabOrigin
	ShowIsolationBadge  bool
	IsolationBadge      string
	ShortBranchLabel    string
	HasMetaLine         bool
}

type CollabPerspectiveInput struct {
	ViewingDeviceId     string
	ViewingDeviceName   string
	ExecutionHostId     string
	ExecutionHostName   string
	ExecutionKind       ExecutionDeviceKind
	Parent              *DeviceParent
	OriginDeviceId      string
	OriginDeviceName    string
	OriginSession       string
	Isolation           string
	WorkspaceBranch     string
	InsideWorktreeGroup bool
	IsNestedUnderParent bool
}

func CollabPerspectiveResolve(input CollabPerspectiveInput) CollabPresentation {
	showExecution := input.ExecutionKind != ExecutionDeviceKindLocal && input.ExecutionHostName != "" && !CollabOriginIsSameDevice(input.ExecutionHostId, input.ExecutionHostName, input.ViewingDeviceId, input.ViewingDeviceName)

	origin := CollabOriginDescribe(
		input.Parent,
		input.OriginDeviceName,
		input.OriginSession,
		input.OriginDeviceId,
		input.ViewingDeviceId,
		input.ViewingDeviceName)

	kind := CollabOriginKindNone
	if origin != nil {
		kind = origin.Kind
	}
	showOrigin := false
	if kind == CollabOriginKindLocalParentElsewhere {
		showOrigin = !input.IsNestedUnderParent
	} else if kind == CollabOriginKindOtherDevice {
		showOrigin = true
	}

	shortBranch := FormatShortBranchName(input.WorkspaceBranch)

	isolationBadge := ""
	if input.Isolation == "worktree" && !input.InsideWorktreeGroup && shortBranch == "" {
		isolationBadge = "wt"
	} else if input.Isolation == "read_only" {
		isolationBadge = "ro"
	}

	showBranchInRow := !input.InsideWorktreeGroup && shortBranch != ""
	hasMetaLine := showExecution || showOrigin || showBranchInRow

	result := CollabPresentation{
		ShowExecutionDevice: showExecution,
		ExecutionKind:       ExecutionDeviceKindLocal,
		ShowOrigin:          showOrigin,
		ShowIsolationBadge:  isolationBadge != "",
		IsolationBadge:      isolationBadge,
		HasMetaLine:         hasMetaLine,
	}
	if showOrigin {
		result.Origin = *origin
	}

	if showExecution {
		result.ExecutionHostId = input.ExecutionHostId
		result.ExecutionHostName = input.ExecutionHostName
		result.ExecutionKind = input.ExecutionKind
	}

	if showBranchInRow {
		result.ShortBranchLabel = shortBranch
	}

	return result
}

func LocalizedTextResolve(localized map[string]LocalizedText, language string) *LocalizedText {
	var prefixfunc = func(tag string) string {
		var i = strings.IndexAny(tag, "-_")
		if i < 0 {
			return tag
		}
		return tag[:i]
	}

	if len(localized) == 0 || language == "" {
		return nil
	}
	for k, v := range localized {
		if strings.EqualFold(k, language) {
			return &v
		}
	}

	prefix := prefixfunc(language)
	for k, v := range localized {
		if strings.EqualFold(k, prefix) {
			return &v
		}
	}
	for k, v := range localized {
		if strings.EqualFold(prefixfunc(k), prefix) {
			return &v
		}
	}

	return nil
}

type ProviderImportConflictAction string

var ProviderImportConflictActionCreateNew ProviderImportConflictAction = "CreateNew"
var ProviderImportConflictActionUpdateExisting ProviderImportConflictAction = "UpdateExisting"

type ProviderImportPayload struct {
	Version              int // 1;
	Source               string
	HomepageUrl          string
	IsAutoProtocolFanOut bool
	Items                []ProviderImportItem
}

type ProviderImportItem struct {
	ExternalId           string
	Name                 string
	Protocol             ProviderProtocol // ProviderProtocolAnthropic;
	BaseUrl              string
	ApiKey               string
	AuthEnvPreference    string
	Headers              map[string]string
	IsolateConfigDir     bool // true;
	AllowRemoteTunnel    bool // true;
	EnableAutoModeServer bool
	PresetId             string
	SelectedByDefault    bool // true;
	IsInsecureHttp       bool
	TargetHost           string
	Models               []ManagedModelSpec
	PinAgents            []string
}
