# nanobanana-cli

A Go CLI tool for generating and manipulating images using Google's Gemini Nano Banana models. Includes a Claude Code skill for AI-assisted image generation.

## Install

Requires Go 1.21+.

```bash
go install github.com/michaellee8/nanobanana-cli@latest
```

## Setup

Get an API key from [Google AI Studio](https://aistudio.google.com/apikey), then set it:

```bash
export NANOBANANA_GEMINI_API_KEY="your-key-here"
```

Or store it in a config file:

```bash
mkdir -p ~/.config/nanobanana-cli
echo 'NANOBANANA_GEMINI_API_KEY=your-key-here' > ~/.config/nanobanana-cli/.env
```

Supported env vars (checked in order): `NANOBANANA_GEMINI_API_KEY`, `NANOBANANA_GOOGLE_API_KEY`, `GEMINI_API_KEY`, `GOOGLE_API_KEY`.

## Usage

```bash
# Generate images
nanobanana-cli generate "a sunset over mountains"
nanobanana-cli generate "a cute robot" --count=3 --styles=watercolor,photorealistic

# Edit existing images
nanobanana-cli edit photo.png "make the sky more dramatic"

# Restore/enhance images
nanobanana-cli restore old-photo.png "enhance quality and fix colors"

# Generate icons
nanobanana-cli icon "a rocket ship" --sizes=64,256,512 --type=app-icon

# Generate seamless patterns
nanobanana-cli pattern "geometric shapes" --type=seamless --size=512x512

# Generate visual story sequences
nanobanana-cli story "a day in the life of a cat" --steps=4

# Generate technical diagrams
nanobanana-cli diagram "user authentication flow" --type=flowchart

# Natural language routing
nanobanana-cli nanobanana "create a pixel art icon of a star"
```

## Commands

| Command | Description |
|---------|-------------|
| `generate` | Text-to-image generation with styles, variations, seed, count (1-8) |
| `edit` | Edit existing images with natural language instructions |
| `restore` | Enhance and restore existing images |
| `icon` | Generate app icons, favicons, UI elements at specific sizes |
| `pattern` | Generate seamless patterns and textures |
| `story` | Generate visual story sequences (2-8 steps) |
| `diagram` | Generate technical diagrams and flowcharts |
| `nanobanana` | Natural language interface that routes to the best command |

## Global Flags

| Flag | Description |
|------|-------------|
| `--model` | Override Gemini model (default: `gemini-3.1-flash-image-preview`) |
| `-o`, `--output-dir` | Output directory (default: `./nanobanana-output/`) |

## Claude Code Skill

Install the skill to let Claude Code generate images for you:

```bash
mkdir -p .claude/skills && cp skill/nanobanana-cli.md .claude/skills/nanobanana-cli.md
```

Or install with curl:

```bash
mkdir -p .claude/skills && curl -fsSL https://raw.githubusercontent.com/michaellee8/nanobanana-cli/main/skill/nanobanana-cli.md -o .claude/skills/nanobanana-cli.md
```

After installing, ask Claude Code things like:

- "Generate an image of a robotic cat"
- "Create app icons for my project"
- "Make a flowchart of the authentication system"
- "Edit this screenshot to remove the background"

## What's Included

- `cmd/` — Cobra CLI commands for all 8 operations
- `internal/config/` — API key resolution from env vars and `~/.config/nanobanana-cli/.env`
- `internal/generator/` — Core Gemini API wrapper using `google.golang.org/genai`
- `internal/fileutil/` — Smart file naming, deduplication, multi-location image search
- `internal/preview/` — Cross-platform image preview (xdg-open/open/start)
- `skill/nanobanana-cli.md` — Claude Code skill for AI-assisted usage

## License

MIT
