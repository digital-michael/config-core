# config-core

Where a program keeps its files: one folder rule for the Photon Datum family of programs (config, data and state, under one root named for the company), and the reader of the environment file that holds a machine's non-secret settings.

## Purpose

Seven programs each worked out the same folders, slightly differently: the ledger database sat in a folder named for one of three programs that share it, logs went to `/tmp`, and the audit logs were split across two kinds of folder. This module says where each kind of file goes once, in one place, so a program asks instead of building a path. It follows the practices in `llm-agent-framework/governance/best-practices.md` (BP-3 where a program keeps its files, BP-4 configuration, BP-5 secrets).

## Goals

- **One rule, one answer.** Go programs, the editor extension and the shell scripts give the same path for the same machine; a shared test table (`testdata/paths.json`) holds them together.
- **Named for the company, never a product.** The root is `photon-datum`; product names change, the company does not.
- **A product can be split out.** Its `Layout` names its own root and its own environment prefix; nothing else changes.
- **macOS and Linux tested** (Linux in a container). Windows is written from the platform's documented folders and **not verified**.

## Non-goals

- **Creating folders, setting modes, moving files.** The caller does that.
- **Secrets.** The environment file refuses secret-like names. Secrets live in the secrets folder.
- **Product vocabulary** beyond the layout's component names.

## Boundaries

| | |
|---|---|
| **Owns** | the folder rule (`Layout`, `Env`, `Dir`, `Path`), the Photon Datum layout and its component names (`Paths`), the environment-file format (`ParseEnvironment`, `Lookup`), and the one rule for what looks like a credential (`IsSecretName`, `IsSecretValue`, `SecretReason`; shared table `testdata/secret-names.json`) |
| **Depends on** | the standard library only |
| **Used by** | `mcp-common`, `ledger-core`, `mcp-local`, `mcp-agent`, `mcp-admin` and, through them, `ledger-server` |

## Layout

| Kind | Folder (macOS and Linux) | Holds |
|---|---|---|
| config | `~/.config/photon-datum/` | `models.json`, `agents/`, `gateway/`, `environment`, `features.json` |
| data | `~/.local/share/photon-datum/` | `ledger/`, `memory/`, `secrets/`, `profiles/`, `index/`, `audit/`, `mcp/<server>/` |
| state | `~/.local/state/photon-datum/` | `logs/`, `chat/`, `workspaces.json`, `mcp/<server>/`, `longrun-mode.state` |

Override order, first match wins: `DATUM_CONFIG_DIR` / `DATUM_DATA_DIR` / `DATUM_STATE_DIR` (the folder itself), then `XDG_CONFIG_HOME` / `XDG_DATA_HOME` / `XDG_STATE_HOME`, then the default. Windows: `%APPDATA%\photon-datum`, `%LOCALAPPDATA%\photon-datum`, `%LOCALAPPDATA%\photon-datum\state`.

| File | What it is |
|---|---|
| `configcore.go` | `Kind`, `Layout`, `Env`, `Dir`, `Path` |
| `photondatum.go` | the Photon Datum layout: one method per file or folder |
| `environment.go` | the environment file: parse, load, look up |
| `testdata/paths.json` | the shared test table |

## Build and test

```
make test         go vet and go test on this machine
make test-linux   the same on real Linux in a container (podman)
```

## Related

`mcp-common` (imports it), `ledger-core` (imports it), `datum-core/docs/configuration.md` (the layout and the reasons), `llm-agent-framework/governance/best-practices.md` BP-3 to BP-8.
