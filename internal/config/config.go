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
