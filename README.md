# gh-repo-clean

GitHub CLI extension to interactively browse, inspect, and bulk-delete GitHub repositories.

## Features

- Interactive TUI for browsing repositories
- PR summary (open/closed/merged) per repository
- Repository detail view with PR list
- Search and filter (fork, archived, public/private)
- Bulk selection and deletion with confirmation
- Owner/organization support

## Installation

```bash
gh extension install a1yama/gh-repo-clean
```

Requires `delete_repo` scope:

```bash
gh auth refresh -s delete_repo
```

## Usage

```bash
# Interactive mode (default)
gh repo-clean

# Filter options
gh repo-clean --owner myorg
gh repo-clean --fork
gh repo-clean --archived
gh repo-clean --visibility public

# Limit repos fetched
gh repo-clean --limit 500
```

## Keybindings

| Key | Action |
|---|---|
| `j/k` or `↑/↓` | Navigate |
| `space` | Toggle selection |
| `a` | Select/deselect all |
| `enter` | View detail |
| `d` | Delete selected |
| `/` | Search |
| `f` | Cycle filter |
| `q` | Quit |

## License

MIT
