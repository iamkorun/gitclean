# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

**gitclean** — an interactive TUI-based Git branch cleaner written in Go. It scans for merged branches, presents them in an interactive terminal UI (gocui), and lets users select and delete stale branches with undo support.

## Build & Development Commands

```bash
make build        # Compile binary with version/commit ldflags
make run          # Build and execute
make test         # Run tests with race detection: go test -race ./...
make lint         # go vet + golangci-lint
make install      # Install to $GOPATH/bin
make release      # goreleaser multi-platform release
```

Run a single test: `go test -race -run TestName ./internal/git/`

## Architecture

### Command Flow

`main.go` → `cmd.Execute()` → Cobra root command (default action = `clean`)

### Package Layout

- **`cmd/`** — Cobra CLI commands: `clean` (default/main), `undo`, `version`, `config`, `completion`
- **`internal/git/`** — Git subprocess wrapper (`Runner`), branch listing/deletion/restoration, git binary detection
- **`internal/config/`** — Two-level config system (global `~/.config/gitclean/config.yml` + repo `.gitclean.yml`), Viper-based, cross-platform paths (Windows `%APPDATA%`, macOS `~/Library/Application Support`, Linux `$XDG_CONFIG_HOME`)
- **`internal/history/`** — Deletion history stored as JSON at `~/.config/gitclean/history.json` (last 50 records), enables `undo` command
- **`internal/tui/`** — gocui-based terminal UI with 60/40 split layout (branch list | preview), centralized `AppState`, Dracula-inspired theme, platform-specific terminal handling (`terminal_windows.go` / `terminal_other.go`)
- **`internal/license/`** — Pro feature gating (stub)

### Key Patterns

- Git operations are subprocess-based (`exec.Command`), not via a Go git library
- Branch filtering pipeline: list merged → exclude protected (exact + glob) → apply age filter → enrich with metadata
- TUI state is centralized in `AppState` struct; per-view render functions update views
- Config merging: repo-level overrides global; protected branch lists are merged
- Error wrapping with `fmt.Errorf(...%w...)`

### Dependencies

- **gocui** (awesome-gocui/gocui) — Terminal UI framework
- **cobra** — CLI command structure
- **viper** — Configuration loading/merging
