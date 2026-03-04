package cmd

import (
	"github.com/spf13/cobra"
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
	gen, err := initGenerator(cmd)
	if err != nil {
		return err
	}
	defer gen.Close()

	result, err := gen.Edit(cmd.Context(), args[0], args[1], editPreview)
	if err != nil {
		return err
	}

	printResult(result)
	return nil
}
