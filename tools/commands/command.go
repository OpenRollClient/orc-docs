package commands

import (
	"github.com/spf13/cobra"
)

// CommandRegistrar defines the interface for command registration
type CommandRegistrar interface {
	// GetCommand returns the root command for this module
	GetCommand() *cobra.Command
	// Name returns the name of the command
	Name() string
}

// Registry holds all registered commands
var registry = make(map[string]CommandRegistrar)

// Register adds a command to the global registry
func Register(name string, cmd CommandRegistrar) {
	registry[name] = cmd
}

// GetRegisteredCommands returns all registered commands
func GetRegisteredCommands() map[string]CommandRegistrar {
	return registry
}

// GetAllCommands returns a slice of all registered cobra commands
func GetAllCommands() []*cobra.Command {
	var commands []*cobra.Command
	for _, registrar := range registry {
		commands = append(commands, registrar.GetCommand())
	}
	return commands
}
