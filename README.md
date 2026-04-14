# Torch

Torch is a lightweight, self-hosted startpage. Heavily inspired by [Flame](https://github.com/pawelmalak/flame) and [SUI](https://github.com/jeroenpardon/sui), but stripped of many extras. No login, no database, no React. Just a Go binary that reads a config file and serves a start page.

## Features

- **Config-as-code** — everything defined in a single YAML file, version-controllable
- **Single binary** — Go with embedded templates and static assets via `go:embed`
- **8 built-in theme presets** + custom color support
- **Client-side search** — filter apps and bookmarks in real-time
- **Responsive layout** — 1→2→3→4 column grid with mobile breakpoints
- **Iconify icons** — thousands of icons via [Iconify](https://icon-sets.iconify.design/)

## Quick Start

### Binary

```bash
go build -o torch .
./torch -config config.example.yaml
```

Open [http://localhost:5005](http://localhost:5005).

### Docker

```bash
cp config.example.yaml config.yaml
# edit config.yaml to your liking
docker compose up -d
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-config` | `config.yaml` | Path to config file |
| `-port` | `5005` | Server port |

## Configuration

See [`config.example.yaml`](config.example.yaml) for a full annotated example.

### Themes

| Name | Background | Primary | Accent | Vibe |
|------|-----------|---------|--------|------|
| `tron` | `#242B33` | `#EFFBFF` | `#6EE2FF` | Dark cyan (default) |
| `blackboard` | `#1a1a2e` | `#FFFDE7` | `#e0e0e0` | Modernized dark |
| `espresso` | `#1b1b1a` | `#D1B59A` | `#8B6F4E` | Warm dark brown |
| `blues` | `#2B2C56` | `#EFF1FC` | `#6677EB` | Deep blue/lavender |
| `chalk` | `#263238` | `#AABBC3` | `#FF869A` | Slate with pink |
| `lime` | `#263238` | `#C5E1A5` | `#AEEA00` | Dark with neon green |
| `paper` | `#F8F6F1` | `#4C432E` | `#B8860B` | Warm light |
| `gazette` | `#F2F7FF` | `#1a1a1a` | `#4A90D9` | Clean light blue |

Custom colors are also supported — set `background`, `primary`, and `accent` directly under `theme:`.
