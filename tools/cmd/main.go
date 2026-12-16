package main

import (
	"os"

	"github.com/spf13/cobra"
	"ogt/commands"
	_ "ogt/commands/agents"
	_ "ogt/commands/docs"
	_ "ogt/commands/skills"
)

var Version = "dev"

func main() {
	root := &cobra.Command{Use: "ogt", Short: "OpenGameTools documentation commands", Version: Version}
	root.CompletionOptions.DisableDefaultCmd = true
	for _, cmd := range commands.GetAllCommands() {
		root.AddCommand(cmd)
	}
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
