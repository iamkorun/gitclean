# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [0.1.1] - 2026-02-12

### Added

- 3-panel TUI with branch list, commit detail preview, and file changes
- Merged and unmerged branch modes (toggle with `m`)
- Stash management mode (toggle with `s`)
- Search/filter branches with `/` and clear filter with `Esc`
- Filter indicator showing active filter state
- Configurable protected branch patterns (exact match and glob)
- Dry-run mode to preview deletions before committing
- Undo support to restore deleted branches
- Age-based branch filtering (`min_age_days`)
- Two-level config system (global + repo-level `.gitclean.yml`)
- Cross-platform support (Windows, macOS, Linux)
- Installation via Homebrew, Scoop, shell script, and Go install

[0.1.1]: https://github.com/iamkorun/gitclean/releases/tag/v0.1.1
