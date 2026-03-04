package cmd

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var iconCmd = &cobra.Command{
	Use:   "icon [prompt]",
	Short: "Generate app icons, favicons, or UI elements",
	Args:  cobra.ExactArgs(1),
	RunE:  runIcon,
}

var (
	iconSizes      string
	iconType       string
	iconStyle      string
	iconFormat     string
	iconBackground string
	iconCorners    string
	iconPreview    bool
)

func init() {
	iconCmd.Flags().StringVar(&iconSizes, "sizes", "256", "Comma-separated sizes (valid: 16,32,64,128,256,512,1024)")
	iconCmd.Flags().StringVar(&iconType, "type", "app-icon", "Icon type: app-icon, favicon, ui-element")
	iconCmd.Flags().StringVar(&iconStyle, "style", "", "Art style")
	iconCmd.Flags().StringVar(&iconFormat, "format", "png", "Output format: png, jpeg")
	iconCmd.Flags().StringVar(&iconBackground, "background", "", "Background style")
	iconCmd.Flags().StringVar(&iconCorners, "corners", "", "Corner style: rounded, sharp")
	iconCmd.Flags().BoolVar(&iconPreview, "preview", false, "Open generated icons")

	rootCmd.AddCommand(iconCmd)
}

func runIcon(cmd *cobra.Command, args []string) error {
	validSizes := map[int]bool{16: true, 32: true, 64: true, 128: true, 256: true, 512: true, 1024: true}
	var sizes []int
	for _, s := range strings.Split(iconSizes, ",") {
		size, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || !validSizes[size] {
			return fmt.Errorf("invalid icon size: %s (valid: 16, 32, 64, 128, 256, 512, 1024)", s)
		}
		sizes = append(sizes, size)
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

	result, err := gen.GenerateIcon(ctx, args[0], sizes, iconType, iconStyle, iconFormat, iconBackground, iconCorners, iconPreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
