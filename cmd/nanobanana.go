package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var nanobananaCmd = &cobra.Command{
	Use:   "nanobanana [text]",
	Short: "Natural language interface - routes to the best command",
	Long:  "Describe what you want in plain English. The CLI will route to the most appropriate command.",
	Args:  cobra.ExactArgs(1),
	RunE:  runNanobanana,
}

func init() {
	rootCmd.AddCommand(nanobananaCmd)
}

func runNanobanana(cmd *cobra.Command, args []string) error {
	text := strings.ToLower(args[0])

	type route struct {
		keywords []string
		command  string
		example  string
	}

	routes := []route{
		{[]string{"edit", "modify", "change", "adjust", "alter"}, "edit", "nanobanana-cli edit <image> \"instructions\""},
		{[]string{"restore", "enhance", "fix", "improve", "upscale"}, "restore", "nanobanana-cli restore <image> \"instructions\""},
		{[]string{"icon", "favicon", "app icon", "logo"}, "icon", "nanobanana-cli icon \"prompt\""},
		{[]string{"pattern", "texture", "tile", "seamless", "wallpaper"}, "pattern", "nanobanana-cli pattern \"prompt\""},
		{[]string{"story", "sequence", "steps", "tutorial", "process", "timeline"}, "story", "nanobanana-cli story \"prompt\""},
		{[]string{"diagram", "flowchart", "architecture", "wireframe", "mindmap", "network diagram"}, "diagram", "nanobanana-cli diagram \"prompt\""},
	}

	for _, r := range routes {
		for _, kw := range r.keywords {
			if strings.Contains(text, kw) {
				fmt.Fprintf(os.Stderr, "Detected intent: %s\n", r.command)
				fmt.Fprintf(os.Stderr, "Suggested command: %s\n\n", r.example)

				// Commands that need extra args (edit, restore) can't be auto-routed
				// from a single string, so route single-arg commands directly
				switch r.command {
				case "icon", "pattern", "story", "diagram":
					rootCmd.SetArgs([]string{r.command, args[0]})
					return rootCmd.Execute()
				default:
					// edit/restore need image path + instructions, fall through to generate
					fmt.Fprintf(os.Stderr, "Note: '%s' requires additional arguments. Running as generate instead.\n\n", r.command)
					rootCmd.SetArgs([]string{"generate", args[0]})
					return rootCmd.Execute()
				}
			}
		}
	}

	// Default: treat as generate
	rootCmd.SetArgs([]string{"generate", args[0]})
	return rootCmd.Execute()
}
