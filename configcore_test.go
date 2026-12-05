package configcore

import (
	"encoding/json"
	"os"
	"testing"
)

type fixtureCase struct {
	Name   string            `json:"name"`
	GOOS   string            `json:"goos"`
	Home   string            `json:"home"`
	Env    map[string]string `json:"env"`
	Layout struct {
		Root      string `json:"root"`
		EnvPrefix string `json:"env_prefix"`
	} `json:"layout"`
	Kind  string   `json:"kind"`
	Parts []string `json:"parts"`
	Want  string   `json:"want"`
}

func loadFixture(t *testing.T) []fixtureCase {
	t.Helper()
	data, err := os.ReadFile("testdata/paths.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Cases []fixtureCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) < 30 {
		t.Fatalf("the shared table has only %d cases", len(f.Cases))
	}
	return f.Cases
}

func envOf(goos, home string, vars map[string]string) Env {
	return Env{GOOS: goos, Home: home, Getenv: func(k string) string { return vars[k] }}
}

// The shared table: macOS and Linux cases run for real here, and the Windows ones against a fake environment.
func TestSharedTable(t *testing.T) {
	for _, c := range loadFixture(t) {
		l := Layout{Root: c.Layout.Root, EnvPrefix: c.Layout.EnvPrefix}
		got, err := l.Path(envOf(c.GOOS, c.Home, c.Env), Kind(c.Kind), c.Parts...)
		if err != nil || got != c.Want {
			t.Errorf("%s: got %q, %v; want %q", c.Name, got, err, c.Want)
		}
	}
}

func TestNoHomeIsAnErrorNotARelativePath(t *testing.T) {
	if _, err := PhotonDatum.Dir(envOf("linux", "", nil), Config); err == nil {
		t.Error("no home and no override must be an error")
	}
	if got, err := PhotonDatum.Dir(envOf("linux", "", map[string]string{"DATUM_CONFIG_DIR": "/c"}), Config); err != nil || got != "/c" {
		t.Errorf("an override needs no home: %q, %v", got, err)
	}
	if _, err := PhotonDatum.Dir(envOf("linux", "/h", nil), "bogus"); err == nil {
		t.Error("an unknown kind must be an error")
	}
}

// The Photon Datum layout, name by name: this is the table in docs/configuration.md and in the best practice BP-3.
func TestPhotonDatumLayout(t *testing.T) {
	p := Paths{Layout: PhotonDatum, Env: envOf("linux", "/h", nil)}
	cfg, data, state := "/h/.config/photon-datum", "/h/.local/share/photon-datum", "/h/.local/state/photon-datum"
	cases := []struct {
		name string
		got  func() (string, error)
		want string
	}{
		{"models file", p.ModelsFile, cfg + "/models.json"},
		{"agents", p.AgentsDir, cfg + "/agents"},
		{"gateway dir", p.GatewayDir, cfg + "/gateway"},
		{"gateway config", p.GatewayConfig, cfg + "/gateway/litellm.yaml"},
		{"environment file", p.EnvironmentFile, cfg + "/environment"},
		{"features file", p.FeaturesFile, cfg + "/features.json"},
		{"ledger dir", p.LedgerDir, data + "/ledger"},
		{"ledger db", p.LedgerDB, data + "/ledger/ledger.db"},
		{"ledger backups", p.LedgerBackups, data + "/ledger/backups"},
		{"memory", p.MemoryDir, data + "/memory"},
		{"secrets", p.SecretsDir, data + "/secrets"},
		{"gateway key", p.GatewayKeyFile, data + "/secrets/gateway-key"},
		{"admin token", p.AdminTokenFile, data + "/secrets/model-admin-token"},
		{"profiles", p.ProfilesDir, data + "/profiles"},
		{"index qdrant", func() (string, error) { return p.IndexDir("qdrant") }, data + "/index/qdrant"},
		{"audit admin", func() (string, error) { return p.AuditFile("admin") }, data + "/audit/admin.jsonl"},
		{"mcp local data", func() (string, error) { return p.MCPDataDir("local") }, data + "/mcp/local"},
		{"logs", p.LogsDir, state + "/logs"},
		{"log file", func() (string, error) { return p.LogFile("litellm") }, state + "/logs/litellm.log"},
		{"chat log", func() (string, error) { return p.ChatLog("turns") }, state + "/chat/turns.jsonl"},
		{"workspaces", p.WorkspacesFile, state + "/workspaces.json"},
		{"longrun", p.LongrunStateFile, state + "/longrun-mode.state"},
		{"mcp agent state", func() (string, error) { return p.MCPStateDir("agent") }, state + "/mcp/agent"},
	}
	for _, c := range cases {
		if got, err := c.got(); err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}

// Product name never appears in a path: the roots are the company's.
func TestNoProductNameInTheLayout(t *testing.T) {
	if PhotonDatum.Root != "photon-datum" || PhotonDatum.EnvPrefix != "DATUM_" {
		t.Errorf("layout changed: %+v", PhotonDatum)
	}
}

func TestCurrent_thisMachine(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home folder here")
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("DATUM_CONFIG_DIR", "")
	got, err := Default().ConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if Current().GOOS != "windows" && got != home+"/.config/photon-datum" {
		t.Errorf("ConfigDir() = %q", got)
	}
}
