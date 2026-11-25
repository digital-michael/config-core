package configcore

import (
	"errors"
	"os"
	"path"
	"runtime"
	"strings"
)

// Kind is one of the three folders a program keeps files in.
type Kind string

const (
	// Config is what a person chose and can edit: aliases, definitions, the machine's routes, non-secret machine settings.
	Config Kind = "config"
	// Data is what the user would miss if it were deleted and the program restarted: databases, history, secrets, audit logs.
	Data Kind = "data"
	// State is what the program can recreate: logs, job folders, caches, the list of open workspaces.
	State Kind = "state"
)

// Layout names the folder a program family keeps its files under, and the environment variables that override it.
type Layout struct {
	// Root is the folder name under each base folder: the company ("photon-datum"), or, for a product that has been split
	// out, the product's own name. It never holds a product or brand name that can change.
	Root string
	// EnvPrefix starts the three variables that name a folder directly: <EnvPrefix>CONFIG_DIR, <EnvPrefix>DATA_DIR and
	// <EnvPrefix>STATE_DIR. The folder they name is the Root folder itself.
	EnvPrefix string
}

// Env is the world the rule reads, so a test can describe any machine.
type Env struct {
	GOOS   string              // "darwin", "linux", "windows"
	Home   string              // the user's home folder
	Getenv func(string) string // environment lookup
}

// Current is this process's environment. A missing home folder is reported when a path needs it, not here.
func Current() Env {
	home, _ := os.UserHomeDir()
	return Env{GOOS: runtime.GOOS, Home: home, Getenv: os.Getenv}
}

var errNoHome = errors.New("configcore: no home folder: set the variable that names the folder (for example DATUM_CONFIG_DIR)")

func (e Env) get(name string) string {
	if e.Getenv == nil {
		return ""
	}
	return e.Getenv(name)
}

func (e Env) windows() bool { return e.GOOS == "windows" }

// join joins parts with the separator of the platform the Env describes, not the one the process runs on, so the rule gives the
// same answer in a test on any machine.
func (e Env) join(parts ...string) string {
	if e.windows() {
		return strings.Join(parts, `\`)
	}
	return path.Join(parts...)
}

func kindVariable(k Kind) (suffix, xdg, below string, ok bool) {
	switch k {
	case Config:
		return "CONFIG_DIR", "XDG_CONFIG_HOME", ".config", true
	case Data:
		return "DATA_DIR", "XDG_DATA_HOME", ".local/share", true
	case State:
		return "STATE_DIR", "XDG_STATE_HOME", ".local/state", true
	}
	return "", "", "", false
}

// Dir is the Root folder for a kind of file in this environment. It does not create it. First match wins:
//
//  1. <EnvPrefix>CONFIG_DIR, <EnvPrefix>DATA_DIR or <EnvPrefix>STATE_DIR: the folder itself
//  2. macOS and Linux: $XDG_CONFIG_HOME/<Root>, $XDG_DATA_HOME/<Root>, $XDG_STATE_HOME/<Root>
//  3. macOS and Linux: ~/.config/<Root>, ~/.local/share/<Root>, ~/.local/state/<Root>
//     Windows: %APPDATA%\<Root>, %LOCALAPPDATA%\<Root>, %LOCALAPPDATA%\<Root>\state
//
// macOS follows the XDG layout, as the platform always has (it does not use ~/Library/Application Support). Windows is written
// from the platform's documented folders and has not been verified on a Windows machine.
func (l Layout) Dir(e Env, k Kind) (string, error) {
	suffix, xdg, below, ok := kindVariable(k)
	if !ok {
		return "", errors.New("configcore: unknown kind " + string(k))
	}
	if d := e.get(l.EnvPrefix + suffix); d != "" {
		return d, nil
	}
	if e.windows() {
		return l.windowsDir(e, k)
	}
	if x := e.get(xdg); x != "" {
		return e.join(x, l.Root), nil
	}
	if e.Home == "" {
		return "", errNoHome
	}
	return e.join(e.Home, below, l.Root), nil
}

func (l Layout) windowsDir(e Env, k Kind) (string, error) {
	app, local := e.get("APPDATA"), e.get("LOCALAPPDATA")
	if app == "" && e.Home != "" {
		app = e.join(e.Home, "AppData", "Roaming")
	}
	if local == "" && e.Home != "" {
		local = e.join(e.Home, "AppData", "Local")
	}
	switch k {
	case Config:
		if app != "" {
			return e.join(app, l.Root), nil
		}
	case Data:
		if local != "" {
			return e.join(local, l.Root), nil
		}
	case State:
		if local != "" {
			return e.join(local, l.Root, "state"), nil
		}
	}
	return "", errNoHome
}

// Path is Dir with more parts below it.
func (l Layout) Path(e Env, k Kind, parts ...string) (string, error) {
	d, err := l.Dir(e, k)
	if err != nil {
		return "", err
	}
	if len(parts) == 0 {
		return d, nil
	}
	return e.join(append([]string{d}, parts...)...), nil
}
