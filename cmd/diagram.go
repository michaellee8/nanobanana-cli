package cmd

import (
	"github.com/spf13/cobra"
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
	if err := validateEnum("type", diagramType, []string{"flowchart", "architecture", "network", "database", "wireframe", "mindmap", "sequence"}); err != nil {
		return err
	}
	if err := validateEnum("complexity", diagramComplexity, []string{"simple", "detailed", "comprehensive", ""}); err != nil {
		return err
	}
	if err := validateEnum("colors", diagramColors, []string{"mono", "accent", "categorical", ""}); err != nil {
		return err
	}
	if err := validateEnum("annotations", diagramAnnotations, []string{"minimal", "detailed", ""}); err != nil {
		return err
	}

	gen, err := initGenerator(cmd)
	if err != nil {
		return err
	}
	defer gen.Close()

	result, err := gen.GenerateDiagram(cmd.Context(), args[0], diagramType, diagramStyle, diagramLayout, diagramComplexity, diagramColors, diagramAnnotations, diagramPreview)
	if err != nil {
		return err
	}

	printResult(result)
	return nil
}
