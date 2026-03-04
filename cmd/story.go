package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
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
	storyPreview    bool
)

func init() {
	storyCmd.Flags().IntVar(&storySteps, "steps", 4, "Number of steps (2-8)")
	storyCmd.Flags().StringVar(&storyType, "type", "story", "Type: story, process, tutorial, timeline")
	storyCmd.Flags().StringVar(&storyStyle, "style", "", "Art style")
	storyCmd.Flags().StringVar(&storyLayout, "layout", "", "Layout style")
	storyCmd.Flags().StringVar(&storyTransition, "transition", "", "Transition style: smooth, dramatic, fade")
	storyCmd.Flags().BoolVar(&storyPreview, "preview", false, "Open generated story images")

	rootCmd.AddCommand(storyCmd)
}

func runStory(cmd *cobra.Command, args []string) error {
	if storySteps < 2 || storySteps > 8 {
		return fmt.Errorf("steps must be between 2 and 8")
	}

	if err := validateEnum("type", storyType, []string{"story", "process", "tutorial", "timeline"}); err != nil {
		return err
	}
	if err := validateEnum("transition", storyTransition, []string{"smooth", "dramatic", "fade", ""}); err != nil {
		return err
	}

	gen, err := initGenerator(cmd)
	if err != nil {
		return err
	}
	defer gen.Close()

	result, err := gen.GenerateStory(cmd.Context(), args[0], storySteps, storyType, storyStyle, storyLayout, storyTransition, storyPreview)
	if err != nil {
		return err
	}

	printResult(result)
	return nil
}
