package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var restoreCmd = &cobra.Command{
	Use:   "restore [image-path] [instructions]",
	Short: "Restore and enhance an existing image",
	Args:  cobra.ExactArgs(2),
	RunE:  runRestore,
}

var restorePreview bool

func init() {
	restoreCmd.Flags().BoolVar(&restorePreview, "preview", false, "Open restored image in default viewer")
	rootCmd.AddCommand(restoreCmd)
}

func runRestore(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(flagModel, flagOutputDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	gen, err := generator.New(ctx, cfg.APIKey, cfg.Model, cfg.OutputDir)
	if err != nil {
		return err
	}

	result, err := gen.Restore(ctx, args[0], args[1], restorePreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
