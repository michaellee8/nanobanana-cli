package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
)

var diagramCmd = &cobra.Command{
	Use:   "diagram [prompt]",
	Short: "Generate technical diagrams and flowcharts",
	Args:  cobra.ExactArgs(1),
	RunE:  runDiagram,
}

var (
	diagramType        string
	diagramStyle       string
	diagramLayout      string
	diagramComplexity  string
	diagramColors      string
	diagramAnnotations string
	diagramPreview     bool
)

func init() {
	diagramCmd.Flags().StringVar(&diagramType, "type", "flowchart", "Diagram type: flowchart, architecture, network, database, wireframe, mindmap, sequence")
	diagramCmd.Flags().StringVar(&diagramStyle, "style", "", "Art style: professional, clean, hand-drawn, technical")
	diagramCmd.Flags().StringVar(&diagramLayout, "layout", "", "Layout: horizontal, vertical, hierarchical, circular")
	diagramCmd.Flags().StringVar(&diagramComplexity, "complexity", "", "Complexity: simple, detailed, comprehensive")
	diagramCmd.Flags().StringVar(&diagramColors, "colors", "", "Color scheme: mono, accent, categorical")
	diagramCmd.Flags().StringVar(&diagramAnnotations, "annotations", "", "Annotations: minimal, detailed")
	diagramCmd.Flags().BoolVar(&diagramPreview, "preview", false, "Open generated diagram")

	rootCmd.AddCommand(diagramCmd)
}

func runDiagram(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(flagModel, flagOutputDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	gen, err := generator.New(ctx, cfg.APIKey, cfg.Model, cfg.OutputDir)
	if err != nil {
		return err
	}

	result, err := gen.GenerateDiagram(ctx, args[0], diagramType, diagramStyle, diagramLayout, diagramComplexity, diagramColors, diagramAnnotations, diagramPreview)
	if err != nil {
		return err
	}

	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
	return nil
}
