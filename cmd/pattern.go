package cmd

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/spf13/cobra"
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

var patternSizeRe = regexp.MustCompile(`^(\d+)x(\d+)$`)

func init() {
	patternCmd.Flags().StringVar(&patternSize, "size", "256x256", "Tile size (WxH format, 1-4096)")
	patternCmd.Flags().StringVar(&patternType, "type", "seamless", "Pattern type: seamless, texture, wallpaper")
	patternCmd.Flags().StringVar(&patternStyle, "style", "", "Art style")
	patternCmd.Flags().StringVar(&patternDensity, "density", "", "Density: sparse, medium, dense")
	patternCmd.Flags().StringVar(&patternColors, "colors", "", "Color scheme: mono, duotone, colorful")
	patternCmd.Flags().IntVar(&patternRepeat, "repeat", 1, "Number of variations")
	patternCmd.Flags().BoolVar(&patternPreview, "preview", false, "Open generated patterns")

	rootCmd.AddCommand(patternCmd)
}

func runPattern(cmd *cobra.Command, args []string) error {
	matches := patternSizeRe.FindStringSubmatch(patternSize)
	if matches == nil {
		return fmt.Errorf("invalid size format: %s (expected WxH, e.g., 256x256)", patternSize)
	}
	w, _ := strconv.Atoi(matches[1])
	h, _ := strconv.Atoi(matches[2])
	if w < 1 || w > 4096 || h < 1 || h > 4096 {
		return fmt.Errorf("size dimensions must be between 1 and 4096, got %dx%d", w, h)
	}

	if err := validateEnum("type", patternType, []string{"seamless", "texture", "wallpaper"}); err != nil {
		return err
	}
	if err := validateEnum("density", patternDensity, []string{"sparse", "medium", "dense", ""}); err != nil {
		return err
	}
	if err := validateEnum("colors", patternColors, []string{"mono", "duotone", "colorful", ""}); err != nil {
		return err
	}

	gen, err := initGenerator(cmd)
	if err != nil {
		return err
	}
	defer gen.Close()

	result, err := gen.GeneratePattern(cmd.Context(), args[0], patternSize, patternType, patternStyle, patternDensity, patternColors, patternRepeat, patternPreview)
	if err != nil {
		return err
	}

	printResult(result)
	return nil
}
