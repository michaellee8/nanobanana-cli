package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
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

	if err := validateEnum("type", iconType, []string{"app-icon", "favicon", "ui-element"}); err != nil {
		return err
	}
	if err := validateEnum("format", iconFormat, []string{"png", "jpeg"}); err != nil {
		return err
	}
	if err := validateEnum("corners", iconCorners, []string{"rounded", "sharp", ""}); err != nil {
		return err
	}

	gen, err := initGenerator(cmd)
	if err != nil {
		return err
	}
	defer gen.Close()

	result, err := gen.GenerateIcon(cmd.Context(), args[0], sizes, iconType, iconStyle, iconFormat, iconBackground, iconCorners, iconPreview)
	if err != nil {
		return err
	}

	printResult(result)
	return nil
}
