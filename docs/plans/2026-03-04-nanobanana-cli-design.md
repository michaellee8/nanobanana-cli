# Nanobanana CLI - Design Document

## Overview

A Go-based CLI tool for generating and manipulating images using Google's Nano Banana models (Gemini image generation). Implements all 8 commands from the reference nanobanana Gemini extension as a standalone CLI tool. Includes a Claude Code skill for AI-assisted usage.

**Go module:** `github.com/michaellee8/nanobanana-cli`

## Project Structure

```
nanobanana-cli/
├── main.go                    # Entry point
├── go.mod
├── go.sum
├── .gitignore
├── cmd/
│   ├── root.go                # Root cobra command, env loading, global flags
│   ├── generate.go            # Text-to-image generation
│   ├── edit.go                # Image editing
│   ├── restore.go             # Image enhancement/restoration
│   ├── icon.go                # Icon generation
│   ├── pattern.go             # Seamless pattern generation
│   ├── story.go               # Visual story sequences
│   ├── diagram.go             # Technical diagram generation
│   └── nanobanana.go          # Natural language router
├── internal/
│   ├── config/
│   │   └── config.go          # API key resolution, .env loading
│   ├── generator/
│   │   └── generator.go       # Core Gemini API interaction
│   ├── fileutil/
│   │   └── fileutil.go        # File I/O, naming, dedup
│   └── preview/
│       └── preview.go         # Cross-platform image preview
├── skill/
│   └── nanobanana-cli.md      # Claude Code skill file
└── docs/
    └── plans/
```

## Configuration

### API Key Resolution (priority order)

1. `NANOBANANA_GEMINI_API_KEY` env var
2. `NANOBANANA_GOOGLE_API_KEY` env var
3. `GEMINI_API_KEY` env var (fallback)
4. `GOOGLE_API_KEY` env var (fallback)
5. `~/.config/nanobanana-cli/.env` file (lowest priority)

The `.env` file uses standard `KEY=VALUE` format and is loaded first, with actual environment variables taking precedence.

### Global Flags

- `--model` / `NANOBANANA_MODEL` — Model override (default: `gemini-2.0-flash-preview-image-generation`)
- `--output-dir` / `-o` — Output directory (default: `./nanobanana-output/`)
- `--preview` — Auto-open generated images

## Commands

### `generate` — Text-to-Image

```
nanobanana-cli generate "prompt" [flags]
```

Flags: `--count` (1-8), `--styles` (comma-separated), `--variations` (comma-separated), `--format` (grid|separate), `--seed` (int), `--preview`

Styles: photorealistic, watercolor, oil-painting, sketch, pixel-art, anime, vintage, modern, abstract, minimalist

Variations: lighting, angle, color-palette, composition, mood, season, time-of-day

### `edit` — Image Editing

```
nanobanana-cli edit <image-path> "instructions" [flags]
```

Flags: `--preview`

### `restore` — Image Enhancement

```
nanobanana-cli restore <image-path> "instructions" [flags]
```

Flags: `--preview`

### `icon` — Icon Generation

```
nanobanana-cli icon "prompt" [flags]
```

Flags: `--sizes` (comma-separated, valid: 16,32,64,128,256,512,1024), `--type` (app-icon|favicon|ui-element), `--style`, `--format` (png|jpeg), `--background`, `--corners`, `--preview`

### `pattern` — Seamless Pattern Generation

```
nanobanana-cli pattern "prompt" [flags]
```

Flags: `--size` (WxH format, e.g. 256x256), `--type` (seamless|texture|wallpaper), `--style`, `--density`, `--colors`, `--repeat` (int), `--preview`

### `story` — Visual Story Sequences

```
nanobanana-cli story "prompt" [flags]
```

Flags: `--steps` (2-8), `--type` (story|process|tutorial|timeline), `--style`, `--layout`, `--transition`, `--format`, `--preview`

### `diagram` — Technical Diagrams

```
nanobanana-cli diagram "prompt" [flags]
```

Flags: `--type` (flowchart|architecture|network|database|wireframe|mindmap|sequence), `--style`, `--layout`, `--complexity`, `--colors`, `--annotations`, `--preview`

### `nanobanana` — Natural Language Router

```
nanobanana-cli nanobanana "free-form text"
```

Routes to the appropriate subcommand by keyword matching.

## Core Generator

```go
type Generator struct {
    client    *genai.Client
    model     string
    outputDir string
}
```

### Image Generation Flow

1. Build enhanced prompt (add style/variation/specialization context)
2. Call Gemini API with `GenerateContent` using the image generation model
3. Extract image data from response (base64 inline data parts)
4. Save to output directory with smart filename (derived from prompt, 32 char max, sanitized)
5. Handle duplicates with counter suffix (image.png, image-2.png, etc.)
6. Optionally preview via platform-appropriate command

### File Search (for edit/restore)

Search order for input files:
1. Exact path (absolute or relative)
2. Current working directory
3. `./images/`
4. `./input/`
5. `./nanobanana-output/`
6. `~/Downloads/`
7. `~/Desktop/`

## Dependencies

- `github.com/spf13/cobra` — CLI framework
- `github.com/joho/godotenv` — .env file loading
- `google.golang.org/genai` — Official Google GenAI Go SDK

## Error Handling

- Missing API key → list all env var options and .env file path
- Auth failure → clear message about checking API key
- API errors → mapped to human-readable messages (rate limit, quota, model unavailable)
- File not found → search multiple locations before failing
- Invalid flags → Cobra validation with helpful messages

## Claude Code Skill

A skill file at `skill/nanobanana-cli.md` teaches Claude Code to:
- Invoke the CLI via Bash tool calls
- Choose the right subcommand for user requests
- Use appropriate flags and styles
- Handle output file references
- Set up API keys

Triggered on image generation/editing requests.
