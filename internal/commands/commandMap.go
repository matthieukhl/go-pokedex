package commands

import (
	"log"

	"github.com/matthieukhl/go-pokedex/internal/client"
)

func commandMap(cfg *client.Config) error {
	endpoint := client.LocationAreaEndpoint

	if cfg.Next != nil {
		endpoint = *cfg.Next
	}

	err := client.GetLocationArea(endpoint, cfg)

	if err != nil {
		log.Fatalf("%v", err)
	}

	return nil
}
