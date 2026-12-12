package core

import "time"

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
