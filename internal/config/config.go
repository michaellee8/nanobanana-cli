package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

const (
	DefaultModel     = "gemini-3.1-flash-image-preview"
	DefaultOutputDir = "nanobanana-output"
)

type Config struct {
	APIKey    string
	Model     string
	OutputDir string
}

func Load(modelOverride, outputDirOverride string) (*Config, error) {
	// Load .env file first (actual env vars take precedence over .env values)
	envPath := envFilePath()
	_ = godotenv.Load(envPath)

	apiKey := resolveAPIKey()
	if apiKey == "" {
		return nil, fmt.Errorf("no API key found.\nSet one of these environment variables (checked in order):\n  NANOBANANA_GEMINI_API_KEY\n  NANOBANANA_GOOGLE_API_KEY\n  GEMINI_API_KEY\n  GOOGLE_API_KEY\nOr create %s\nNote: environment variables override values in the .env file.", envPath)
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

func envFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not determine home directory: %v\n", err)
		return ".env"
	}
	return filepath.Join(home, ".config", "nanobanana-cli", ".env")
}
