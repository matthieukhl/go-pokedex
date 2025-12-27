package commands

import (
	"fmt"
	"os"

	"github.com/matthieukhl/go-pokedex/internal/client"
)

func commandExit(config *client.Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
