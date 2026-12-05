// Package configcore says where a program keeps its files: one folder rule for a whole family of programs, so a path is not worked
// out again (and slightly differently) in every server, tool and script.
//
// Every file is one of three kinds (config, data, state) and lives under one root folder named for the company, in the base folder
// for its kind: ~/.config/photon-datum, ~/.local/share/photon-datum, ~/.local/state/photon-datum on macOS and Linux (XDG, honouring
// XDG_CONFIG_HOME, XDG_DATA_HOME and XDG_STATE_HOME), and the matching folders under %APPDATA% and %LOCALAPPDATA% on Windows. A
// component is a folder or file below the root, named for what it does and never for a product or brand. A variable of the form
// <prefix>CONFIG_DIR, <prefix>DATA_DIR or <prefix>STATE_DIR names the root folder itself and wins.
//
// The package also reads the environment file (non-secret machine settings in the config folder), so a service started by a service
// manager does not depend on a shell profile.
//
// # Goals
//
//   - One rule, one answer: every Go program, the editor extension and the shell scripts give the same path for the same machine, held
//     together by one shared test table (testdata/paths.json).
//   - A product can be split out: its Layout names its own root, and no program outside it changes.
//   - macOS and Linux tested; Windows written from the documented folders and said to be unverified.
//
// # Non-goals
//
//   - Creating folders, setting modes or moving files: callers do that (a migration moves, a program creates what it writes).
//   - Secrets. The environment file refuses secret-like names and values; secrets live in the secrets folder.
//   - Product vocabulary beyond the layout's component names.
//
// # Boundaries
//
// Owns: the folder rule, the Photon Datum layout and its component names, the environment-file format, and the one rule for what looks like
// a credential (a name or a value), shared with the editor extension through testdata/secret-names.json.
// Depends on: the standard library only.
// Used by: mcp-common, ledger-core, mcp-local, mcp-agent, mcp-admin and, through them, ledger-server.
package configcore
