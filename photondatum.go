package configcore

// PhotonDatum is the layout of the Photon Datum platform: the company is the root, never a product or platform name.
//
//	config  ~/.config/photon-datum/       models.json, agents/, gateway/, environment, features.json
//	data    ~/.local/share/photon-datum/  ledger/, memory/, secrets/, profiles/, index/, audit/, mcp/<server>/
//	state   ~/.local/state/photon-datum/  logs/, chat/, workspaces.json, mcp/<server>/, longrun-mode.state
var PhotonDatum = Layout{Root: "photon-datum", EnvPrefix: "DATUM_"}

// Names of the components (folders and files) of the Photon Datum layout, so no program spells one by hand.
const (
	ModelsFileName     = "models.json"
	AgentsName         = "agents"
	GatewayName        = "gateway"
	EnvironmentName    = "environment"
	FeaturesFileName   = "features.json"
	LedgerName         = "ledger"
	LedgerFileName     = "ledger.db"
	LedgerBackupsName  = "backups"
	MemoryName         = "memory"
	SecretsName        = "secrets"
	GatewayKeyName     = "gateway-key"
	AdminTokenName     = "model-admin-token"
	ProfilesName       = "profiles"
	IndexName          = "index"
	AuditName          = "audit"
	LogsName           = "logs"
	ChatName           = "chat"
	WorkspacesFileName = "workspaces.json"
	LongrunStateName   = "longrun-mode.state"
	MCPName            = "mcp"
)

// Paths binds a Layout to an Env and names every file and folder of the Photon Datum layout. Each method returns a path without
// creating it; an environment variable that names one file or folder directly (DATUM_MODELS_FILE, LEDGER_DB_PATH, ...) is the
// caller's business and wins before these are asked.
type Paths struct {
	Layout Layout
	Env    Env
}

// Default is the Photon Datum layout in this process's environment.
func Default() Paths { return Paths{Layout: PhotonDatum, Env: Current()} }

func (p Paths) at(k Kind, parts ...string) (string, error) { return p.Layout.Path(p.Env, k, parts...) }

// ConfigDir, DataDir and StateDir are the three Root folders.
func (p Paths) ConfigDir() (string, error) { return p.at(Config) }
func (p Paths) DataDir() (string, error)   { return p.at(Data) }
func (p Paths) StateDir() (string, error)  { return p.at(State) }

// ---- config

func (p Paths) ModelsFile() (string, error)      { return p.at(Config, ModelsFileName) }
func (p Paths) AgentsDir() (string, error)       { return p.at(Config, AgentsName) }
func (p Paths) GatewayDir() (string, error)      { return p.at(Config, GatewayName) }
func (p Paths) GatewayConfig() (string, error)   { return p.at(Config, GatewayName, "litellm.yaml") }
func (p Paths) EnvironmentFile() (string, error) { return p.at(Config, EnvironmentName) }

// FeaturesFile is the feature policy: which features the user has switched on or off. The user changes it, never a model, so the
// file tools refuse to write it; a program reads it and never creates it.
func (p Paths) FeaturesFile() (string, error) { return p.at(Config, FeaturesFileName) }

// ---- data

// LedgerDir holds the ledger database and its backups. The ledger is a first-class store used by several programs, so it is a
// component of its own and not under mcp/. If it is split out as a product, its own Layout replaces this one and nothing else changes.
func (p Paths) LedgerDir() (string, error)     { return p.at(Data, LedgerName) }
func (p Paths) LedgerDB() (string, error)      { return p.at(Data, LedgerName, LedgerFileName) }
func (p Paths) LedgerBackups() (string, error) { return p.at(Data, LedgerName, LedgerBackupsName) }

// MemoryDir holds the conversation history.
func (p Paths) MemoryDir() (string, error) { return p.at(Data, MemoryName) }

func (p Paths) SecretsDir() (string, error)     { return p.at(Data, SecretsName) }
func (p Paths) GatewayKeyFile() (string, error) { return p.at(Data, SecretsName, GatewayKeyName) }
func (p Paths) AdminTokenFile() (string, error) { return p.at(Data, SecretsName, AdminTokenName) }
func (p Paths) ProfilesDir() (string, error)    { return p.at(Data, ProfilesName) }

// IndexDir is where a search engine keeps its data (qdrant, chroma), named by function so the engine can change.
func (p Paths) IndexDir(engine string) (string, error) { return p.at(Data, IndexName, engine) }

// AuditFile is an audit log: it cannot be recreated, so it is data. name is "admin", "ide", ...
func (p Paths) AuditFile(name string) (string, error) { return p.at(Data, AuditName, name+".jsonl") }

// MCPDataDir holds what one MCP server keeps for itself (repo-tools, caches), under the server's full name: "local", "agent", "admin".
func (p Paths) MCPDataDir(server string) (string, error) { return p.at(Data, MCPName, server) }

// ---- state

func (p Paths) LogsDir() (string, error)                  { return p.at(State, LogsName) }
func (p Paths) LogFile(service string) (string, error)    { return p.at(State, LogsName, service+".log") }
func (p Paths) ChatStateDir() (string, error)             { return p.at(State, ChatName) }
func (p Paths) ChatLog(name string) (string, error)       { return p.at(State, ChatName, name+".jsonl") }
func (p Paths) WorkspacesFile() (string, error)           { return p.at(State, WorkspacesFileName) }
func (p Paths) LongrunStateFile() (string, error)         { return p.at(State, LongrunStateName) }
func (p Paths) MCPStateDir(server string) (string, error) { return p.at(State, MCPName, server) }
