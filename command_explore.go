package main

import (
	"fmt"
	"log"
)

func commandExplore(cfg *config, parameters ...string) error {

	if len(parameters) == 0 {
		log.Println("location parameter missing. Usage: explore <location_name>")
		return nil
	}

	location := parameters[0]
	locationDetails, err := cfg.pokeapiClient.ListPokemonInLocationArea(location)

	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", locationDetails.Name)
	fmt.Println("Found pokemon:")
	for _, pokemon := range locationDetails.PokemonEncounters {

		fmt.Printf(" - %s\n", pokemon.Pokemon.Name)
	}
	return nil
}
