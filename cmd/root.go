package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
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
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagModel, "model", "", fmt.Sprintf("Model name (default: %s)", config.DefaultModel))
	rootCmd.PersistentFlags().StringVarP(&flagOutputDir, "output-dir", "o", "", fmt.Sprintf("Output directory (default: ./%s/)", config.DefaultOutputDir))
}
