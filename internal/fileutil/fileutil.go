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

// SaveImage writes image data to a file.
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
