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
