package cmd

import (
	"fmt"

	"github.com/michaellee8/nanobanana-cli/internal/config"
	"github.com/michaellee8/nanobanana-cli/internal/generator"
	"github.com/spf13/cobra"
)

// initGenerator creates a config and generator from the current command context.
// Callers must defer gen.Close().
func initGenerator(cmd *cobra.Command) (*generator.Generator, error) {
	cfg, err := config.Load(flagModel, flagOutputDir)
	if err != nil {
		return nil, err
	}

	gen, err := generator.New(cmd.Context(), cfg.APIKey, cfg.Model, cfg.OutputDir)
	if err != nil {
		return nil, err
	}

	return gen, nil
}

// printResult prints the generation result to stdout.
func printResult(result *generator.GenerateResult) {
	fmt.Println(result.Message)
	for _, f := range result.Files {
		fmt.Println(f)
	}
}

// validateEnum checks that a value is in the allowed set. Returns nil if value is empty (unset).
func validateEnum(flagName, value string, allowed []string) error {
	if value == "" {
		return nil
	}
	for _, a := range allowed {
		if value == a {
			return nil
		}
	}
	return fmt.Errorf("invalid --%s value: %q (valid: %v)", flagName, value, allowed)
}
