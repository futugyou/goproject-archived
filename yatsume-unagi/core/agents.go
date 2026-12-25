package core

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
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

const AgentCliMcpClaudeConfig string = "claudeConfig"
const AgentCliMcpCodexConfig string = "codexConfig"
const AgentCliMcpCursorPlugin string = "cursorPlugin"
const AgentCliMcpCopilotConfig string = "copilotConfig"
const AgentCliMcpUnsupported string = "unsupported"

func IsAgentCliMcpModesSupported(mode string) bool {
	return mode == AgentCliMcpClaudeConfig || mode == AgentCliMcpCodexConfig || mode == AgentCliMcpCursorPlugin || mode == AgentCliMcpCopilotConfig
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
	Node    string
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

type AgentKeySetup struct {
	Preset   string
	Env      string
	OwnFiles []string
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
	McpServers            []string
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
	switch kind {
	case CollabOriginKindLocalParentElsewhere:
		showOrigin = !input.IsNestedUnderParent
	case CollabOriginKindOtherDevice:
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
	Target               ProviderImportTarget //ProviderImportLocal;
	CloudMachineId       string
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

const ProviderImportLinkScheme string = "octopus"
const ProviderImportLinkHost string = "provider"
const ProviderImportLinkPath string = "/import"
const ProviderImportLinkCurrentVersion int = 1
const ProviderImportLinkMaxUriLength int = 32 * 1024
const ProviderImportLinkMaxDecompressedBytes int = 64 * 1024
const ProviderImportLinkMaxProviders int = 10
const ProviderImportLinkMaxModelsPerProvider int = 200
const ProviderImportLinkMaxHeaders int = 16
const ProviderImportLinkMaxNameLength int = 128
const ProviderImportLinkMaxExternalIdLength int = 128

var ForbiddenHeaders = map[string]struct{}{
	"Host":                {},
	"Content-Length":      {},
	"Transfer-Encoding":   {},
	"Connection":          {},
	"Keep-Alive":          {},
	"Proxy-Authenticate":  {},
	"Proxy-Authorization": {},
	"TE":                  {},
	"Trailer":             {},
	"Upgrade":             {},
}

var FanOutOrder = []ProviderProtocol{
	ProviderProtocolAnthropic,
	ProviderProtocolOpenAIResponses,
	ProviderProtocolOpenAIChat,
	ProviderProtocolGemini,
}

func IsProviderImportUri(uri *url.URL) bool {
	return uri != nil && strings.EqualFold(uri.Scheme, ProviderImportLinkScheme) && strings.EqualFold(uri.Host, ProviderImportLinkHost) && strings.EqualFold(strings.TrimRight(uri.Path, "/"), ProviderImportLinkPath)
}

func ParseProviderImportPayload(text string) (*ProviderImportPayload, error) {
	if text == "" {
		return nil, errors.New("Empty provider import input.")
	}

	trimmed := strings.TrimSpace(text)
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return parseProviderImportJson([]byte(trimmed), nil)
	}

	if len(trimmed) > ProviderImportLinkMaxUriLength {
		return nil, fmt.Errorf("Import link exceeds maximum allowed length (%d characters).", ProviderImportLinkMaxUriLength)
	}

	uri, err := url.Parse(trimmed)
	if err != nil || !uri.IsAbs() {
		return nil, fmt.Errorf("Invalid URI or JSON format: %s", trimmed)
	}
	return ParseProviderImportParse(uri)
}

func parseProviderImportJson(jsonBytes []byte, queryOverrides map[string]string) (*ProviderImportPayload, error) {
	var rootAny any
	dec := json.NewDecoder(bytes.NewReader(jsonBytes))
	dec.UseNumber()
	if err := dec.Decode(&rootAny); err != nil {
		return nil, fmt.Errorf("Invalid JSON payload: %w", err)
	}

	rootObj, ok := rootAny.(map[string]any)
	if !ok {
		return nil, errors.New("Provider import JSON root must be an object.")
	}

	version := ProviderImportLinkCurrentVersion
	if parsedVersion, found := tryGetInt(rootObj, "version", "v"); found {
		if parsedVersion < 1 || parsedVersion > ProviderImportLinkCurrentVersion {
			return nil, fmt.Errorf("Unsupported protocol version v%d.", parsedVersion)
		}
		version = parsedVersion
	}

	var topSourceRaw string
	if v := getString(rootObj, "source", "from"); v != "" {
		topSourceRaw = v
	} else if queryOverrides != nil {
		topSourceRaw = getFirst(queryOverrides, "source", "from")
	}
	topSource := sanitizeSingleLine(topSourceRaw, 64)

	var topHomepageRaw string
	if v := getString(rootObj, "homepage", "docsUrl"); v != "" {
		topHomepageRaw = v
	} else if queryOverrides != nil {
		topHomepageRaw = getFirst(queryOverrides, "docsUrl", "homepage")
	}
	topHomepage := validateOptionalHomepage(topHomepageRaw)

	rawTarget := ""
	if queryOverrides != nil {
		rawTarget = getFirst(queryOverrides, "target", "destination", "scope")
	}
	if rawTarget == "" {
		rawTarget = getString(rootObj, "target", "destination", "scope")
	}

	topTarget, err := TryParseProviderImportTarget(rawTarget)
	if err != nil {
		return nil, err
	}

	rawmachineId := ""
	if queryOverrides != nil {
		rawmachineId = getFirst(queryOverrides, "cloudMachineId", "machineId", "cloudId")
	}
	if rawmachineId == "" {
		rawmachineId = getString(rootObj, "cloudMachineId", "machineId", "cloudId")
	}
	topCloudMachineId := sanitizeSingleLine(rawmachineId, 128)

	var queryApiKey, queryBaseUrl, queryName string
	if queryOverrides != nil {
		queryApiKey = sanitizeApiKey(getFirst(queryOverrides, "apiKey", "key", "token"))
		queryBaseUrl = getFirst(queryOverrides, "baseUrl", "endpoint", "url", "host", "apiHost")
		queryName = decodeDisplayValue(getFirst(queryOverrides, "name", "title", "provider"))
	}

	var itemObjects []map[string]any
	if providersVal, exists := tryGetPropertyIgnoreCase(rootObj, "providers"); exists {
		if providersSlice, isSlice := providersVal.([]any); isSlice {
			for _, entry := range providersSlice {
				if entryMap, isMap := entry.(map[string]any); isMap {
					itemObjects = append(itemObjects, entryMap)
				}
			}
		}
	} else {
		// Single-provider JSON object shorthand (also matches Cherry Studio {cherryConfig} payload).
		itemObjects = append(itemObjects, rootObj)
	}

	if len(itemObjects) == 0 {
		return nil, errors.New("No provider entries found in payload.")
	}

	if len(itemObjects) > ProviderImportLinkMaxProviders {
		return nil, fmt.Errorf("Payload contains too many providers (max %d).", ProviderImportLinkMaxProviders)
	}

	items := make([]ProviderImportItem, 0)
	anyAutoFanOut := false

	for _, entry := range itemObjects {
		rawBaseUrl := coalesceString(getString(entry, "baseUrl", "endpoint", "url", "apiHost", "host"), queryBaseUrl)
		rawApiKey := coalesceString(sanitizeApiKey(getString(entry, "apiKey", "key", "token")), queryApiKey)
		rawName := coalesceString(getString(entry, "name", "title", "provider"), queryName)
		rawProtocol := getString(entry, "protocol", "protocols", "apiFormat", "type")
		authEnv := normalizeAuthEnv(getString(entry, "authEnv", "authEnvPreference", "authType"))
		presetId := sanitizeSingleLine(getString(entry, "preset", "template"), 80)
		externalId := sanitizeSingleLine(getString(entry, "externalId", "id"), ProviderImportLinkMaxExternalIdLength)
		isolate := getBool(entry, true, "isolateConfigDir", "isolate")
		tunnel := getBool(entry, true, "allowRemoteTunnel", "tunnel")
		autoModeServer := getBool(entry, false, "enableAutoModeServer", "autoModeServer")

		headers, err := parseHeaders(entry)
		if err != nil {
			return nil, err
		}

		models := parseJsonModels(entry)
		pinAgents := parseJsonStringList(entry, "pinAgents", "pin", 8)

		protocols, isAutoFanOut, err := resolveProtocols(rawProtocol)
		if err != nil {
			return nil, err
		}

		isSingleGeminiOfficial := !isAutoFanOut && len(protocols) == 1 && protocols[0] == ProviderProtocolGeminiOfficialKey
		var validatedBaseUri *url.URL
		isInsecureHttp := false

		if !isSingleGeminiOfficial {
			validatedBaseUri, isInsecureHttp, err = ValidateEndpointUrl(rawBaseUrl)
			if err != nil {
				return nil, err
			}
		} else if strings.TrimSpace(rawBaseUrl) != "" {
			validatedBaseUri, isInsecureHttp, err = ValidateEndpointUrl(rawBaseUrl)
			if err != nil {
				return nil, err
			}
		}

		baseName := sanitizeSingleLine(rawName, ProviderImportLinkMaxNameLength)
		if strings.TrimSpace(baseName) == "" {
			if isSingleGeminiOfficial {
				baseName = "Google AI Studio"
			} else if validatedBaseUri != nil && validatedBaseUri.Hostname() != "" {
				baseName = validatedBaseUri.Hostname()
			} else {
				baseName = "Imported Provider"
			}
		}

		if isAutoFanOut {
			anyAutoFanOut = true
		}

		var fanOutProtocols []ProviderProtocol
		if isAutoFanOut {
			fanOutProtocols = FanOutOrder
		} else {
			fanOutProtocols = protocols
		}

		var defaultSelection map[ProviderProtocol]struct{}
		if isAutoFanOut {
			defaultSelection = resolveAutoFanOutDefaultSelection(validatedBaseUri)
		}

		isMulti := len(fanOutProtocols) > 1
		rawBaseStr := rawBaseUrl

		for _, proto := range fanOutProtocols {
			var effectiveBaseUrl string
			if proto == ProviderProtocolGeminiOfficialKey {
				effectiveBaseUrl = "https://generativelanguage.googleapis.com"
			} else if isMulti {
				effectiveBaseUrl = NormalizeBaseUrlForProtocol(rawBaseStr, proto, true)
			} else {
				effectiveBaseUrl = strings.TrimRight(strings.TrimSpace(rawBaseStr), "/")
			}

			var targetHost string
			if u, uErr := url.ParseRequestURI(effectiveBaseUrl); uErr == nil && u.Hostname() != "" {
				h := u.Hostname()
				targetHost = h
			} else if validatedBaseUri != nil && validatedBaseUri.Hostname() != "" {
				h := validatedBaseUri.Hostname()
				targetHost = h
			}

			var itemName string
			if isMulti {
				itemName = sanitizeSingleLine(
					fmt.Sprintf("%s (%s)", baseName, ProviderProtocolDisplayLabel(proto)),
					ProviderImportLinkMaxNameLength,
				)
			} else {
				itemName = baseName
			}

			var itemExternalId string
			if strings.TrimSpace(externalId) != "" {
				var ext string
				if isMulti {
					ext = sanitizeSingleLine(
						fmt.Sprintf("%s:%s", externalId, ProviderProtocolToConfigName(proto)),
						ProviderImportLinkMaxExternalIdLength,
					)
				} else {
					ext = externalId
				}
				if strings.TrimSpace(ext) != "" {
					itemExternalId = ext
				}
			}

			var authEnvPref string
			if proto == ProviderProtocolAnthropic {
				if strings.TrimSpace(authEnv) != "" {
					authEnvPref = authEnv
				} else {
					authEnvPref = "ANTHROPIC_AUTH_TOKEN"
				}
			}

			copiedHeaders := make(map[string]string, len(headers))
			for k, v := range headers {
				copiedHeaders[k] = v
			}

			selectedByDefault := true
			if defaultSelection != nil {
				_, selectedByDefault = defaultSelection[proto]
			}

			items = append(items, ProviderImportItem{
				ExternalId:           itemExternalId,
				Name:                 itemName,
				Protocol:             proto,
				BaseUrl:              effectiveBaseUrl,
				ApiKey:               rawApiKey,
				AuthEnvPreference:    authEnvPref,
				Headers:              copiedHeaders,
				IsolateConfigDir:     isolate,
				AllowRemoteTunnel:    tunnel,
				EnableAutoModeServer: proto == ProviderProtocolAnthropic && autoModeServer,
				PresetId:             presetId,
				SelectedByDefault:    selectedByDefault,
				IsInsecureHttp:       proto != ProviderProtocolGeminiOfficialKey && isInsecureHttp,
				TargetHost:           targetHost,
				Models:               cloneModels(models),
				PinAgents:            append([]string(nil), pinAgents...),
			})
		}
	}

	if len(items) == 0 || len(items) > ProviderImportLinkMaxProviders {
		return nil, fmt.Errorf("Expanded provider count must be between 1 and %d.", ProviderImportLinkMaxProviders)
	}

	return &ProviderImportPayload{
		Version:              version,
		Source:               topSource,
		HomepageUrl:          topHomepage,
		IsAutoProtocolFanOut: anyAutoFanOut && len(itemObjects) == 1,
		Items:                items,
		Target:               topTarget,
		CloudMachineId:       topCloudMachineId,
	}, nil
}

func decodeDisplayValue(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	cleaned := strings.TrimSpace(strings.ReplaceAll(value, "+", " "))
	return cleaned
}

func sanitizeSingleLine(value string, maxLength int) string {
	if strings.TrimSpace(value) == "" || maxLength <= 0 {
		return ""
	}
	var sb strings.Builder
	trimmed := strings.TrimSpace(value)
	count := 0
	for _, ch := range trimmed {
		if unicode.IsControl(ch) {
			continue
		}
		sb.WriteRune(ch)
		count++
		if count >= maxLength {
			break
		}
	}
	return strings.TrimSpace(sb.String())
}

func getFirst(m map[string]string, keys ...string) string {
	for _, k := range keys {
		if val, ok := m[k]; ok && strings.TrimSpace(val) != "" {
			v := val
			return v
		}
	}
	return ""
}

func getString(obj map[string]any, keys ...string) string {
	for _, k := range keys {
		if el, ok := tryGetPropertyIgnoreCase(obj, k); ok {
			if s, isStr := el.(string); isStr && strings.TrimSpace(s) != "" {
				v := s
				return v
			}
		}
	}
	return ""
}

func tryGetInt(obj map[string]any, keys ...string) (int, bool) {
	for _, k := range keys {
		if el, ok := tryGetPropertyIgnoreCase(obj, k); ok {
			switch v := el.(type) {
			case json.Number:
				if i64, err := v.Int64(); err == nil {
					return int(i64), true
				}
			case float64:
				return int(v), true
			case int:
				return v, true
			case int64:
				return int(v), true
			case string:
				var parsed int
				if _, err := fmt.Sscanf(strings.TrimSpace(v), "%d", &parsed); err == nil {
					return parsed, true
				}
			}
		}
	}
	return 0, false
}

func getBool(obj map[string]any, defaultValue bool, keys ...string) bool {
	for _, k := range keys {
		if el, ok := tryGetPropertyIgnoreCase(obj, k); ok {
			switch v := el.(type) {
			case bool:
				return v
			case string:
				return parseBool(v, defaultValue)
			case json.Number:
				if i64, err := v.Int64(); err == nil {
					return i64 != 0
				}
			case float64:
				return v != 0
			case int:
				return v != 0
			}
		}
	}
	return defaultValue
}

func parseJsonStringList(obj map[string]any, primaryKey, fallbackKey string, maxCount int) []string {
	list := make([]string, 0)
	el, ok := tryGetPropertyIgnoreCase(obj, primaryKey)
	if !ok {
		el, ok = tryGetPropertyIgnoreCase(obj, fallbackKey)
	}
	if !ok || maxCount <= 0 {
		return list
	}

	if s, isStr := el.(string); isStr {
		return parseCsv(s, maxCount)
	}

	if arr, isArr := el.([]any); isArr {
		seen := make(map[string]struct{})
		for _, item := range arr {
			if len(list) >= maxCount {
				break
			}
			s, isStr := item.(string)
			if !isStr {
				continue
			}
			val := sanitizeSingleLine(s, 80)
			lowerKey := strings.ToLower(val)
			if strings.TrimSpace(val) != "" {
				if _, exists := seen[lowerKey]; !exists {
					seen[lowerKey] = struct{}{}
					list = append(list, val)
				}
			}
		}
	}
	return list
}

func tryGetPropertyIgnoreCase(obj map[string]any, name string) (any, bool) {
	if val, ok := obj[name]; ok {
		return val, true
	}
	for k, val := range obj {
		if strings.EqualFold(k, name) {
			return val, true
		}
	}
	return nil, false
}

func parseBool(raw string, defaultValue bool) bool {
	if strings.TrimSpace(raw) == "" {
		return defaultValue
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return defaultValue
	}
}

func parseCsv(raw string, maxCount int) []string {
	list := make([]string, 0)
	if strings.TrimSpace(raw) == "" || maxCount <= 0 {
		return list
	}
	seen := make(map[string]struct{})
	for _, part := range strings.Split(raw, ",") {
		if len(list) >= maxCount {
			break
		}
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		clean := sanitizeSingleLine(trimmed, 160)
		if strings.TrimSpace(clean) != "" {
			if _, exists := seen[clean]; !exists {
				seen[clean] = struct{}{}
				list = append(list, clean)
			}
		}
	}
	return list
}

func sanitizeApiKey(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	trimmed := strings.TrimSpace(raw)
	if containsControlChars(trimmed) {
		return ""
	}
	return trimmed
}

func containsControlChars(value string) bool {
	for _, ch := range value {
		if unicode.IsControl(ch) {
			return true
		}
	}
	return false
}

func cloneModels(models []ManagedModelSpec) []ManagedModelSpec {
	if len(models) == 0 {
		return nil
	}
	out := make([]ManagedModelSpec, len(models))
	for i, m := range models {
		var efforts []string
		if len(m.SupportedEfforts) > 0 {
			efforts = append([]string(nil), m.SupportedEfforts...)
		}
		out[i] = ManagedModelSpec{
			Id:               m.Id,
			DisplayName:      m.DisplayName,
			Enabled:          m.Enabled,
			Tier:             m.Tier,
			SupportedEfforts: efforts,
			ContextWindow:    m.ContextWindow,
		}
	}
	return out
}

func validateOptionalHomepage(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	trimmed := strings.TrimSpace(raw)
	if containsControlChars(trimmed) {
		return ""
	}
	u, err := url.ParseRequestURI(trimmed)
	if err == nil && strings.EqualFold(u.Scheme, "https") && u.User == nil {
		abs := u.String()
		return abs
	}
	return ""
}

func coalesceString(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	if strings.TrimSpace(b) != "" {
		return b
	}
	return ""
}

func normalizeAuthEnv(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "anthropic_api_key", "apikey", "api_key", "api-key":
		return "ANTHROPIC_API_KEY"
	case "anthropic_auth_token", "token", "auth_token", "auth-token":
		return "ANTHROPIC_AUTH_TOKEN"
	default:
		return ""
	}
}

func parseHeaders(entry map[string]any) (map[string]string, error) {
	headers := make(map[string]string)

	headersVal, ok := tryGetPropertyIgnoreCase(entry, "headers")
	if !ok {
		return headers, nil
	}
	headersObj, isObj := headersVal.(map[string]any)
	if !isObj {
		return headers, nil
	}

	for rawKey, rawVal := range headersObj {
		if len(headers) >= ProviderImportLinkMaxHeaders {
			return nil, fmt.Errorf("Too many custom headers (max %d).", ProviderImportLinkMaxHeaders)
		}

		key := strings.TrimSpace(rawKey)
		if key == "" || containsControlChars(key) {
			return nil, errors.New("Custom header name is invalid.")
		}
		if _, forbidden := ForbiddenHeaders[key]; forbidden {
			return nil, fmt.Errorf("Custom header '%s' is not allowed.", key)
		}

		var val string
		switch v := rawVal.(type) {
		case string:
			val = v
		case nil:
			val = ""
		default:
			b, err := json.Marshal(v)
			if err != nil {
				val = fmt.Sprint(v)
			} else {
				val = string(b)
			}
		}

		if containsControlChars(val) {
			return nil, fmt.Errorf("Custom header '%s' contains invalid control characters.", key)
		}

		headers[key] = strings.TrimSpace(val)
	}

	return headers, nil
}

func parseJsonModels(entry map[string]any) []ManagedModelSpec {
	result := make([]ManagedModelSpec, 0)
	seen := make(map[string]struct{})

	if modelsVal, ok := tryGetPropertyIgnoreCase(entry, "models"); ok {
		if s, isStr := modelsVal.(string); isStr {
			for _, id := range parseCsv(s, ProviderImportLinkMaxModelsPerProvider) {
				if _, exists := seen[id]; !exists {
					seen[id] = struct{}{}
					result = append(result, ManagedModelSpec{
						Id:      id,
						Enabled: true,
					})
				}
			}
		} else if arr, isArr := modelsVal.([]any); isArr {
			for _, item := range arr {
				if len(result) >= ProviderImportLinkMaxModelsPerProvider {
					break
				}

				if itemStr, isItemStr := item.(string); isItemStr {
					id := sanitizeSingleLine(itemStr, 160)
					if id != "" {
						if _, exists := seen[id]; !exists {
							seen[id] = struct{}{}
							result = append(result, ManagedModelSpec{
								Id:      id,
								Enabled: true,
							})
						}
					}
				} else if itemObj, isItemObj := item.(map[string]any); isItemObj {
					id := sanitizeSingleLine(getStringVal(itemObj, "id", "model"), 160)
					if id == "" {
						continue
					}
					if _, exists := seen[id]; exists {
						continue
					}
					seen[id] = struct{}{}

					displayName := sanitizeSingleLine(getStringVal(itemObj, "displayName", "name"), 160)
					enabled := getBool(itemObj, true, "enabled")
					tier := parseTier(getStringVal(itemObj, "tier"))

					rawEfforts := parseJsonStringList(itemObj, "efforts", "supportedEfforts", 8)
					effortSeen := make(map[string]struct{}, len(rawEfforts))
					efforts := make([]string, 0, len(rawEfforts))
					for _, e := range rawEfforts {
						lower := strings.ToLower(e)
						if _, exists := effortSeen[lower]; !exists {
							effortSeen[lower] = struct{}{}
							efforts = append(efforts, lower)
						}
					}

					var contextWindow int
					if cw, found := tryGetInt(itemObj, "contextWindow"); found && cw > 0 {
						contextWindow = cw
					}

					var effortsSlice []string
					if len(efforts) > 0 {
						effortsSlice = efforts
					}

					result = append(result, ManagedModelSpec{
						Id:               id,
						DisplayName:      displayName,
						Enabled:          enabled,
						Tier:             tier,
						SupportedEfforts: effortsSlice,
						ContextWindow:    contextWindow,
					})
				}
			}
		}
	}

	singleModel := sanitizeSingleLine(getStringVal(entry, "model"), 160)
	if singleModel != "" && len(result) < ProviderImportLinkMaxModelsPerProvider {
		if _, exists := seen[singleModel]; !exists {
			seen[singleModel] = struct{}{}
			result = append(result, ManagedModelSpec{
				Id:      singleModel,
				Enabled: true,
			})
		}
	}

	applyTierShortcut(&result, seen, sanitizeSingleLine(getStringVal(entry, "opus", "flagshipModel", "flagship"), 160), ModelSlotTierFlagship)
	applyTierShortcut(&result, seen, sanitizeSingleLine(getStringVal(entry, "sonnet", "balancedModel", "balanced"), 160), ModelSlotTierBalanced)
	applyTierShortcut(&result, seen, sanitizeSingleLine(getStringVal(entry, "haiku", "fastModel", "fast"), 160), ModelSlotTierFast)

	return result
}

func buildModelsFromCsvAndTiers(rawModels, opusModel, sonnetModel, haikuModel string) []ManagedModelSpec {
	result := []ManagedModelSpec{}
	seen := make(map[string]struct{})
	for _, id := range parseCsv(rawModels, ProviderImportLinkMaxModelsPerProvider) {
		if _, exists := seen[id]; !exists {
			seen[id] = struct{}{}
			result = append(result, ManagedModelSpec{
				Id:      id,
				Enabled: true,
			})
		}
	}
	applyTierShortcut(&result, seen, opusModel, ModelSlotTierFlagship)
	applyTierShortcut(&result, seen, sonnetModel, ModelSlotTierBalanced)
	applyTierShortcut(&result, seen, haikuModel, ModelSlotTierFast)
	return result
}

func resolveProtocols(rawProtocol string) ([]ProviderProtocol, bool, error) {
	protocols := make([]ProviderProtocol, 0)
	isAutoFanOut := false

	if strings.TrimSpace(rawProtocol) == "" {
		isAutoFanOut = true
		return protocols, isAutoFanOut, nil
	}

	trimmed := strings.TrimSpace(rawProtocol)
	if strings.EqualFold(trimmed, "auto") {
		isAutoFanOut = true
		return protocols, isAutoFanOut, nil
	}

	if strings.EqualFold(trimmed, "all") {
		protocols = append(protocols, FanOutOrder...)
		return protocols, isAutoFanOut, nil
	}

	seen := make(map[ProviderProtocol]struct{})
	for _, part := range strings.Split(trimmed, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if strings.EqualFold(p, "auto") {
			isAutoFanOut = true
			return protocols, isAutoFanOut, nil
		}
		if strings.EqualFold(p, "all") {
			for _, fanProto := range FanOutOrder {
				if _, exists := seen[fanProto]; !exists {
					seen[fanProto] = struct{}{}
					protocols = append(protocols, fanProto)
				}
			}
			continue
		}

		parsed, ok := ParseProviderImportLinkProtocolToken(p)
		if !ok {
			return nil, false, fmt.Errorf("Unsupported protocol '%s'.", p)
		}
		if _, exists := seen[parsed]; !exists {
			seen[parsed] = struct{}{}
			protocols = append(protocols, parsed)
		}
	}

	if len(protocols) == 0 {
		isAutoFanOut = true
	}
	return protocols, isAutoFanOut, nil
}

func ValidateEndpointUrl(rawUrl string) (*url.URL, bool, error) {
	if strings.TrimSpace(rawUrl) == "" {
		return nil, false, errors.New("Missing baseUrl.")
	}

	trimmed := strings.TrimSpace(rawUrl)
	if containsControlChars(trimmed) {
		return nil, false, errors.New("baseUrl contains invalid control characters.")
	}

	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, false, errors.New("baseUrl must be a valid absolute URL (e.g. https://api.example.com).")
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, false, fmt.Errorf("Unsupported URL scheme '%s'. Only https:// and http:// are allowed.", parsed.Scheme)
	}

	if parsed.User != nil {
		return nil, false, errors.New("baseUrl must not contain embedded userinfo credentials.")
	}

	host := parsed.Hostname()
	if strings.TrimSpace(host) == "" {
		return nil, false, errors.New("baseUrl is missing a valid host.")
	}

	isLoopback := isLoopbackHost(host)
	isInsecureHttp := scheme == "http" && !isLoopback
	return parsed, isInsecureHttp, nil
}

func resolveAutoFanOutDefaultSelection(baseUri *url.URL) map[ProviderProtocol]struct{} {
	if baseUri != nil {
		path := strings.ToLower(strings.TrimRight(baseUri.EscapedPath(), "/"))
		if strings.HasSuffix(path, "/anthropic") || strings.Contains(path, "/anthropic/") {
			return map[ProviderProtocol]struct{}{
				ProviderProtocolAnthropic: {},
			}
		}
		if strings.Contains(path, "compatible-mode") || strings.HasSuffix(path, "/api/v1") {
			return map[ProviderProtocol]struct{}{
				ProviderProtocolOpenAIChat: {},
			}
		}
		if strings.Contains(strings.ToLower(baseUri.Hostname()), "generativelanguage.googleapis.com") {
			return map[ProviderProtocol]struct{}{
				ProviderProtocolGemini: {},
			}
		}
	}

	// Default multi-protocol fan-out covers flagship coding agents (Claude Code + Codex CLI).
	return map[ProviderProtocol]struct{}{
		ProviderProtocolAnthropic:       {},
		ProviderProtocolOpenAIResponses: {},
	}
}

func NormalizeBaseUrlForProtocol(rawBaseUrl string, protocol ProviderProtocol, isMultiProtocolFanOut bool) string {
	if protocol == ProviderProtocolGeminiOfficialKey {
		return "https://generativelanguage.googleapis.com"
	}

	trimmed := strings.TrimRight(strings.TrimSpace(rawBaseUrl), "/")
	if trimmed == "" {
		return trimmed
	}

	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return trimmed
	}

	path := strings.TrimRight(parsed.EscapedPath(), "/")
	if protocol == ProviderProtocolOpenAIResponses || protocol == ProviderProtocolOpenAIChat {
		if path == "" {
			return trimmed + "/v1"
		}
		return trimmed
	}

	if protocol == ProviderProtocolAnthropic || protocol == ProviderProtocolGemini {
		authority := parsed.Scheme + "://" + parsed.Host
		if strings.EqualFold(path, "/v1") {
			return authority
		}
		if isMultiProtocolFanOut && strings.HasSuffix(strings.ToLower(path), "/v1") && len(path) > 3 {
			strippedPath := path[:len(path)-3]
			return authority + strippedPath
		}
		return trimmed
	}

	return trimmed
}

func getStringVal(obj map[string]any, keys ...string) string {
	for _, k := range keys {
		if el, ok := tryGetPropertyIgnoreCase(obj, k); ok {
			if s, isStr := el.(string); isStr && strings.TrimSpace(s) != "" {
				return s
			}
		}
	}
	return ""
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func parseTier(raw string) ModelSlotTier {
	if strings.TrimSpace(raw) == "" {
		return ModelSlotTierNone
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "flagship", "opus":
		return ModelSlotTierFlagship
	case "balanced", "sonnet":
		return ModelSlotTierBalanced
	case "fast", "haiku":
		return ModelSlotTierFast
	default:
		return ModelSlotTierNone
	}
}

func applyTierShortcut(
	list *[]ManagedModelSpec,
	seen map[string]struct{},
	modelId string,
	tier ModelSlotTier,
) {
	if strings.TrimSpace(modelId) == "" {
		return
	}

	items := *list
	for i := range items {
		if items[i].Id == modelId {
			items[i].Tier = tier
			items[i].Enabled = true
			return
		}
	}

	if len(items) < ProviderImportLinkMaxModelsPerProvider {
		if _, exists := seen[modelId]; !exists {
			seen[modelId] = struct{}{}
			*list = append(items, ManagedModelSpec{
				Id:      modelId,
				Enabled: true,
				Tier:    tier,
			})
		}
	}
}

func ParseProviderImportLinkProtocolToken(raw string) (ProviderProtocol, bool) {
	if strings.TrimSpace(raw) == "" {
		return ProviderProtocolAnthropic, false
	}

	normalized := strings.ToLower(strings.TrimSpace(raw))
	normalized = strings.ReplaceAll(normalized, "_", "")
	normalized = strings.ReplaceAll(normalized, "-", "")

	switch normalized {
	case "anthropic", "claude", "anthropicmessages":
		return ProviderProtocolAnthropic, true
	case "openairesponses", "responses", "codex":
		return ProviderProtocolOpenAIResponses, true
	case "openaichat", "openai", "chat", "openaicompatible", "openaicompletions":
		return ProviderProtocolOpenAIChat, true
	case "gemini", "gemininative", "google":
		return ProviderProtocolGemini, true
	case "geminiofficialkey", "geminiofficial", "aistudio":
		return ProviderProtocolGeminiOfficialKey, true
	default:
		return ProviderProtocolAnthropic, false
	}
}

func ParseProviderImportParse(uri *url.URL) (*ProviderImportPayload, error) {
	if !IsProviderImportUri(uri) {
		return nil, errors.New("Not an octopus://provider/import link.")
	}

	rawURI := uri.String()
	if len(rawURI) > ProviderImportLinkMaxUriLength {
		return nil, fmt.Errorf("Import link exceeds maximum allowed length (%d characters).", ProviderImportLinkMaxUriLength)
	}

	query := parseQuery(uri.RawQuery)

	// Version check (default 1; reject higher major versions so we never misinterpret breaking changes).
	rawVersion := getFirst(query, "v", "version")
	version := ProviderImportLinkCurrentVersion
	if strings.TrimSpace(rawVersion) != "" {
		parsedVersion, err := strconv.Atoi(strings.TrimSpace(rawVersion))
		if err != nil || parsedVersion < 1 {
			return nil, fmt.Errorf("Invalid protocol version '%s'.", rawVersion)
		}
		if parsedVersion > ProviderImportLinkCurrentVersion {
			return nil, fmt.Errorf("Unsupported protocol version v%d. Please update Octopus.", parsedVersion)
		}
		version = parsedVersion
	}

	encodedData := getFirst(query, "data")
	if strings.TrimSpace(encodedData) != "" {
		jsonBytes, err := tryDecodePayloadBytes(encodedData)
		if err != nil {
			return nil, err
		}
		return parseProviderImportJson(jsonBytes, query)
	}

	cherryEncoded := getFirst(query, "cherry", "cherryConfig")
	if strings.TrimSpace(cherryEncoded) != "" {
		jsonBytes, err := tryDecodePayloadBytes(cherryEncoded)
		if err != nil {
			return nil, err
		}
		return parseProviderImportJson(jsonBytes, query)
	}

	return tryParseFlatQuery(query, version)
}

func parseQuery(rawQuery string) map[string]string {
	// Lookup helper getFirst checks keys case-insensitively; storing lowercased keys
	// preserves first-seen precedence while keeping O(1) lookup.
	m := make(map[string]string)
	if rawQuery == "" {
		return m
	}

	trimmed := strings.TrimPrefix(rawQuery, "?")
	for _, pair := range strings.Split(trimmed, "&") {
		if pair == "" {
			continue
		}
		eq := strings.IndexByte(pair, '=')
		if eq <= 0 {
			continue
		}

		// Preserve '+' literally so Base64 / API tokens are never corrupted into spaces.
		key := safeUnescape(pair[:eq])
		val := safeUnescape(pair[eq+1:])
		if key == "" {
			continue
		}

		lowerKey := strings.ToLower(key)
		if _, exists := m[lowerKey]; !exists {
			m[lowerKey] = val
		}
	}
	return m
}

func safeUnescape(s string) string {
	// Replace '+' with "%2B" first so url.QueryUnescape does not convert '+' into space.
	plusProtected := strings.ReplaceAll(s, "+", "%2B")
	unescaped, err := url.QueryUnescape(plusProtected)
	if err != nil {
		return s
	}
	return unescaped
}

func fromBase64Flexible(input string) ([]byte, error) {
	// Normalize URL-safe Base64 ('-' ' ' '_') to standard Base64 ('+' and '/').
	normalized := strings.NewReplacer("-", "+", "_", "/", " ", "+").Replace(input)
	if mod := len(normalized) % 4; mod != 0 {
		normalized += strings.Repeat("=", 4-mod)
	}
	return base64.StdEncoding.DecodeString(normalized)
}

func tryDecodePayloadBytes(encoded string) ([]byte, error) {
	trimmed := strings.TrimSpace(encoded)
	if len(trimmed) > ProviderImportLinkMaxUriLength {
		return nil, errors.New("Encoded payload exceeds maximum allowed size.")
	}

	raw, err := fromBase64Flexible(trimmed)
	if err != nil {
		return nil, errors.New("Payload is not valid Base64/Base64Url.")
	}

	if len(raw) == 0 {
		return nil, errors.New("Payload is empty.")
	}

	// Detect GZip magic bytes (0x1F 0x8B) and stream-decompress with strict cap against zip bombs.
	if len(raw) >= 2 && raw[0] == 0x1F && raw[1] == 0x8B {
		gzReader, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("Invalid GZip payload: %w", err)
		}
		defer gzReader.Close()

		var out bytes.Buffer
		buf := make([]byte, 4096)
		for {
			n, readErr := gzReader.Read(buf)
			if n > 0 {
				if int64(out.Len()+n) > int64(ProviderImportLinkMaxDecompressedBytes) {
					return nil, fmt.Errorf("Decompressed payload exceeds safety limit (%d bytes).", ProviderImportLinkMaxDecompressedBytes)
				}
				out.Write(buf[:n])
			}
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				return nil, fmt.Errorf("Invalid GZip payload: %w", readErr)
			}
		}
		return out.Bytes(), nil
	}

	if len(raw) > ProviderImportLinkMaxDecompressedBytes {
		return nil, fmt.Errorf("Decoded payload exceeds safety limit (%d bytes).", ProviderImportLinkMaxDecompressedBytes)
	}

	return raw, nil
}

func tryParseFlatQuery(query map[string]string, version int) (*ProviderImportPayload, error) {
	rawBaseUrl := getFirst(query, "baseUrl", "endpoint", "url", "host", "apiHost")
	rawApiKey := sanitizeApiKey(getFirst(query, "apiKey", "key", "token"))
	rawName := decodeDisplayValue(getFirst(query, "name", "title", "provider"))
	rawProtocol := getFirst(query, "protocol", "protocols", "apiFormat", "type")
	rawModels := getFirst(query, "models", "model")
	opusModel := sanitizeSingleLine(getFirst(query, "opus", "flagshipModel", "flagship"), 160)
	sonnetModel := sanitizeSingleLine(getFirst(query, "sonnet", "balancedModel", "balanced"), 160)
	haikuModel := sanitizeSingleLine(getFirst(query, "haiku", "fastModel", "fast"), 160)
	authEnv := normalizeAuthEnv(getFirst(query, "authEnv", "authType"))
	presetId := sanitizeSingleLine(getFirst(query, "preset", "template"), 80)
	isolate := parseBool(getFirst(query, "isolate", "isolateConfigDir"), true)
	tunnel := parseBool(getFirst(query, "tunnel", "allowRemoteTunnel"), true)
	autoModeServer := parseBool(getFirst(query, "autoModeServer", "enableAutoModeServer"), false)
	pinAgents := parseCsv(getFirst(query, "pin", "pinAgents"), 8)
	externalId := sanitizeSingleLine(getFirst(query, "externalId", "id"), ProviderImportLinkMaxExternalIdLength)
	source := sanitizeSingleLine(getFirst(query, "source", "from"), 64)
	homepage := validateOptionalHomepage(getFirst(query, "docsUrl", "homepage"))
	rawTarget := getFirst(query, "target", "destination", "scope")
	cloudMachineId := sanitizeSingleLine(getFirst(query, "cloudMachineId", "machineId", "cloudId"), 128)
	target, err := TryParseProviderImportTarget(rawTarget)
	if err != nil {
		return nil, err
	}

	protocols, isAutoFanOut, err := resolveProtocols(rawProtocol)
	if err != nil {
		return nil, err
	}

	baseModels := buildModelsFromCsvAndTiers(rawModels, opusModel, sonnetModel, haikuModel)
	if len(baseModels) > ProviderImportLinkMaxModelsPerProvider {
		baseModels = baseModels[:ProviderImportLinkMaxModelsPerProvider]
	}

	isSingleGeminiOfficial := !isAutoFanOut && len(protocols) == 1 && protocols[0] == ProviderProtocolGeminiOfficialKey

	var validatedBaseUri *url.URL
	var isInsecureHttp bool
	if !isSingleGeminiOfficial || strings.TrimSpace(rawBaseUrl) != "" {
		validatedBaseUri, isInsecureHttp, err = ValidateEndpointUrl(rawBaseUrl)
		if err != nil {
			return nil, err
		}
	}

	baseName := sanitizeSingleLine(rawName, ProviderImportLinkMaxNameLength)
	if strings.TrimSpace(baseName) == "" {
		if isSingleGeminiOfficial {
			baseName = "Google AI Studio"
		} else if validatedBaseUri != nil && validatedBaseUri.Host != "" {
			baseName = validatedBaseUri.Host
		} else {
			baseName = "Imported Provider"
		}
	}

	var fanOutProtocols []ProviderProtocol
	if isAutoFanOut {
		fanOutProtocols = FanOutOrder
	} else {
		fanOutProtocols = protocols
	}

	var defaultSelection map[ProviderProtocol]struct{}
	if isAutoFanOut {
		defaultSelection = resolveAutoFanOutDefaultSelection(validatedBaseUri)
	}
	isMulti := len(fanOutProtocols) > 1

	items := make([]ProviderImportItem, 0, len(fanOutProtocols))
	for _, proto := range fanOutProtocols {
		var effectiveBaseUrl string
		if proto == ProviderProtocolGeminiOfficialKey {
			effectiveBaseUrl = "https://generativelanguage.googleapis.com"
		} else {
			effectiveBaseUrl = NormalizeBaseUrlForProtocol(rawBaseUrl, proto, isMulti)
		}

		var targetHost string
		if parsedEffective, parseErr := url.Parse(effectiveBaseUrl); parseErr == nil && parsedEffective.Host != "" {
			targetHost = parsedEffective.Host
		} else if validatedBaseUri != nil {
			targetHost = validatedBaseUri.Host
		}

		itemName := baseName
		if isMulti {
			itemName = sanitizeSingleLine(fmt.Sprintf("%s (%s)", baseName, ProviderProtocolDisplayLabel(proto)), ProviderImportLinkMaxNameLength)
		}

		var itemExternalId string
		if strings.TrimSpace(externalId) != "" {
			if isMulti {
				itemExternalId = sanitizeSingleLine(fmt.Sprintf("%s:%s", externalId, ProviderProtocolToConfigName(proto)), ProviderImportLinkMaxExternalIdLength)
			} else {
				itemExternalId = externalId
			}
		}

		var authEnvPref string
		if proto == ProviderProtocolAnthropic {
			if authEnv != "" {
				authEnvPref = authEnv
			} else {
				authEnvPref = "ANTHROPIC_AUTH_TOKEN"
			}
		}

		selectedByDefault := true
		if defaultSelection != nil {
			_, selectedByDefault = defaultSelection[proto]
		}

		items = append(items, ProviderImportItem{
			ExternalId:           itemExternalId,
			Name:                 itemName,
			Protocol:             proto,
			BaseUrl:              effectiveBaseUrl,
			ApiKey:               rawApiKey,
			AuthEnvPreference:    authEnvPref,
			IsolateConfigDir:     isolate,
			AllowRemoteTunnel:    tunnel,
			EnableAutoModeServer: proto == ProviderProtocolAnthropic && autoModeServer,
			PresetId:             presetId,
			SelectedByDefault:    selectedByDefault,
			IsInsecureHttp:       proto != ProviderProtocolGeminiOfficialKey && isInsecureHttp,
			TargetHost:           targetHost,
			Models:               cloneModels(baseModels),
			PinAgents:            append([]string(nil), pinAgents...),
		})
	}

	if len(items) == 0 || len(items) > ProviderImportLinkMaxProviders {
		return nil, fmt.Errorf("Provider count must be between 1 and %d.", ProviderImportLinkMaxProviders)
	}

	return &ProviderImportPayload{
		Version:              version,
		Source:               source,
		HomepageUrl:          homepage,
		IsAutoProtocolFanOut: isAutoFanOut,
		Items:                items,
		Target:               target,
		CloudMachineId:       cloudMachineId,
	}, nil
}

type shareModelPayload struct {
	Id            string   `json:"id"`
	DisplayName   string   `json:"displayName,omitempty"`
	Enabled       *bool    `json:"enabled,omitempty"`
	Tier          string   `json:"tier,omitempty"`
	Efforts       []string `json:"efforts,omitempty"`
	ContextWindow int64    `json:"contextWindow,omitempty"`
}

type shareProviderPayload struct {
	ExternalId           string              `json:"externalId,omitempty"`
	Name                 string              `json:"name"`
	Protocol             string              `json:"protocol"`
	BaseURL              string              `json:"baseUrl,omitempty"`
	AuthEnv              string              `json:"authEnv,omitempty"`
	Headers              map[string]string   `json:"headers,omitempty"`
	IsolateConfigDir     bool                `json:"isolateConfigDir"`
	AllowRemoteTunnel    bool                `json:"allowRemoteTunnel"`
	EnableAutoModeServer *bool               `json:"enableAutoModeServer,omitempty"`
	Models               []shareModelPayload `json:"models,omitempty"`
}

type shareEnvelopePayload struct {
	Version   int                    `json:"version"`
	Source    string                 `json:"source"`
	Providers []shareProviderPayload `json:"providers"`
}

func ProviderImportLinkBuildShareUri(record *ModelProviderRecord, compress bool) (string, error) {
	if record == nil {
		return "", errors.New("record must not be nil")
	}

	provider := shareProviderPayload{
		Name:              sanitizeSingleLine(record.Name, ProviderImportLinkMaxNameLength),
		Protocol:          ProviderProtocolToConfigName(record.Protocol),
		IsolateConfigDir:  record.IsolateConfigDir,
		AllowRemoteTunnel: record.AllowRemoteTunnel,
	}

	if trimmed := strings.TrimSpace(record.ExternalId); trimmed != "" {
		provider.ExternalId = trimmed
	}
	if trimmed := strings.TrimSpace(record.BaseUrl); trimmed != "" {
		provider.BaseURL = strings.TrimRight(trimmed, "/")
	}
	if record.Protocol == ProviderProtocolAnthropic {
		if trimmed := strings.TrimSpace(record.AuthEnvPreference); trimmed != "" {
			provider.AuthEnv = trimmed
		}
		if record.EnableAutoModeServer {
			t := true
			provider.EnableAutoModeServer = &t
		}
	}

	if len(record.Headers) > 0 {
		headers := make(map[string]string, len(record.Headers))
		for k, v := range record.Headers {
			trimmedKey := strings.TrimSpace(k)
			if trimmedKey == "" {
				continue
			}
			if _, forbidden := ForbiddenHeaders[strings.ToLower(trimmedKey)]; forbidden {
				continue
			}
			headers[trimmedKey] = v
		}
		if len(headers) > 0 {
			provider.Headers = headers
		}
	}

	if len(record.Models) > 0 {
		limit := len(record.Models)
		if limit > ProviderImportLinkMaxModelsPerProvider {
			limit = ProviderImportLinkMaxModelsPerProvider
		}
		models := make([]shareModelPayload, 0, limit)
		for _, m := range record.Models[:limit] {
			trimmedId := strings.TrimSpace(m.Id)
			if trimmedId == "" {
				continue
			}

			item := shareModelPayload{
				Id: trimmedId,
			}
			if trimmedDisp := strings.TrimSpace(m.DisplayName); trimmedDisp != "" {
				item.DisplayName = trimmedDisp
			}
			if !m.Enabled {
				f := false
				item.Enabled = &f
			}
			if m.Tier != ModelSlotTierNone {
				item.Tier = strings.ToLower(string(m.Tier))
			}
			if len(m.SupportedEfforts) > 0 {
				efforts := make([]string, 0, len(m.SupportedEfforts))
				for _, e := range m.SupportedEfforts {
					if trimmedEffort := strings.TrimSpace(e); trimmedEffort != "" {
						efforts = append(efforts, strings.ToLower(trimmedEffort))
					}
				}
				if len(efforts) > 0 {
					item.Efforts = efforts
				}
			}
			item.ContextWindow = int64(m.ContextWindow)

			models = append(models, item)
		}
		if len(models) > 0 {
			provider.Models = models
		}
	}

	envelope := shareEnvelopePayload{
		Version:   ProviderImportLinkCurrentVersion,
		Source:    "octopus-share",
		Providers: []shareProviderPayload{provider},
	}

	jsonBytes, err := json.Marshal(envelope)
	if err != nil {
		return "", fmt.Errorf("marshal share payload: %w", err)
	}

	encodedBytes := jsonBytes
	if compress {
		var buf bytes.Buffer
		gw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		if err != nil {
			return "", fmt.Errorf("create gzip writer: %w", err)
		}
		if _, err := gw.Write(jsonBytes); err != nil {
			_ = gw.Close()
			return "", fmt.Errorf("write gzip payload: %w", err)
		}
		if err := gw.Close(); err != nil {
			return "", fmt.Errorf("close gzip writer: %w", err)
		}
		encodedBytes = buf.Bytes()
	}

	return fmt.Sprintf(
		"%s://%s%s?v=%d&data=%s",
		ProviderImportLinkScheme,
		ProviderImportLinkHost,
		ProviderImportLinkPath,
		ProviderImportLinkCurrentVersion,
		toBase64Url(encodedBytes),
	), nil
}

type ProviderImportTarget int

var ProviderImportLocal ProviderImportTarget = 1
var ProviderImportCloud ProviderImportTarget = 2
var ProviderImportBoth ProviderImportTarget = ProviderImportLocal | ProviderImportCloud

func FormatProviderImportTarget(target ProviderImportTarget) string {
	switch target {
	case ProviderImportCloud:
		return "cloud"
	case ProviderImportBoth:
		return "both"
	default:
		return "local"
	}
}

func TryParseProviderImportTarget(raw string) (target ProviderImportTarget, err error) {
	target = ProviderImportLocal
	if raw == "" {
		return
	}

	var combined ProviderImportTarget = 0
	for part := range strings.SplitSeq(raw, ",") {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "local", "desktop", "client":
			combined |= ProviderImportLocal
		case "cloud", "octopus-cloud", "octopus_cloud":
			combined |= ProviderImportCloud
		case "both", "all":
			combined |= ProviderImportBoth
		default:
			err = fmt.Errorf("Unsupported import target '%s'. Expected local, cloud, or both.", part)
			return
		}
	}

	if combined != 0 {
		target = combined
	}
	return
}

func ProviderImportLinkBuildQueryUri(
	baseUrl string,
	apiKey *string,
	name *string,
	protocol *string,
	source *string,
	models []string,
	target ProviderImportTarget,
	cloudMachineId *string,
) string {
	parts := []string{fmt.Sprintf("v=%d", ProviderImportLinkCurrentVersion)}
	if target != ProviderImportLocal {
		parts = append(parts, "target="+FormatProviderImportTarget(target))
	}
	if cloudMachineId != nil && strings.TrimSpace(*cloudMachineId) != "" {
		parts = append(parts, "cloudMachineId="+escapeUriComponent(strings.TrimSpace(*cloudMachineId)))
	}
	if name != nil && strings.TrimSpace(*name) != "" {
		parts = append(parts, "name="+escapeUriComponent(strings.TrimSpace(*name)))
	}
	if protocol != nil && strings.TrimSpace(*protocol) != "" {
		parts = append(parts, "protocol="+escapeUriComponent(strings.TrimSpace(*protocol)))
	}
	if strings.TrimSpace(baseUrl) != "" {
		parts = append(parts, "baseUrl="+escapeUriComponent(strings.TrimSpace(baseUrl)))
	}
	if apiKey != nil && strings.TrimSpace(*apiKey) != "" {
		parts = append(parts, "apiKey="+escapeUriComponent(strings.TrimSpace(*apiKey)))
	}
	if len(models) > 0 {
		cleaned := make([]string, 0, len(models))
		for _, m := range models {
			if trimmed := strings.TrimSpace(m); trimmed != "" {
				cleaned = append(cleaned, trimmed)
			}
		}
		if len(cleaned) > 0 {
			parts = append(parts, "models="+escapeUriComponent(strings.Join(cleaned, ",")))
		}
	}
	if source != nil && strings.TrimSpace(*source) != "" {
		parts = append(parts, "source="+escapeUriComponent(strings.TrimSpace(*source)))
	}

	return fmt.Sprintf("%s://%s%s?%s", ProviderImportLinkScheme, ProviderImportLinkHost, ProviderImportLinkPath, strings.Join(parts, "&"))
}

func toBase64Url(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

func escapeUriComponent(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func AgentExecutableIsRecognized(definition AgentDefinition, effectiveExecutable string) bool {
	effectiveExecutable = strings.TrimSpace(effectiveExecutable)
	if effectiveExecutable == "" || len(definition.Detect.Executables) == 0 {
		return false
	}

	name := agentExecutableFileName(effectiveExecutable)
	if len(name) == 0 {
		return false
	}

	stem := agentExecutableWithoutKnownExtension(name)
	for _, expected := range definition.Detect.Executables {
		expected = strings.TrimSpace(expected)
		if expected == "" {
			continue
		}
		expectedName := agentExecutableFileName(expected)
		if len(expectedName) == 0 {
			continue
		}
		if strings.EqualFold(name, expectedName) {
			return true
		}
		if strings.EqualFold(stem, agentExecutableWithoutKnownExtension(expectedName)) {
			return true
		}
	}
	return false
}

func agentExecutableWithoutKnownExtension(name string) string {
	dot := strings.LastIndex(name, ".")
	if dot <= 0 {
		return name
	}
	switch strings.ToLower(name[dot+1:]) {
	case "exe", "cmd", "bat", "com", "ps1":
		return name[:dot]
	}
	return name
}

func agentExecutableFileName(path string) string {
	slash := strings.LastIndexAny(path, "/\\")
	if slash >= 0 {
		return path[slash+1:]
	}
	return path
}

func AgentExecutableIsSameExecutable(scannedPath, effectiveExecutable string) bool {
	scannedPath = strings.TrimSpace(scannedPath)
	effectiveExecutable = strings.TrimSpace(effectiveExecutable)
	if scannedPath == "" || effectiveExecutable == "" {
		return false
	}
	if !strings.Contains(effectiveExecutable, "/") && !strings.Contains(effectiveExecutable, "\\") {
		return false
	}

	return agentExecutableCanonicalPath(scannedPath) == agentExecutableCanonicalPath(effectiveExecutable)
}

func agentExecutableCanonicalPath(path string) string {
	full, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}

	resolved, err := filepath.EvalSymlinks(full)
	if err != nil {
		return full
	}

	absResolved, err := filepath.Abs(resolved)
	if err != nil {
		return filepath.Clean(resolved)
	}

	return absResolved
}

func AgentExecutableIsBareName(executable string) bool {
	return executable != "" && !filepath.IsAbs(executable) && !strings.Contains(executable, "\\") && !strings.Contains(executable, "/")
}

func agentExecutableWindowsExtensions(environment map[string]string) []string {
	configured := environment["PATHEXT"]
	if configured == "" {
		configured = os.Getenv("PATHEXT")
	}
	if configured == "" {
		configured = ".COM;.EXE;.BAT;.CMD"
	}

	extensions := slices.DeleteFunc(strings.Split(configured, ";"), func(s string) bool {
		return !strings.HasPrefix(s, ".")
	})
	extensions = slices.Insert(extensions, 0, "")
	return extensions
}

func AgentExecutableResolveLaunchExecutable(executable, workingDirectory string, environment map[string]string) string {
	executable = strings.TrimSpace(executable)
	workingDirectory = strings.TrimSpace(workingDirectory)
	if executable == "" {
		return ""
	}
	if workingDirectory == "" {
		workingDirectory, _ = os.Getwd()
	}

	baseDirectory, err := filepath.Abs(workingDirectory)
	if err != nil {
		return ""
	}

	if filepath.IsAbs(executable) || strings.Contains(executable, "/") || strings.Contains(executable, "\\") {
		if filepath.IsAbs(executable) {
			return agentExecutableExistingCanonicalPath(executable)
		} else {
			return agentExecutableExistingCanonicalPath(filepath.Join(baseDirectory, executable))
		}
	}

	path := environment["PATH"]
	if path == "" {
		path = os.Getenv("PATH")
	}

	if path == "" {
		return ""
	}

	extensions := []string{""}
	if runtime.GOOS == "windows" {
		extensions = agentExecutableWindowsExtensions(environment)
	}
	for _, rawDirectory := range strings.Split(path, string(os.PathSeparator)) {
		directory := strings.Trim(rawDirectory, "\"")
		if len(directory) == 0 {
			directory = baseDirectory
		} else if !filepath.IsAbs(directory) {
			directory = filepath.Join(baseDirectory, directory)
		}

		for _, extension := range extensions {
			candidate := filepath.Join(directory, executable+extension)
			if agentExecutableIsExecutableFile(candidate) {
				return agentExecutableCanonicalPath(candidate)
			}
		}
	}
	return ""
}

func agentExecutableExistingCanonicalPath(path string) string {
	canonical := agentExecutableCanonicalPath(path)
	if fileExists(canonical) {
		return canonical
	}
	return ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

func agentExecutableIsExecutableFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		// 文件不存在、无权限或路径无效
		return false
	}

	if info.IsDir() {
		return false
	}

	if runtime.GOOS == "windows" {
		return true
	}

	const anyExecute = 0o111 // u+x (0o100) | g+x (0o010) | o+x (0o001)
	return (info.Mode().Perm() & anyExecute) != 0
}

type AgentLifecycleEventKind string

const AgentLifecycleEventSessionStarted AgentLifecycleEventKind = "session_started"
const AgentLifecycleEventSessionEnded AgentLifecycleEventKind = "session_ended"
const AgentLifecycleEventTurnStarted AgentLifecycleEventKind = "turn_started"
const AgentLifecycleEventTurnWaiting AgentLifecycleEventKind = "turn_waiting"
const AgentLifecycleEventTurnResumed AgentLifecycleEventKind = "turn_resumed"
const AgentLifecycleEventTurnCompleted AgentLifecycleEventKind = "turn_completed"
const AgentLifecycleEventTurnFailed AgentLifecycleEventKind = "turn_failed"
const AgentLifecycleEventTurnCancelled AgentLifecycleEventKind = "turn_cancelled"

func AgentLifecycleEventKindValid(kind string) bool {
	switch kind {
	case "session_started", "session_ended", "turn_started", "turn_waiting", "turn_resumed", "turn_failed", "turn_cancelled":
		return true
	}
	return false
}

type AgentWaitReason string

const AgentWaitToolApproval AgentWaitReason = "tool_approval"
const AgentWaitPlanApproval AgentWaitReason = "plan_approval"
const AgentWaitUserInput AgentWaitReason = "user_input"
const AgentWaitUrlElicitation AgentWaitReason = "url_elicitation"
const AgentWaitAuthRequired AgentWaitReason = "auth_required"
const AgentWaitUnspecified AgentWaitReason = "unspecified"

func AgentWaitReasonNormalize(reason string) AgentWaitReason {
	switch reason {
	case "tool_approval":
		return AgentWaitToolApproval
	case "plan_approval":
		return AgentWaitPlanApproval
	case "user_input":
		return AgentWaitUserInput
	case "url_elicitation":
		return AgentWaitUrlElicitation
	case "auth_required":
		return AgentWaitAuthRequired
	}
	return AgentWaitUnspecified
}

type AgentLifecycleFailureKind string

const AgentLifecycleFailureAuthRequired AgentLifecycleFailureKind = "auth_required"
const AgentLifecycleFailureTransportLost AgentLifecycleFailureKind = "transport_lost"
const AgentLifecycleFailureAgentError AgentLifecycleFailureKind = "agent_error"
const AgentLifecycleFailureUnknown AgentLifecycleFailureKind = "unknown"

func AgentLifecycleFailureKindNormalize(kind AgentLifecycleFailureKind) AgentLifecycleFailureKind {
	switch kind {
	case "auth_required":
		return AgentLifecycleFailureAuthRequired
	case "transport_lost":
		return AgentLifecycleFailureTransportLost
	case "agent_error":
		return AgentLifecycleFailureAgentError
	}
	return AgentLifecycleFailureUnknown
}

type AgentLifecycleSurface string

const AgentLifecycleGui AgentLifecycleSurface = "gui"
const AgentLifecycleTerminal AgentLifecycleSurface = "terminal"
const AgentLifecycleRemote AgentLifecycleSurface = "remote"

func AgentLifecycleSurfaceNormalize(surface string) AgentLifecycleSurface {
	switch surface {
	case "terminal":
		return AgentLifecycleTerminal
	case "remote":
		return AgentLifecycleRemote
	}
	return AgentLifecycleGui
}

type AgentLifecycleSessionState string

const AgentLifecycleSessionIdle AgentLifecycleSessionState = "idle"
const AgentLifecycleSessionWorking AgentLifecycleSessionState = "working"
const AgentLifecycleSessionWaiting AgentLifecycleSessionState = "waiting"
const AgentLifecycleSessionError AgentLifecycleSessionState = "error"
const AgentLifecycleSessionEnded AgentLifecycleSessionState = "ended"

type AgentLifecycleEventInput struct {
	ProjectId   string
	SessionId   string
	AgentId     string
	Surface     string
	Kind        string
	TurnId      string
	WaitReason  string
	FailureKind string
	OccurredAt  *time.Time
}

type AgentLifecycleEvent struct {
	Sequence      int64
	Cursor        string
	EventId       string
	OccurredAt    time.Time
	ProjectId     string
	SessionId     string
	AgentId       string
	Surface       string
	Kind          string
	TurnId        string
	WaitReason    string
	FailureKind   string
	SchemaVersion int //default: 1
}

type LifecycleSessionSnapshot struct {
	ProjectId  string
	SessionId  string
	AgentId    string
	Surface    string
	State      string
	TurnId     string
	WaitReason string
	UpdatedAt  time.Time
}

type LifecycleEventReadResult struct {
	Events         []AgentLifecycleEvent
	NextCursor     string
	HasMore        bool
	CursorExpired  bool
	OldestCursor   string
	LatestSequence int64
	RetentionDays  int
	Reconciliation []LifecycleSessionSnapshot
}

type ILifecycleEventStore interface {
	GetRetentionDays() int
	GetMaxEvents() int
	Append(input AgentLifecycleEventInput) AgentLifecycleEvent
	//  default: limit 100 ,fromStart false
	Read(cursor string, allowedProjectIds []string, limit int, fromStart bool) LifecycleEventReadResult
	GetTailCursor() string
	PurgeProject(projectId string) int
	Prune() int
}

func CollabAgentAliasesAll() map[string][]string {
	return map[string][]string{
		"claude":           {"claude", "cc", "claude-code", "claudecode", "克劳德"},
		"codex":            {"codex", "codex-cli", "openai"},
		"agy":              {"agy", "antigravity", "antigravity-cli", "反重力", "反重力cli"},
		"gemini":           {"gemini", "gemini-cli"},
		"cursor":           {"cursor", "cursor-agent"},
		"opencode":         {"opencode"},
		"copilot":          {"copilot", "github-copilot"},
		"qwen":             {"qwen", "qwen-code", "通义"},
		"kimi":             {"kimi", "kimi-code"},
		"minimax":          {"minimax", "mcode", "minimax-code"},
		"doubao":           {"doubao", "doubao-cli", "豆包", "豆包cli"},
		"deepseek-harness": {"deepseek-harness", "dsh", "deepseek", "深度求索"},
		"rpi":              {"rpi", "pi-rust", "rust-pi"},
	}
}

func CollabAgentAliasesFor(agentId string) []string {
	return CollabAgentAliasesAll()[agentId]
}
