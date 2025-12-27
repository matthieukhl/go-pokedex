package commands

import (
	"github.com/matthieukhl/go-pokedex/internal/client"
)

type cliCommand struct {
	Name        string
	Description string
	Callback    func(config *client.Config) error
}

func GetCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"help": {
			Name:        "help",
			Description: "Prints usage information",
			Callback:    commandHelp,
		},
		"map": {
			Name:        "map",
			Description: "Displays the names of 20 location areas in the Pokemon world.",
			Callback:    commandMap,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Displays the names of the 20 previous location areas in the Pokemon world.",
			Callback:    commandMapb,
		},
	}
}
