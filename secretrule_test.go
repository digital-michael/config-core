package configcore

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type secretTable struct {
	Names []struct {
		Name   string `json:"name"`
		Secret bool   `json:"secret"`
	} `json:"names"`
	Values []struct {
		Value  string `json:"value"`
		Secret bool   `json:"secret"`
	} `json:"values"`
	Reasons []struct {
		Name   string `json:"name"`
		Value  string `json:"value"`
		Reason string `json:"reason"`
	} `json:"reasons"`
}

func loadSecretTable(t *testing.T) secretTable {
	t.Helper()
	data, err := os.ReadFile("testdata/secret-names.json")
	if err != nil {
		t.Fatal(err)
	}
	var tab secretTable
	if err := json.Unmarshal(data, &tab); err != nil {
		t.Fatal(err)
	}
	if len(tab.Names) < 20 || len(tab.Values) < 12 || len(tab.Reasons) < 4 {
		t.Fatalf("the table is smaller than expected: %d names, %d values, %d reasons", len(tab.Names), len(tab.Values), len(tab.Reasons))
	}
	return tab
}

// The shared table: the editor extension runs the same cases, so a name is a credential in both or in neither.
func TestSecretRuleSharedTable(t *testing.T) {
	tab := loadSecretTable(t)
	for _, c := range tab.Names {
		if got := IsSecretName(c.Name); got != c.Secret {
			t.Errorf("IsSecretName(%q) = %v, want %v", c.Name, got, c.Secret)
		}
	}
	for _, c := range tab.Values {
		if got := IsSecretValue(c.Value); got != c.Secret {
			t.Errorf("IsSecretValue(%q) = %v, want %v", c.Value, got, c.Secret)
		}
	}
	for _, c := range tab.Reasons {
		if got := SecretReason(c.Name, c.Value); got != c.Reason {
			t.Errorf("SecretReason(%q, %q) = %q, want %q", c.Name, c.Value, got, c.Reason)
		}
	}
}

// The environment file refuses what the rule refuses, by name or by value, and the message never carries the value.
func TestParseEnvironmentRefusesByNameAndByShape(t *testing.T) {
	token := "ghp_ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	vars, problems := ParseEnvironment("MCP_WORK_ROOT=/work\nKEYBOARD_LAYOUT=dvorak\nINNOCENT=" + token + "\nDATUM_AUTH_MODE=none\nAUTHOR=me\n")
	if len(vars) != 2 || vars["MCP_WORK_ROOT"] != "/work" || vars["AUTHOR"] != "me" {
		t.Errorf("vars = %v, want MCP_WORK_ROOT and AUTHOR only", vars)
	}
	if len(problems) != 3 {
		t.Fatalf("problems = %v, want 3", problems)
	}
	for _, p := range problems {
		if strings.Contains(p, token) || strings.Contains(p, "dvorak") {
			t.Errorf("a message carries a value: %q", p)
		}
	}
	if !strings.Contains(problems[1], "INNOCENT") || !strings.Contains(problems[1], "its shape") {
		t.Errorf("the token under an innocent name should be refused for its shape: %q", problems[1])
	}
}
