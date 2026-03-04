package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var storyCmd = &cobra.Command{
	Use:   "story [prompt]",
	Short: "Generate visual story sequences",
	Args:  cobra.ExactArgs(1),
	RunE:  runStory,
}

var (
	storySteps      int
	storyType       string
	storyStyle      string
	storyLayout     string
	storyTransition string
	storyFormat     string
	storyPreview    bool
)

func init() {
	storyCmd.Flags().IntVar(&storySteps, "steps", 4, "Number of steps (2-8)")
	storyCmd.Flags().StringVar(&storyType, "type", "story", "Type: story, process, tutorial, timeline")
	storyCmd.Flags().StringVar(&storyStyle, "style", "", "Art style")
	storyCmd.Flags().StringVar(&storyLayout, "layout", "", "Layout style")
	storyCmd.Flags().StringVar(&storyTransition, "transition", "", "Transition style: smooth, dramatic, fade")
	storyCmd.Flags().StringVar(&storyFormat, "format", "", "Output format")
	storyCmd.Flags().BoolVar(&storyPreview, "preview", false, "Open generated story images")

	rootCmd.AddCommand(storyCmd)
}

func runStory(cmd *cobra.Command, args []string) error {
	if storySteps < 2 || storySteps > 8 {
		return fmt.Errorf("steps must be between 2 and 8")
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

	result, err := gen.GenerateStory(ctx, args[0], storySteps, storyType, storyStyle, storyLayout, storyTransition, storyFormat, storyPreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
