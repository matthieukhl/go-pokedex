package commands

import (
	"fmt"
	"log"

	"github.com/matthieukhl/go-pokedex/internal/client"
)

func commandMapb(cfg *client.Config) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	err := client.GetLocationArea(*cfg.Previous, cfg)

	if err != nil {
		log.Fatalf("%v", err)
	}

	return nil
}
