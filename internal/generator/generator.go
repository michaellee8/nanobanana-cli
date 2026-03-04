package generator

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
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
		Backend: genai.BackendGeminiAPI,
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
func (g *Generator) Generate(ctx context.Context, prompt string, count int, styles, variations []string, seed *int32, doPreview bool) (*GenerateResult, error) {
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
				{InlineData: &genai.Blob{Data: imageData, MIMEType: detectMIMEType(resolved)}},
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
		Message: fmt.Sprintf("%sed image saved", strings.ToUpper(mode[:1])+mode[1:]),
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
		saved, err := g.saveImagesFromResponseWithExt(result, fmt.Sprintf("icon_%s_%d", prompt, size), ext)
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
		stepPrompt := buildStoryStepPrompt(prompt, i, steps, storyType, style, layout, transition)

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
		Message: "Generated diagram",
	}, nil
}

// --- Response handling ---

func (g *Generator) saveImagesFromResponseWithExt(result *genai.GenerateContentResponse, promptHint, forceExt string) ([]string, error) {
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
				path := fileutil.GenerateFilename(promptHint, forceExt, g.outputDir)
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

func detectMIMEType(path string) string {
	lower := strings.ToLower(path)
	switch {
	case strings.HasSuffix(lower, ".jpg"), strings.HasSuffix(lower, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(lower, ".gif"):
		return "image/gif"
	case strings.HasSuffix(lower, ".webp"):
		return "image/webp"
	default:
		return "image/png"
	}
}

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

func buildStoryStepPrompt(prompt string, step, totalSteps int, storyType, style, layout, transition string) string {
	parts := []string{prompt}
	parts = append(parts, fmt.Sprintf("step %d of %d", step, totalSteps))
	if storyType != "" {
		parts = append(parts, storyType+" context")
	}
	if style != "" {
		parts = append(parts, style+" art style")
	}
	if layout != "" {
		parts = append(parts, layout+" layout")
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
