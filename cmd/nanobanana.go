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
		runE     func(*cobra.Command, []string) error
		example  string
	}

	// Only single-arg commands can be auto-routed
	routes := []route{
		{[]string{"icon", "favicon", "app icon", "logo"}, "icon", runIcon, "nanobanana-cli icon \"prompt\""},
		{[]string{"pattern", "texture", "tile", "seamless", "wallpaper"}, "pattern", runPattern, "nanobanana-cli pattern \"prompt\""},
		{[]string{"story", "sequence", "steps", "tutorial", "process", "timeline"}, "story", runStory, "nanobanana-cli story \"prompt\""},
		{[]string{"diagram", "flowchart", "architecture", "wireframe", "mindmap", "network diagram"}, "diagram", runDiagram, "nanobanana-cli diagram \"prompt\""},
		{[]string{"edit", "modify", "change", "adjust", "alter"}, "edit", nil, "nanobanana-cli edit <image> \"instructions\""},
		{[]string{"restore", "enhance", "fix", "improve", "upscale"}, "restore", nil, "nanobanana-cli restore <image> \"instructions\""},
	}

	for _, r := range routes {
		for _, kw := range r.keywords {
			if strings.Contains(text, kw) {
				fmt.Fprintf(os.Stderr, "Detected intent: %s\n", r.command)
				fmt.Fprintf(os.Stderr, "Suggested command: %s\n\n", r.example)

				if r.runE != nil {
					// Route directly to the subcommand's RunE
					return r.runE(cmd, args)
				}
				// edit/restore need image path + instructions
				fmt.Fprintf(os.Stderr, "Note: '%s' requires additional arguments. Running as generate instead.\n\n", r.command)
				return runGenerate(cmd, args)
			}
		}
	}

	// Default: treat as generate
	return runGenerate(cmd, args)
}
