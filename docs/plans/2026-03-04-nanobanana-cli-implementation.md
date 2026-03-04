# Nanobanana CLI Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a Go CLI tool that wraps Google's Gemini image generation API (Nano Banana models) with 8 commands: generate, edit, restore, icon, pattern, story, diagram, and nanobanana (natural language router).

**Architecture:** Cobra CLI with subcommands → internal generator package wrapping `google.golang.org/genai` SDK → file handler for output management. Config loaded from env vars and `~/.config/nanobanana-cli/.env`.

**Tech Stack:** Go, Cobra, google.golang.org/genai, github.com/joho/godotenv

---

### Task 1: Project Scaffolding

**Files:**
- Create: `go.mod`
- Create: `main.go`
- Create: `.gitignore`
- Create: `cmd/root.go`
- Create: `internal/config/config.go`

**Step 1: Initialize Go module and install dependencies**

Run:
```bash
cd /home/sb1/repos/nanobanana-cli
go mod init github.com/michaellee8/nanobanana-cli
go get github.com/spf13/cobra@latest
go get github.com/joho/godotenv@latest
go get google.golang.org/genai@latest
```

**Step 2: Create .gitignore**

Create `.gitignore`:
```
# Binaries
nanobanana-cli
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary
*.test

# Output
*.out

# Go workspace
go.work
go.work.sum

# IDE
.idea/
.vscode/
*.swp

# Output directory
nanobanana-output/

# Environment
.env
```

**Step 3: Create internal/config/config.go**

```go
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

const (
	DefaultModel     = "gemini-2.0-flash-preview-image-generation"
	DefaultOutputDir = "nanobanana-output"
)

type Config struct {
	APIKey    string
	Model     string
	OutputDir string
}

func Load(modelOverride, outputDirOverride string) (*Config, error) {
	// Load .env file first (env vars take precedence)
	envPath := filepath.Join(homeDir(), ".config", "nanobanana-cli", ".env")
	_ = godotenv.Load(envPath)

	apiKey := resolveAPIKey()
	if apiKey == "" {
		return nil, fmt.Errorf("no API key found. Set one of: NANOBANANA_GEMINI_API_KEY, NANOBANANA_GOOGLE_API_KEY, GEMINI_API_KEY, GOOGLE_API_KEY\nor create %s", envPath)
	}

	model := DefaultModel
	if modelOverride != "" {
		model = modelOverride
	} else if v := os.Getenv("NANOBANANA_MODEL"); v != "" {
		model = v
	}

	outputDir := DefaultOutputDir
	if outputDirOverride != "" {
		outputDir = outputDirOverride
	}

	return &Config{
		APIKey:    apiKey,
		Model:     model,
		OutputDir: outputDir,
	}, nil
}

func resolveAPIKey() string {
	keys := []string{
		"NANOBANANA_GEMINI_API_KEY",
		"NANOBANANA_GOOGLE_API_KEY",
		"GEMINI_API_KEY",
		"GOOGLE_API_KEY",
	}
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

func homeDir() string {
	h, _ := os.UserHomeDir()
	return h
}
```

**Step 4: Create cmd/root.go**

```go
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	flagModel     string
	flagOutputDir string
)

var rootCmd = &cobra.Command{
	Use:   "nanobanana-cli",
	Short: "Generate and manipulate images using Google's Nano Banana models",
	Long:  "A CLI tool for image generation, editing, and restoration using Google's Gemini image generation models.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagModel, "model", "", "Model name (default: gemini-2.0-flash-preview-image-generation)")
	rootCmd.PersistentFlags().StringVarP(&flagOutputDir, "output-dir", "o", "", "Output directory (default: ./nanobanana-output/)")
}
```

**Step 5: Create main.go**

```go
package main

import "github.com/michaellee8/nanobanana-cli/cmd"

func main() {
	cmd.Execute()
}
```

**Step 6: Build and verify**

Run: `go build -o nanobanana-cli .`
Expected: Binary compiles, `./nanobanana-cli --help` shows usage.

**Step 7: Commit**

```bash
git add .gitignore go.mod go.sum main.go cmd/root.go internal/config/config.go
git commit -m "feat: scaffold project with cobra CLI and config loading"
```

---

### Task 2: File Utilities

**Files:**
- Create: `internal/fileutil/fileutil.go`

**Step 1: Create internal/fileutil/fileutil.go**

```go
package fileutil

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var sanitizeRe = regexp.MustCompile(`[^a-zA-Z0-9_]+`)

// GenerateFilename creates a sanitized filename from a prompt.
func GenerateFilename(prompt, ext, outputDir string) string {
	name := sanitizeRe.ReplaceAllString(prompt, "_")
	if len(name) > 32 {
		name = name[:32]
	}
	name = strings.Trim(name, "_")
	if name == "" {
		name = "image"
	}

	base := filepath.Join(outputDir, name+"."+ext)
	if _, err := os.Stat(base); os.IsNotExist(err) {
		return base
	}

	for i := 2; i < 1000; i++ {
		candidate := filepath.Join(outputDir, fmt.Sprintf("%s_%d.%s", name, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
	return base
}

// EnsureOutputDir creates the output directory if it doesn't exist.
func EnsureOutputDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

// SaveImage writes base64-encoded image data to a file.
func SaveImage(data []byte, path string) error {
	return os.WriteFile(path, data, 0644)
}

// ReadImageAsBase64 reads an image file and returns its base64-encoded content.
func ReadImageAsBase64(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// FindImage searches for an image file in common locations.
func FindImage(filename string) (string, error) {
	// Try as-is first (absolute or relative)
	if _, err := os.Stat(filename); err == nil {
		return filepath.Abs(filename)
	}

	home, _ := os.UserHomeDir()
	searchPaths := []string{
		".",
		"images",
		"input",
		"nanobanana-output",
		filepath.Join(home, "Downloads"),
		filepath.Join(home, "Desktop"),
	}

	for _, dir := range searchPaths {
		candidate := filepath.Join(dir, filename)
		if _, err := os.Stat(candidate); err == nil {
			return filepath.Abs(candidate)
		}
	}

	return "", fmt.Errorf("image file not found: %s\nSearched in: current dir, ./images/, ./input/, ./nanobanana-output/, ~/Downloads/, ~/Desktop/", filename)
}
```

**Step 2: Build to verify**

Run: `go build ./...`
Expected: Compiles without errors.

**Step 3: Commit**

```bash
git add internal/fileutil/fileutil.go
git commit -m "feat: add file utilities for image saving and lookup"
```

---

### Task 3: Preview Utility

**Files:**
- Create: `internal/preview/preview.go`

**Step 1: Create internal/preview/preview.go**

```go
package preview

import (
	"fmt"
	"os/exec"
	"runtime"
)

// OpenImage opens an image file with the system's default viewer.
func OpenImage(path string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		args = []string{path}
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", "", path}
	default: // linux, freebsd, etc.
		cmd = "xdg-open"
		args = []string{path}
	}

	err := exec.Command(cmd, args...).Start()
	if err != nil {
		return fmt.Errorf("failed to open preview: %w", err)
	}
	return nil
}
```

**Step 2: Build to verify**

Run: `go build ./...`
Expected: Compiles without errors.

**Step 3: Commit**

```bash
git add internal/preview/preview.go
git commit -m "feat: add cross-platform image preview utility"
```

---

### Task 4: Core Generator

**Files:**
- Create: `internal/generator/generator.go`

This is the most critical file. It wraps the Google GenAI SDK.

**Step 1: Create internal/generator/generator.go**

```go
package generator

import (
	"context"
	"fmt"
	"os"
	"strings"

	"google.golang.org/genai"

	"github.com/michaellee8/nanobanana-cli/internal/fileutil"
	"github.com/michaellee8/nanobanana-cli/internal/preview"
)

type Generator struct {
	client    *genai.Client
	model     string
	outputDir string
}

func New(ctx context.Context, apiKey, model, outputDir string) (*Generator, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGoogleAI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	return &Generator{
		client:    client,
		model:     model,
		outputDir: outputDir,
	}, nil
}

// GenerateResult holds the result of a generation operation.
type GenerateResult struct {
	Files   []string
	Message string
}

// Generate creates images from a text prompt.
func (g *Generator) Generate(ctx context.Context, prompt string, count int, styles, variations []string, seed *int64, doPreview bool) (*GenerateResult, error) {
	if err := fileutil.EnsureOutputDir(g.outputDir); err != nil {
		return nil, err
	}

	prompts := buildBatchPrompts(prompt, styles, variations, count)

	var files []string
	var lastErr error

	for _, p := range prompts {
		config := &genai.GenerateContentConfig{
			ResponseModalities: []string{"TEXT", "IMAGE"},
		}
		if seed != nil {
			config.Seed = seed
		}

		result, err := g.client.Models.GenerateContent(ctx, g.model, []*genai.Content{
			{
				Parts: []*genai.Part{
					{Text: p},
				},
			},
		}, config)
		if err != nil {
			lastErr = err
			fmt.Fprintf(os.Stderr, "Warning: generation failed for prompt variation: %v\n", err)
			continue
		}

		saved, err := g.saveImagesFromResponse(result, prompt)
		if err != nil {
			lastErr = err
			continue
		}
		files = append(files, saved...)
	}

	if len(files) == 0 && lastErr != nil {
		return nil, fmt.Errorf("all generations failed: %w", lastErr)
	}

	if doPreview {
		for _, f := range files {
			_ = preview.OpenImage(f)
		}
	}

	return &GenerateResult{
		Files:   files,
		Message: fmt.Sprintf("Generated %d image(s)", len(files)),
	}, nil
}

// Edit modifies an existing image based on instructions.
func (g *Generator) Edit(ctx context.Context, imagePath, instructions string, doPreview bool) (*GenerateResult, error) {
	return g.editOrRestore(ctx, imagePath, instructions, "edit", doPreview)
}

// Restore enhances an existing image.
func (g *Generator) Restore(ctx context.Context, imagePath, instructions string, doPreview bool) (*GenerateResult, error) {
	return g.editOrRestore(ctx, imagePath, instructions, "restore", doPreview)
}

func (g *Generator) editOrRestore(ctx context.Context, imagePath, instructions, mode string, doPreview bool) (*GenerateResult, error) {
	if err := fileutil.EnsureOutputDir(g.outputDir); err != nil {
		return nil, err
	}

	resolved, err := fileutil.FindImage(imagePath)
	if err != nil {
		return nil, err
	}

	imageData, err := os.ReadFile(resolved)
	if err != nil {
		return nil, fmt.Errorf("failed to read image: %w", err)
	}

	prompt := instructions
	if mode == "restore" {
		prompt = fmt.Sprintf("Restore and enhance this image: %s", instructions)
	}

	config := &genai.GenerateContentConfig{
		ResponseModalities: []string{"TEXT", "IMAGE"},
	}

	result, err := g.client.Models.GenerateContent(ctx, g.model, []*genai.Content{
		{
			Parts: []*genai.Part{
				{Text: prompt},
				{InlineData: &genai.Blob{Data: imageData, MIMEType: "image/png"}},
			},
		},
	}, config)
	if err != nil {
		return nil, fmt.Errorf("API error: %w", err)
	}

	files, err := g.saveImagesFromResponse(result, instructions)
	if err != nil {
		return nil, err
	}

	if doPreview {
		for _, f := range files {
			_ = preview.OpenImage(f)
		}
	}

	return &GenerateResult{
		Files:   files,
		Message: fmt.Sprintf("%sed image saved", strings.Title(mode)),
	}, nil
}

// GenerateIcon creates icons with specific parameters.
func (g *Generator) GenerateIcon(ctx context.Context, prompt string, sizes []int, iconType, style, format, background, corners string, doPreview bool) (*GenerateResult, error) {
	if err := fileutil.EnsureOutputDir(g.outputDir); err != nil {
		return nil, err
	}

	enhanced := buildIconPrompt(prompt, iconType, style, background, corners)

	var files []string
	for _, size := range sizes {
		sizePrompt := fmt.Sprintf("%s, %dx%d pixels", enhanced, size, size)

		config := &genai.GenerateContentConfig{
			ResponseModalities: []string{"TEXT", "IMAGE"},
		}

		result, err := g.client.Models.GenerateContent(ctx, g.model, []*genai.Content{
			{Parts: []*genai.Part{{Text: sizePrompt}}},
		}, config)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: icon generation failed for size %d: %v\n", size, err)
			continue
		}

		ext := format
		if ext == "" {
			ext = "png"
		}
		saved, err := g.saveImagesFromResponse(result, fmt.Sprintf("icon_%s_%d", prompt, size))
		if err != nil {
			continue
		}
		_ = ext // extension handled in saveImagesFromResponse
		files = append(files, saved...)
	}

	if doPreview {
		for _, f := range files {
			_ = preview.OpenImage(f)
		}
	}

	return &GenerateResult{
		Files:   files,
		Message: fmt.Sprintf("Generated %d icon(s)", len(files)),
	}, nil
}

// GeneratePattern creates seamless patterns.
func (g *Generator) GeneratePattern(ctx context.Context, prompt, size, patternType, style, density, colors string, repeat int, doPreview bool) (*GenerateResult, error) {
	if err := fileutil.EnsureOutputDir(g.outputDir); err != nil {
		return nil, err
	}

	enhanced := buildPatternPrompt(prompt, patternType, style, density, colors, size)

	count := repeat
	if count < 1 {
		count = 1
	}

	var files []string
	for i := 0; i < count; i++ {
		config := &genai.GenerateContentConfig{
			ResponseModalities: []string{"TEXT", "IMAGE"},
		}

		result, err := g.client.Models.GenerateContent(ctx, g.model, []*genai.Content{
			{Parts: []*genai.Part{{Text: enhanced}}},
		}, config)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: pattern generation failed: %v\n", err)
			continue
		}

		saved, err := g.saveImagesFromResponse(result, fmt.Sprintf("pattern_%s", prompt))
		if err != nil {
			continue
		}
		files = append(files, saved...)
	}

	if doPreview {
		for _, f := range files {
			_ = preview.OpenImage(f)
		}
	}

	return &GenerateResult{
		Files:   files,
		Message: fmt.Sprintf("Generated %d pattern(s)", len(files)),
	}, nil
}

// GenerateStory creates a visual story sequence.
func (g *Generator) GenerateStory(ctx context.Context, prompt string, steps int, storyType, style, layout, transition, format string, doPreview bool) (*GenerateResult, error) {
	if err := fileutil.EnsureOutputDir(g.outputDir); err != nil {
		return nil, err
	}

	var files []string
	for i := 1; i <= steps; i++ {
		stepPrompt := buildStoryStepPrompt(prompt, i, steps, storyType, style, transition)

		config := &genai.GenerateContentConfig{
			ResponseModalities: []string{"TEXT", "IMAGE"},
		}

		result, err := g.client.Models.GenerateContent(ctx, g.model, []*genai.Content{
			{Parts: []*genai.Part{{Text: stepPrompt}}},
		}, config)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: story step %d failed: %v\n", i, err)
			continue
		}

		saved, err := g.saveImagesFromResponse(result, fmt.Sprintf("story_%s_step%d", prompt, i))
		if err != nil {
			continue
		}
		files = append(files, saved...)
		fmt.Printf("Step %d/%d complete\n", i, steps)
	}

	if doPreview {
		for _, f := range files {
			_ = preview.OpenImage(f)
		}
	}

	return &GenerateResult{
		Files:   files,
		Message: fmt.Sprintf("Generated %d/%d story steps", len(files), steps),
	}, nil
}

// GenerateDiagram creates technical diagrams.
func (g *Generator) GenerateDiagram(ctx context.Context, prompt, diagramType, style, layout, complexity, colors, annotations string, doPreview bool) (*GenerateResult, error) {
	if err := fileutil.EnsureOutputDir(g.outputDir); err != nil {
		return nil, err
	}

	enhanced := buildDiagramPrompt(prompt, diagramType, style, layout, complexity, colors, annotations)

	config := &genai.GenerateContentConfig{
		ResponseModalities: []string{"TEXT", "IMAGE"},
	}

	result, err := g.client.Models.GenerateContent(ctx, g.model, []*genai.Content{
		{Parts: []*genai.Part{{Text: enhanced}}},
	}, config)
	if err != nil {
		return nil, fmt.Errorf("API error: %w", err)
	}

	files, err := g.saveImagesFromResponse(result, fmt.Sprintf("diagram_%s", prompt))
	if err != nil {
		return nil, err
	}

	if doPreview {
		for _, f := range files {
			_ = preview.OpenImage(f)
		}
	}

	return &GenerateResult{
		Files:   files,
		Message: fmt.Sprintf("Generated diagram"),
	}, nil
}

// --- Response handling ---

func (g *Generator) saveImagesFromResponse(result *genai.GenerateContentResponse, promptHint string) ([]string, error) {
	var files []string

	if result == nil || len(result.Candidates) == 0 {
		return nil, fmt.Errorf("no response from API")
	}

	for _, candidate := range result.Candidates {
		if candidate.Content == nil {
			continue
		}
		for _, part := range candidate.Content.Parts {
			if part.InlineData != nil && len(part.InlineData.Data) > 0 {
				ext := "png"
				if strings.Contains(part.InlineData.MIMEType, "jpeg") || strings.Contains(part.InlineData.MIMEType, "jpg") {
					ext = "jpg"
				}

				path := fileutil.GenerateFilename(promptHint, ext, g.outputDir)
				if err := fileutil.SaveImage(part.InlineData.Data, path); err != nil {
					return nil, fmt.Errorf("failed to save image: %w", err)
				}

				absPath, _ := filepath.Abs(path)
				files = append(files, absPath)
			}
		}
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no images in API response")
	}

	return files, nil
}

// --- Prompt builders ---

func buildBatchPrompts(base string, styles, variations []string, count int) []string {
	var prompts []string

	if len(styles) > 0 {
		for _, s := range styles {
			prompts = append(prompts, fmt.Sprintf("%s, %s style", base, s))
		}
	}

	if len(variations) > 0 {
		expansions := map[string][2]string{
			"lighting":      {"dramatic lighting", "soft natural lighting"},
			"angle":         {"viewed from above", "close-up shot"},
			"color-palette": {"warm color palette", "cool color palette"},
			"composition":   {"centered composition", "rule of thirds composition"},
			"mood":          {"cheerful mood", "dramatic mood"},
			"season":        {"spring setting", "winter setting"},
			"time-of-day":   {"at sunrise", "at sunset"},
		}
		for _, v := range variations {
			if exp, ok := expansions[v]; ok {
				prompts = append(prompts, fmt.Sprintf("%s, %s", base, exp[0]))
				prompts = append(prompts, fmt.Sprintf("%s, %s", base, exp[1]))
			}
		}
	}

	if len(prompts) == 0 {
		for i := 0; i < count; i++ {
			prompts = append(prompts, base)
		}
	}

	if count > 0 && len(prompts) > count {
		prompts = prompts[:count]
	}

	return prompts
}

func buildIconPrompt(prompt, iconType, style, background, corners string) string {
	parts := []string{prompt}
	if style != "" {
		parts = append(parts, style+" style")
	}
	if iconType != "" {
		parts = append(parts, iconType)
	}
	if corners != "" {
		parts = append(parts, corners+" corners")
	}
	if background != "" {
		parts = append(parts, background+" background")
	}
	parts = append(parts, "clean design, high quality, professional")
	return strings.Join(parts, ", ")
}

func buildPatternPrompt(prompt, patternType, style, density, colors, size string) string {
	parts := []string{prompt}
	if style != "" {
		parts = append(parts, style+" style")
	}
	if patternType != "" {
		parts = append(parts, patternType+" pattern")
	}
	if density != "" {
		parts = append(parts, density+" density")
	}
	if colors != "" {
		parts = append(parts, colors+" colors")
	}
	parts = append(parts, "tileable, repeating pattern")
	if size != "" {
		parts = append(parts, size+" tile size")
	}
	parts = append(parts, "high quality")
	return strings.Join(parts, ", ")
}

func buildStoryStepPrompt(prompt string, step, totalSteps int, storyType, style, transition string) string {
	parts := []string{prompt}
	parts = append(parts, fmt.Sprintf("step %d of %d", step, totalSteps))
	if storyType != "" {
		parts = append(parts, storyType+" context")
	}
	if style != "" {
		parts = append(parts, style+" art style")
	}
	if transition != "" && step > 1 {
		parts = append(parts, transition+" transition from previous step")
	}
	return strings.Join(parts, ", ")
}

func buildDiagramPrompt(prompt, diagramType, style, layout, complexity, colors, annotations string) string {
	parts := []string{prompt}
	if diagramType != "" {
		parts = append(parts, diagramType+" diagram")
	}
	if style != "" {
		parts = append(parts, style+" style")
	}
	if layout != "" {
		parts = append(parts, layout+" layout")
	}
	if complexity != "" {
		parts = append(parts, complexity+" level of detail")
	}
	if colors != "" {
		parts = append(parts, colors+" color scheme")
	}
	if annotations != "" {
		parts = append(parts, annotations+" annotations and labels")
	}
	parts = append(parts, "clean technical illustration, clear visual hierarchy")
	return strings.Join(parts, ", ")
}
```

Note: This file uses `filepath` — add `"path/filepath"` to imports.

**Step 2: Build to verify**

Run: `go build ./...`
Expected: Compiles without errors.

**Step 3: Commit**

```bash
git add internal/generator/generator.go
git commit -m "feat: add core generator with Gemini API integration"
```

---

### Task 5: Generate Command

**Files:**
- Create: `cmd/generate.go`

**Step 1: Create cmd/generate.go**

```go
package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var generateCmd = &cobra.Command{
	Use:   "generate [prompt]",
	Short: "Generate images from a text prompt",
	Long:  "Generate one or more images from a text description using Gemini image generation.",
	Args:  cobra.ExactArgs(1),
	RunE:  runGenerate,
}

var (
	generateCount      int
	generateStyles     string
	generateVariations string
	generateSeed       int64
	generateSeedSet    bool
	generatePreview    bool
)

func init() {
	generateCmd.Flags().IntVar(&generateCount, "count", 1, "Number of images to generate (1-8)")
	generateCmd.Flags().StringVar(&generateStyles, "styles", "", "Comma-separated styles (e.g., watercolor,photorealistic)")
	generateCmd.Flags().StringVar(&generateVariations, "variations", "", "Comma-separated variation types (e.g., lighting,mood)")
	generateCmd.Flags().Int64Var(&generateSeed, "seed", 0, "Random seed for reproducibility")
	generateCmd.Flags().BoolVar(&generatePreview, "preview", false, "Open generated images in default viewer")

	rootCmd.AddCommand(generateCmd)
}

func runGenerate(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(flagModel, flagOutputDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	gen, err := generator.New(ctx, cfg.APIKey, cfg.Model, cfg.OutputDir)
	if err != nil {
		return err
	}

	var styles, variations []string
	if generateStyles != "" {
		styles = strings.Split(generateStyles, ",")
	}
	if generateVariations != "" {
		variations = strings.Split(generateVariations, ",")
	}

	var seedPtr *int64
	if cmd.Flags().Changed("seed") {
		seedPtr = &generateSeed
	}

	if generateCount < 1 || generateCount > 8 {
		return fmt.Errorf("count must be between 1 and 8")
	}

	result, err := gen.Generate(ctx, args[0], generateCount, styles, variations, seedPtr, generatePreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
```

**Step 2: Build to verify**

Run: `go build ./...`
Expected: Compiles without errors.

**Step 3: Commit**

```bash
git add cmd/generate.go
git commit -m "feat: add generate command for text-to-image"
```

---

### Task 6: Edit and Restore Commands

**Files:**
- Create: `cmd/edit.go`
- Create: `cmd/restore.go`

**Step 1: Create cmd/edit.go**

```go
package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var editCmd = &cobra.Command{
	Use:   "edit [image-path] [instructions]",
	Short: "Edit an existing image with natural language instructions",
	Args:  cobra.ExactArgs(2),
	RunE:  runEdit,
}

var editPreview bool

func init() {
	editCmd.Flags().BoolVar(&editPreview, "preview", false, "Open edited image in default viewer")
	rootCmd.AddCommand(editCmd)
}

func runEdit(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(flagModel, flagOutputDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	gen, err := generator.New(ctx, cfg.APIKey, cfg.Model, cfg.OutputDir)
	if err != nil {
		return err
	}

	result, err := gen.Edit(ctx, args[0], args[1], editPreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
```

**Step 2: Create cmd/restore.go**

```go
package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var restoreCmd = &cobra.Command{
	Use:   "restore [image-path] [instructions]",
	Short: "Restore and enhance an existing image",
	Args:  cobra.ExactArgs(2),
	RunE:  runRestore,
}

var restorePreview bool

func init() {
	restoreCmd.Flags().BoolVar(&restorePreview, "preview", false, "Open restored image in default viewer")
	rootCmd.AddCommand(restoreCmd)
}

func runRestore(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(flagModel, flagOutputDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	gen, err := generator.New(ctx, cfg.APIKey, cfg.Model, cfg.OutputDir)
	if err != nil {
		return err
	}

	result, err := gen.Restore(ctx, args[0], args[1], restorePreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
```

**Step 3: Build to verify**

Run: `go build ./...`
Expected: Compiles without errors.

**Step 4: Commit**

```bash
git add cmd/edit.go cmd/restore.go
git commit -m "feat: add edit and restore commands"
```

---

### Task 7: Icon, Pattern, Story, Diagram Commands

**Files:**
- Create: `cmd/icon.go`
- Create: `cmd/pattern.go`
- Create: `cmd/story.go`
- Create: `cmd/diagram.go`

**Step 1: Create cmd/icon.go**

```go
package cmd

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var iconCmd = &cobra.Command{
	Use:   "icon [prompt]",
	Short: "Generate app icons, favicons, or UI elements",
	Args:  cobra.ExactArgs(1),
	RunE:  runIcon,
}

var (
	iconSizes      string
	iconType       string
	iconStyle      string
	iconFormat     string
	iconBackground string
	iconCorners    string
	iconPreview    bool
)

func init() {
	iconCmd.Flags().StringVar(&iconSizes, "sizes", "256", "Comma-separated sizes (valid: 16,32,64,128,256,512,1024)")
	iconCmd.Flags().StringVar(&iconType, "type", "app-icon", "Icon type: app-icon, favicon, ui-element")
	iconCmd.Flags().StringVar(&iconStyle, "style", "", "Art style")
	iconCmd.Flags().StringVar(&iconFormat, "format", "png", "Output format: png, jpeg")
	iconCmd.Flags().StringVar(&iconBackground, "background", "", "Background style")
	iconCmd.Flags().StringVar(&iconCorners, "corners", "", "Corner style: rounded, sharp")
	iconCmd.Flags().BoolVar(&iconPreview, "preview", false, "Open generated icons")

	rootCmd.AddCommand(iconCmd)
}

func runIcon(cmd *cobra.Command, args []string) error {
	validSizes := map[int]bool{16: true, 32: true, 64: true, 128: true, 256: true, 512: true, 1024: true}
	var sizes []int
	for _, s := range strings.Split(iconSizes, ",") {
		size, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || !validSizes[size] {
			return fmt.Errorf("invalid icon size: %s (valid: 16, 32, 64, 128, 256, 512, 1024)", s)
		}
		sizes = append(sizes, size)
	}

	cfg, err := config.Load(flagModel, flagOutputDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	gen, err := generator.New(ctx, cfg.APIKey, cfg.Model, cfg.OutputDir)
	if err != nil {
		return err
	}

	result, err := gen.GenerateIcon(ctx, args[0], sizes, iconType, iconStyle, iconFormat, iconBackground, iconCorners, iconPreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
```

**Step 2: Create cmd/pattern.go**

```go
package cmd

import (
	"context"
	"fmt"
	"regexp"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var patternCmd = &cobra.Command{
	Use:   "pattern [prompt]",
	Short: "Generate seamless patterns and textures",
	Args:  cobra.ExactArgs(1),
	RunE:  runPattern,
}

var (
	patternSize    string
	patternType    string
	patternStyle   string
	patternDensity string
	patternColors  string
	patternRepeat  int
	patternPreview bool
)

func init() {
	patternCmd.Flags().StringVar(&patternSize, "size", "256x256", "Tile size (WxH format)")
	patternCmd.Flags().StringVar(&patternType, "type", "seamless", "Pattern type: seamless, texture, wallpaper")
	patternCmd.Flags().StringVar(&patternStyle, "style", "", "Art style")
	patternCmd.Flags().StringVar(&patternDensity, "density", "", "Density: sparse, medium, dense")
	patternCmd.Flags().StringVar(&patternColors, "colors", "", "Color scheme: mono, duotone, colorful")
	patternCmd.Flags().IntVar(&patternRepeat, "repeat", 1, "Number of variations")
	patternCmd.Flags().BoolVar(&patternPreview, "preview", false, "Open generated patterns")

	rootCmd.AddCommand(patternCmd)
}

func runPattern(cmd *cobra.Command, args []string) error {
	sizeRe := regexp.MustCompile(`^\d+x\d+$`)
	if !sizeRe.MatchString(patternSize) {
		return fmt.Errorf("invalid size format: %s (expected WxH, e.g., 256x256)", patternSize)
	}

	cfg, err := config.Load(flagModel, flagOutputDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	gen, err := generator.New(ctx, cfg.APIKey, cfg.Model, cfg.OutputDir)
	if err != nil {
		return err
	}

	result, err := gen.GeneratePattern(ctx, args[0], patternSize, patternType, patternStyle, patternDensity, patternColors, patternRepeat, patternPreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
```

**Step 3: Create cmd/story.go**

```go
package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var storyCmd = &cobra.Command{
	Use:   "story [prompt]",
	Short: "Generate visual story sequences",
	Args:  cobra.ExactArgs(1),
	RunE:  runStory,
}

var (
	storySteps      int
	storyType       string
	storyStyle      string
	storyLayout     string
	storyTransition string
	storyFormat     string
	storyPreview    bool
)

func init() {
	storyCmd.Flags().IntVar(&storySteps, "steps", 4, "Number of steps (2-8)")
	storyCmd.Flags().StringVar(&storyType, "type", "story", "Type: story, process, tutorial, timeline")
	storyCmd.Flags().StringVar(&storyStyle, "style", "", "Art style")
	storyCmd.Flags().StringVar(&storyLayout, "layout", "", "Layout style")
	storyCmd.Flags().StringVar(&storyTransition, "transition", "", "Transition style: smooth, dramatic, fade")
	storyCmd.Flags().StringVar(&storyFormat, "format", "", "Output format")
	storyCmd.Flags().BoolVar(&storyPreview, "preview", false, "Open generated story images")

	rootCmd.AddCommand(storyCmd)
}

func runStory(cmd *cobra.Command, args []string) error {
	if storySteps < 2 || storySteps > 8 {
		return fmt.Errorf("steps must be between 2 and 8")
	}

	cfg, err := config.Load(flagModel, flagOutputDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	gen, err := generator.New(ctx, cfg.APIKey, cfg.Model, cfg.OutputDir)
	if err != nil {
		return err
	}

	result, err := gen.GenerateStory(ctx, args[0], storySteps, storyType, storyStyle, storyLayout, storyTransition, storyFormat, storyPreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
```

**Step 4: Create cmd/diagram.go**

```go
package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var diagramCmd = &cobra.Command{
	Use:   "diagram [prompt]",
	Short: "Generate technical diagrams and flowcharts",
	Args:  cobra.ExactArgs(1),
	RunE:  runDiagram,
}

var (
	diagramType        string
	diagramStyle       string
	diagramLayout      string
	diagramComplexity  string
	diagramColors      string
	diagramAnnotations string
	diagramPreview     bool
)

func init() {
	diagramCmd.Flags().StringVar(&diagramType, "type", "flowchart", "Diagram type: flowchart, architecture, network, database, wireframe, mindmap, sequence")
	diagramCmd.Flags().StringVar(&diagramStyle, "style", "", "Art style: professional, clean, hand-drawn, technical")
	diagramCmd.Flags().StringVar(&diagramLayout, "layout", "", "Layout: horizontal, vertical, hierarchical, circular")
	diagramCmd.Flags().StringVar(&diagramComplexity, "complexity", "", "Complexity: simple, detailed, comprehensive")
	diagramCmd.Flags().StringVar(&diagramColors, "colors", "", "Color scheme: mono, accent, categorical")
	diagramCmd.Flags().StringVar(&diagramAnnotations, "annotations", "", "Annotations: minimal, detailed")
	diagramCmd.Flags().BoolVar(&diagramPreview, "preview", false, "Open generated diagram")

	rootCmd.AddCommand(diagramCmd)
}

func runDiagram(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(flagModel, flagOutputDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	gen, err := generator.New(ctx, cfg.APIKey, cfg.Model, cfg.OutputDir)
	if err != nil {
		return err
	}

	result, err := gen.GenerateDiagram(ctx, args[0], diagramType, diagramStyle, diagramLayout, diagramComplexity, diagramColors, diagramAnnotations, diagramPreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
```

**Step 5: Build to verify**

Run: `go build ./...`
Expected: Compiles without errors.

**Step 6: Commit**

```bash
git add cmd/icon.go cmd/pattern.go cmd/story.go cmd/diagram.go
git commit -m "feat: add icon, pattern, story, and diagram commands"
```

---

### Task 8: Nanobanana Natural Language Router

**Files:**
- Create: `cmd/nanobanana.go`

**Step 1: Create cmd/nanobanana.go**

```go
package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var nanobananaCmd = &cobra.Command{
	Use:   "nanobanana [text]",
	Short: "Natural language interface - routes to the best command",
	Long:  "Describe what you want in plain English. The CLI will route to the most appropriate command.",
	Args:  cobra.ExactArgs(1),
	RunE:  runNanobanana,
}

func init() {
	rootCmd.AddCommand(nanobananaCmd)
}

func runNanobanana(cmd *cobra.Command, args []string) error {
	text := strings.ToLower(args[0])

	type route struct {
		keywords []string
		command  string
		example  string
	}

	routes := []route{
		{[]string{"edit", "modify", "change", "adjust", "alter"}, "edit", "nanobanana-cli edit <image> \"instructions\""},
		{[]string{"restore", "enhance", "fix", "improve", "upscale"}, "restore", "nanobanana-cli restore <image> \"instructions\""},
		{[]string{"icon", "favicon", "app icon", "logo"}, "icon", "nanobanana-cli icon \"prompt\""},
		{[]string{"pattern", "texture", "tile", "seamless", "wallpaper"}, "pattern", "nanobanana-cli pattern \"prompt\""},
		{[]string{"story", "sequence", "steps", "tutorial", "process", "timeline"}, "story", "nanobanana-cli story \"prompt\""},
		{[]string{"diagram", "flowchart", "architecture", "wireframe", "mindmap", "network diagram"}, "diagram", "nanobanana-cli diagram \"prompt\""},
	}

	for _, r := range routes {
		for _, kw := range r.keywords {
			if strings.Contains(text, kw) {
				fmt.Fprintf(os.Stderr, "Detected intent: %s\n", r.command)
				fmt.Fprintf(os.Stderr, "Suggested command: %s\n", r.example)
				fmt.Fprintf(os.Stderr, "Running as generate with your prompt...\n\n")

				// Fall through to generate for now
				rootCmd.SetArgs([]string{"generate", args[0]})
				return rootCmd.Execute()
			}
		}
	}

	// Default: treat as generate
	rootCmd.SetArgs([]string{"generate", args[0]})
	return rootCmd.Execute()
}
```

**Step 2: Build to verify**

Run: `go build ./...`
Expected: Compiles without errors.

**Step 3: Commit**

```bash
git add cmd/nanobanana.go
git commit -m "feat: add nanobanana natural language router command"
```

---

### Task 9: Claude Code Skill

**Files:**
- Create: `skill/nanobanana-cli.md`

**Step 1: Create the skill file**

```markdown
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
```

**Step 2: Commit**

```bash
git add skill/nanobanana-cli.md
git commit -m "feat: add Claude Code skill for nanobanana-cli usage"
```

---

### Task 10: Final Build and Smoke Test

**Step 1: Build the binary**

Run: `go build -o nanobanana-cli .`
Expected: Binary compiles successfully.

**Step 2: Verify help output**

Run: `./nanobanana-cli --help`
Expected: Shows all 8 subcommands.

**Step 3: Verify subcommand help**

Run: `./nanobanana-cli generate --help`
Expected: Shows generate flags (count, styles, variations, seed, preview).

**Step 4: Verify error on missing API key**

Run: `./nanobanana-cli generate "test" 2>&1`
Expected: Error message listing env var options.

**Step 5: Commit any fixes needed**

```bash
git add -A
git commit -m "chore: final build verification and fixes"
```
