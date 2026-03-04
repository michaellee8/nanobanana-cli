package cmd

import (
	"github.com/spf13/cobra"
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
	gen, err := initGenerator(cmd)
	if err != nil {
		return err
	}
	defer gen.Close()

	result, err := gen.Restore(cmd.Context(), args[0], args[1], restorePreview)
	if err != nil {
		return err
	}

	printResult(result)
	return nil
}
