package client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

const (
	LocationAreaEndpoint = "https://pokeapi.co/api/v2/location-area/"
)

type Config struct {
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type LocationArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

func GetLocationArea(endpoint string, cfg *Config) error {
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
