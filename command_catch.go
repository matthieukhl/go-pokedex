package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"
)

func commandCatch(cfg *config, pokemonName ...string) error {

	if len(pokemonName) == 0 {
		log.Println("pokemon name is missing. Usage: catch <pokemon_name>")
		return nil
	}

	pokemon := pokemonName[0]
	pokemonDetails, err := cfg.pokeapiClient.GetPokemonDetails(pokemon)

	if err != nil {
		return err
	}

	caught := catchPokemon(pokemonDetails.BaseExperience)

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonDetails.Name)
	if caught {
		fmt.Printf("%s was caught!\n", pokemonDetails.Name)
		cfg.pokedex[pokemonDetails.Name] = pokemonDetails
	} else {
		fmt.Printf("%s escaped!\n", pokemonDetails.Name)
	}

	return nil
}

// catchPokemon attempts to catch a Pokémon based on its base experience.
//
// The catch probability is computed using the formula:
//
//	chance = k / (k + baseExperience)
//
// where k is a difficulty tuning constant:
//   - higher k makes Pokémon easier to catch
//   - lower k makes Pokémon harder to catch
//   - when baseExperience == k, the catch chance is 50%
//
// The function returns true if the Pokémon is successfully caught.
func catchPokemon(baseExperience int) bool {
	k := 100.0
	catchChance := (k / (k + float64(baseExperience)))
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	roll := r.Float64()
	caught := roll < catchChance
	return caught
}
