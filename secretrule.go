package configcore

import (
	"regexp"
	"strings"
)

// The rule for what looks like a credential, in one place. A setting file (the environment file) never holds a credential, so a name or a
// value that looks like one is refused there. The rule fails closed: it is a list of signs, and a plain word that happens to contain one
// (KEYBOARD_LAYOUT) is refused too, because a refused setting is moved to the secrets folder in one step and a leaked one is not undone.
//
// A TypeScript port of the same rule can run the same table, testdata/secret-names.json, kept as an identical copy by a check script in
// the consuming project, so a name is a credential in the Go code and in the port alike.

// secretSubstrings are the words that make a name a credential wherever they appear in it (upper case).
var secretSubstrings = []string{"KEY", "TOKEN", "SECRET", "PASSWORD", "PASSWD", "CREDENTIAL", "AUTHORIZATION", "COOKIE"}

// secretSegments are the short words that count only as a whole part of a name, split at _ - and . (upper case), because inside a
// longer word they are ordinary (COMPASS, AUTHOR).
var secretSegments = []string{"AUTH", "PASS", "PWD"}

// tokenShape matches the start of a value that is a known credential: a few provider token prefixes, a JSON web token, a private key
// header. Few on purpose: a guess at "random-looking" flags every hash and path.
var tokenShape = regexp.MustCompile(`^(sk-[A-Za-z0-9_-]{16,}|gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|xox[abprs]-[A-Za-z0-9-]{10,}|AKIA[0-9A-Z]{16}|AIza[0-9A-Za-z_-]{30,}|eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{5,}|-----BEGIN [A-Z ]*PRIVATE KEY-----)`)

// IsSecretName says whether a variable name looks like it holds a secret.
func IsSecretName(name string) bool {
	u := strings.ToUpper(name)
	for _, w := range secretSubstrings {
		if strings.Contains(u, w) {
			return true
		}
	}
	for _, seg := range strings.FieldsFunc(u, func(r rune) bool { return r == '_' || r == '-' || r == '.' }) {
		for _, w := range secretSegments {
			if seg == w {
				return true
			}
		}
	}
	return false
}

// IsSecretValue says whether a value has the shape of a known credential.
func IsSecretValue(value string) bool {
	return tokenShape.MatchString(strings.TrimSpace(value))
}

// SecretReason says why a setting looks like a credential: "shape" (the value), "name" (the name), or "" when it does not. The shape is
// checked first, so a token under an innocent name is still caught. The reason never contains the value.
func SecretReason(name, value string) string {
	switch {
	case IsSecretValue(value):
		return "shape"
	case IsSecretName(name):
		return "name"
	}
	return ""
}
