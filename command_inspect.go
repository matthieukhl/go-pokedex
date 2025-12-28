package main

import (
	"fmt"
	"log"
)

func commandInspect(cfg *config, pokemonName ...string) error {

	if len(pokemonName) == 0 {
		log.Println("pokemon name is missing. Usage: catch <pokemon_name>")
		return nil
	}

	pokemon := pokemonName[0]

	pokemonDetails, ok := cfg.pokedex[pokemon]
	if !ok {
		fmt.Printf("you have not caught that pokemon.\n")
		return nil
	}

	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\nStats:\n", pokemonDetails.Name, pokemonDetails.Height, pokemonDetails.Weight)

	for _, stat := range pokemonDetails.Stats {
		fmt.Printf("\t-%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, pokeType := range pokemonDetails.Types {
		fmt.Printf("\t-%s\n", pokeType.Type.Name)
	}

	return nil
}
