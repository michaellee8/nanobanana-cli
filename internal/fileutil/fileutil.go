package fileutil

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var sanitizeRe = regexp.MustCompile(`[^a-zA-Z0-9_]+`)

// GenerateFilename creates a sanitized filename from a prompt.
// Returns an error if all candidate filenames are already taken.
func GenerateFilename(prompt, ext, outputDir string) (string, error) {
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
		return base, nil
	}

	for i := 2; i < 1000; i++ {
		candidate := filepath.Join(outputDir, fmt.Sprintf("%s_%d.%s", name, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("could not generate unique filename for %q (tried 999 variants)", name)
}

// EnsureOutputDir creates the output directory if it doesn't exist.
func EnsureOutputDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

// SaveImage writes image data to a file.
func SaveImage(data []byte, path string) error {
	return os.WriteFile(path, data, 0644)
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
