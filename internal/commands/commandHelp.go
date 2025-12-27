package commands

import (
	"fmt"

	"github.com/matthieukhl/go-pokedex/internal/client"
)

func commandHelp(config *client.Config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for commandName, command := range GetCommands() {
		fmt.Printf("%s: %s\n", commandName, command.Description)
	}

	return nil
}
