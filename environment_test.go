package configcore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseEnvironment(t *testing.T) {
	vars, problems := ParseEnvironment("# a comment\n\nMCP_WORK_ROOT=/work\nexport DATUM_VECTOR_STORE=\"qdrant\"\nQUOTED='a b'\nLATER=1\nLATER=2\r\nBAD LINE\n1BAD=x\nLITELLM_MASTER_KEY=sk-nope\nAPI_TOKEN=x\n")
	want := map[string]string{"MCP_WORK_ROOT": "/work", "DATUM_VECTOR_STORE": "qdrant", "QUOTED": "a b", "LATER": "2"}
	if len(vars) != len(want) {
		t.Errorf("vars = %v", vars)
	}
	for k, v := range want {
		if vars[k] != v {
			t.Errorf("%s = %q, want %q", k, vars[k], v)
		}
	}
	if len(problems) != 4 {
		t.Errorf("problems = %v", problems)
	}
	if _, ok := vars["LITELLM_MASTER_KEY"]; ok {
		t.Error("a secret-like name must never be loaded from the file")
	}
}

func TestLookupOrder(t *testing.T) {
	dir := t.TempDir()
	vars := map[string]string{"DATUM_CONFIG_DIR": dir, "FROM_ENV": "real"}
	p := Paths{Layout: PhotonDatum, Env: envOf("linux", "/h", vars)}
	if err := os.WriteFile(filepath.Join(dir, "environment"), []byte("FROM_ENV=file\nFROM_FILE=file\nMY_API_KEY=x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if v, ok := p.Lookup("FROM_ENV"); !ok || v != "real" {
		t.Errorf("the real variable must win: %q %v", v, ok)
	}
	if v, ok := p.Lookup("FROM_FILE"); !ok || v != "file" {
		t.Errorf("the file is the second source: %q %v", v, ok)
	}
	if _, ok := p.Lookup("MISSING"); ok {
		t.Error("a missing name is not found")
	}
	if _, ok := p.Lookup("MY_API_KEY"); ok {
		t.Error("a secret-like name is never read from the file")
	}
}

func TestMissingFileIsEmpty(t *testing.T) {
	p := Paths{Layout: PhotonDatum, Env: envOf("linux", "/h", map[string]string{"DATUM_CONFIG_DIR": t.TempDir()})}
	vars, problems, err := p.LoadEnvironment()
	if err != nil || len(vars) != 0 || len(problems) != 0 {
		t.Errorf("%v %v %v", vars, problems, err)
	}
}

func TestIsSecretName(t *testing.T) {
	for _, n := range []string{"LITELLM_MASTER_KEY", "api_key", "GITHUB_TOKEN", "DB_PASSWORD", "CLIENT_SECRET", "AWS_CREDENTIALS"} {
		if !IsSecretName(n) {
			t.Errorf("%s should look like a secret", n)
		}
	}
	for _, n := range []string{"MCP_WORK_ROOT", "DATUM_VECTOR_STORE", "OLLAMA_HOST"} {
		if IsSecretName(n) {
			t.Errorf("%s should not", n)
		}
	}
}
