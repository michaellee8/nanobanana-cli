---
name: nanobanana
description: Use when the user asks to generate, create, edit, restore, or manipulate images. Covers text-to-image generation, image editing, icon creation, pattern generation, story sequences, and diagram creation using Google's Gemini Nano Banana models.
---

# Nanobanana CLI - Image Generation Tool

You have access to `nanobanana-cli`, a command-line tool for generating and manipulating images using Google's Gemini image generation models.

## Setup

The tool requires a Google/Gemini API key. Set it via environment variable:
```bash
export NANOBANANA_GEMINI_API_KEY="your-key"
```
Or store in `~/.config/nanobanana-cli/.env`:
```
NANOBANANA_GEMINI_API_KEY=your-key
```

## Commands

### Generate Images
```bash
nanobanana-cli generate "a sunset over mountains"
nanobanana-cli generate "a cute robot" --count=3
nanobanana-cli generate "forest landscape" --styles=watercolor,photorealistic
nanobanana-cli generate "city skyline" --variations=lighting,mood --count=4
nanobanana-cli generate "abstract art" --seed=42
```

Flags:
- `--count=N` (1-8): Number of images
- `--styles=s1,s2`: Styles — photorealistic, watercolor, oil-painting, sketch, pixel-art, anime, vintage, modern, abstract, minimalist
- `--variations=v1,v2`: Variation types — lighting, angle, color-palette, composition, mood, season, time-of-day
- `--seed=N`: Reproducibility seed
- `--preview`: Auto-open images

### Edit Images
```bash
nanobanana-cli edit photo.png "make the sky more dramatic"
nanobanana-cli edit portrait.jpg "add a subtle smile"
```

### Restore/Enhance Images
```bash
nanobanana-cli restore old-photo.png "enhance quality and fix colors"
nanobanana-cli restore blurry.jpg "sharpen and increase detail"
```

### Generate Icons
```bash
nanobanana-cli icon "a rocket ship" --sizes=64,256,512 --type=app-icon
nanobanana-cli icon "settings gear" --type=favicon --sizes=16,32
nanobanana-cli icon "chat bubble" --style=flat --corners=rounded --background=transparent
```

### Generate Patterns
```bash
nanobanana-cli pattern "geometric shapes" --type=seamless --size=512x512
nanobanana-cli pattern "floral design" --style=organic --density=dense --colors=colorful
nanobanana-cli pattern "wood texture" --type=texture --repeat=3
```

### Generate Story Sequences
```bash
nanobanana-cli story "a day in the life of a cat" --steps=4 --type=story
nanobanana-cli story "how to make coffee" --steps=6 --type=tutorial --style=minimalist
nanobanana-cli story "startup growth" --steps=5 --type=timeline
```

### Generate Diagrams
```bash
nanobanana-cli diagram "user authentication flow" --type=flowchart
nanobanana-cli diagram "microservices architecture" --type=architecture --complexity=detailed
nanobanana-cli diagram "database schema for e-commerce" --type=database --style=technical
nanobanana-cli diagram "app wireframe" --type=wireframe --annotations=detailed
```

## Global Flags
- `--model=MODEL`: Override the Gemini model (default: gemini-2.0-flash-preview-image-generation)
- `--output-dir=DIR` or `-o DIR`: Output directory (default: ./nanobanana-output/)
- `--preview`: Open images after generation (available on all commands)

## Output
All generated images are saved to `./nanobanana-output/` by default. The tool prints the absolute path to each generated file. File names are derived from the prompt (sanitized, max 32 chars) with automatic deduplication.

## Image Search (for edit/restore)
When editing or restoring, the tool searches for the input image in: current directory, ./images/, ./input/, ./nanobanana-output/, ~/Downloads/, ~/Desktop/.

## Best Practices
- Use `--styles` for artistic variations of the same prompt
- Use `--variations` for different perspectives (lighting, angle, mood)
- Use `--seed` when you want reproducible results
- For icons, always specify `--sizes` for the sizes you need
- For stories, keep `--steps` at 4-6 for best coherence
- Use `--preview` when you want to show the user the result immediately
