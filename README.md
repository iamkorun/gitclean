# gitclean

Interactive TUI for cleaning up stale **local** Git branches. Scan merged (and unmerged) local branches, preview changes, select what to delete, and undo mistakes — all from your terminal.

> **Note:** gitclean only operates on local branches. It never touches remote branches or pushes changes to any remote.

![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/github/license/iamkorun/gitclean)
![Release](https://img.shields.io/github/v/release/iamkorun/gitclean)

<!-- TODO: Add screenshot/demo GIF here -->
<!-- ![demo](docs/demo.gif) -->

## Features

- **3-panel TUI** — branch list, commit detail preview, and file changes side by side
- **Merged & unmerged modes** — toggle with `m` to switch views
- **Stash management** — toggle with `s` to browse and drop stashes
- **Smart protection** — configurable protected branch patterns (exact + glob)
- **Local-only** — works entirely on local branches, never touches remotes
- **Search/filter** — fuzzy filter branches with `/`
- **Dry-run mode** — preview what would be deleted before committing
- **Undo support** — restore deleted branches with `u` or `gitclean undo`
- **Age filtering** — only show branches older than N days
- **Cross-platform** — Windows, macOS, Linux

## Installation

### Homebrew (macOS/Linux)

```sh
brew tap iamkorun/tap
brew install gitclean
```

### Scoop (Windows)

```powershell
scoop bucket add iamkorun https://github.com/iamkorun/scoop-bucket
scoop install gitclean
```

### PowerShell (Windows)

```powershell
irm https://raw.githubusercontent.com/iamkorun/gitclean/main/install.ps1 | iex
```

### Shell (Linux/macOS)

```sh
curl -fsSL https://raw.githubusercontent.com/iamkorun/gitclean/main/install.sh | sh
```

### Go

```sh
go install github.com/iamkorun/gitclean@latest
```

### Manual

Download the binary for your platform from [GitHub Releases](https://github.com/iamkorun/gitclean/releases) and place it in your `PATH`.

## Usage

```sh
# Run in any git repository (default: show merged branches)
gitclean

# Show what would be deleted without doing it
gitclean --dry-run

# Undo the last deletion
gitclean undo

# Show current config and protected branches
gitclean config

# Print version
gitclean version
```

## Keybindings

| Key | Action |
|-----|--------|
| `j` / `k` / `↑` / `↓` | Navigate branches |
| `PgUp` / `PgDn` | Page up / down |
| `g` / `G` | Jump to top / bottom |
| `Space` | Toggle selection |
| `a` | Select all |
| `n` | Deselect all |
| `/` | Search / filter |
| `Esc` | Clear active filter |
| `m` | Toggle merged / unmerged |
| `s` | Toggle stash mode |
| `Tab` | Cycle panel focus |
| `d` | Toggle dry-run preview |
| `Enter` | Delete selected branches |
| `u` | Undo last deletion |
| `?` | Help overlay |
| `q` / `Ctrl+C` | Quit |

## Configuration

gitclean uses a two-level config system:

1. **Global** — `~/.config/gitclean/config.yml` (Linux/macOS) or `%APPDATA%\gitclean\config.yml` (Windows)
2. **Repo-level** — `.gitclean.yml` in the repository root (overrides global)

### Example `.gitclean.yml`

```yaml
protected:
  - main
  - master
  - develop
  - "release/*"
  - "hotfix/*"

settings:
  min_age_days: 0
```

### Options

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `protected` | `[]string` | `[main, master]` | Branch names or glob patterns to never delete |
| `settings.min_age_days` | `int` | `0` | Only show branches older than N days |

Protected branch lists from global and repo configs are merged (union).

## How It Works

1. Detects the default branch (`main`/`master`)
2. Lists **local** branches merged into the default branch
3. Filters out protected branches (exact match + glob patterns)
4. Presents an interactive TUI for selection
5. On confirm, deletes selected branches and saves history
6. Undo restores branches from the history log (`~/.config/gitclean/history.json`)

## License

[MIT](LICENSE)
