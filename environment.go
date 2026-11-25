package configcore

import (
	"fmt"
	"os"
	"strings"
)

// The environment file holds the non-secret machine settings a program or a service needs (MCP_WORK_ROOT, DATUM_VECTOR_STORE), in the
// config folder, so they do not live in a shell profile that a service started by a service manager never reads.
//
// Format: one NAME=value per line; blank lines and lines starting with # are ignored; an optional "export " prefix is accepted; a
// value may be wrapped in single or double quotes; nothing is expanded. A later line for the same name wins.
//
// A secret never comes from this file: a name that looks like a secret (KEY, TOKEN, SECRET, PASSWORD, CREDENTIAL) is reported and
// ignored. Secrets live in the secrets folder (see the best practice BP-5).

// IsSecretName says whether a variable name looks like it holds a secret.
func IsSecretName(name string) bool {
	u := strings.ToUpper(name)
	for _, w := range []string{"KEY", "TOKEN", "SECRET", "PASSWORD", "PASSWD", "CREDENTIAL"} {
		if strings.Contains(u, w) {
			return true
		}
	}
	return false
}

func validName(n string) bool {
	if n == "" {
		return false
	}
	for i, r := range n {
		letter := (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || r == '_'
		digit := r >= '0' && r <= '9'
		if !letter && !(digit && i > 0) {
			return false
		}
	}
	return true
}

// ParseEnvironment reads the text of an environment file. It returns the settings and one message per line it refused (malformed, or a
// secret-like name); it never returns a secret-like name among the settings.
func ParseEnvironment(text string) (map[string]string, []string) {
	vars := map[string]string{}
	var problems []string
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		name, value, found := strings.Cut(line, "=")
		name = strings.TrimSpace(name)
		if !found || !validName(name) {
			problems = append(problems, fmt.Sprintf("line %d: not NAME=value", i+1))
			continue
		}
		if IsSecretName(name) {
			problems = append(problems, fmt.Sprintf("line %d: %s looks like a secret and is ignored: secrets belong in the secrets folder", i+1, name))
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		vars[name] = value
	}
	return vars, problems
}

// LoadEnvironment reads the environment file. A file that does not exist is an empty set of settings, not an error.
func (p Paths) LoadEnvironment() (map[string]string, []string, error) {
	f, err := p.EnvironmentFile()
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(f)
	if os.IsNotExist(err) {
		return map[string]string{}, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	vars, problems := ParseEnvironment(string(data))
	return vars, problems, nil
}

// Lookup is the value of a setting: the real environment variable first (when it is not empty), then the environment file, else not found.
func (p Paths) Lookup(name string) (string, bool) {
	if v := p.Env.get(name); v != "" {
		return v, true
	}
	if IsSecretName(name) {
		return "", false
	}
	vars, _, err := p.LoadEnvironment()
	if err != nil {
		return "", false
	}
	v, ok := vars[name]
	return v, ok && v != ""
}
