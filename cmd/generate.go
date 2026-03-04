package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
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
	generateSeed       int32
	generatePreview    bool
)

func init() {
	generateCmd.Flags().IntVar(&generateCount, "count", 1, "Number of images to generate (1-8)")
	generateCmd.Flags().StringVar(&generateStyles, "styles", "", "Comma-separated styles (e.g., watercolor,photorealistic)")
	generateCmd.Flags().StringVar(&generateVariations, "variations", "", "Comma-separated variation types (e.g., lighting,mood)")
	generateCmd.Flags().Int32Var(&generateSeed, "seed", 0, "Random seed for reproducibility")
	generateCmd.Flags().BoolVar(&generatePreview, "preview", false, "Open generated images in default viewer")

	rootCmd.AddCommand(generateCmd)
}

func runGenerate(cmd *cobra.Command, args []string) error {
	if generateCount < 1 || generateCount > 8 {
		return fmt.Errorf("count must be between 1 and 8")
	}

	gen, err := initGenerator(cmd)
	if err != nil {
		return err
	}
	defer gen.Close()

	var styles, variations []string
	if generateStyles != "" {
		styles = strings.Split(generateStyles, ",")
	}
	if generateVariations != "" {
		variations = strings.Split(generateVariations, ",")
	}

	var seedPtr *int32
	if cmd.Flags().Changed("seed") {
		seedPtr = &generateSeed
	}

	result, err := gen.Generate(cmd.Context(), args[0], generateCount, styles, variations, seedPtr, generatePreview)
	if err != nil {
		return err
	}

	printResult(result)
	return nil
}
