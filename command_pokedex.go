package main

import "fmt"

func commandPokedex(cfg *config, parameters ...string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("you still haven't caught any Pokemon.")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for pokemon := range cfg.pokedex {
		fmt.Printf("\t-%s\n", pokemon)
	}

	return nil
}
