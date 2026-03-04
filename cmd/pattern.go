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
