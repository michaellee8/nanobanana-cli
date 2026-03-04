package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var editCmd = &cobra.Command{
	Use:   "edit [image-path] [instructions]",
	Short: "Edit an existing image with natural language instructions",
	Args:  cobra.ExactArgs(2),
	RunE:  runEdit,
}

var editPreview bool

func init() {
	editCmd.Flags().BoolVar(&editPreview, "preview", false, "Open edited image in default viewer")
	rootCmd.AddCommand(editCmd)
}

func runEdit(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(flagModel, flagOutputDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	gen, err := generator.New(ctx, cfg.APIKey, cfg.Model, cfg.OutputDir)
	if err != nil {
		return err
	}

	result, err := gen.Edit(ctx, args[0], args[1], editPreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
