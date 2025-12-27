package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *config) error
}

type config struct {
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []locationArea `json:"results"`
}

type locationArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

func commandExit(config *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for commandName, command := range getCommands() {
		fmt.Printf("%s: %s\n", commandName, command.description)
	}

	return nil
}

func commandMap(cfg *config) error {
	endpoint := "https://pokeapi.co/api/v2/location-area/"

	if cfg.Next != nil {
		endpoint = *cfg.Next
	}

	err := callEndpoint(endpoint, cfg)

	if err != nil {
		log.Fatalf("%v", err)
	}

	return nil
}

func commandMapb(cfg *config) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	err := callEndpoint(*cfg.Previous, cfg)

	if err != nil {
		log.Fatalf("%v", err)
	}

	return nil
}

func callEndpoint(endpoint string, cfg *config) error {
	res, err := http.Get(endpoint)
	if err != nil {
		log.Fatal(err)
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()

	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}

	if err != nil {
		log.Fatal(err)
	}

	err = json.Unmarshal(body, &cfg)
	if err != nil {
		log.Fatalf("Failed to unmarshal body: %v\n", err)
	}

	for _, location := range cfg.Results {
		fmt.Println(location.Name)
	}

	return nil
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Prints usage information",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the names of 20 location areas in the Pokemon world.",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of the 20 previous location areas in the Pokemon world.",
			callback:    commandMapb,
		},
	}
}
