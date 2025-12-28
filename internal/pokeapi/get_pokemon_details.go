package pokeapi

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

// ListLocations -
func (c *Client) GetPokemonDetails(pokemonName string) (Pokemon, error) {
	if pokemonName == "" {
		log.Println("pokemon name cannot be empty. Usage: catch <pokemon_name>")
	}

	url := baseURL + "/pokemon/" + pokemonName

	if val, ok := c.cache.Get(url); ok {
		pokemonDetails := Pokemon{}
		err := json.Unmarshal(val, &pokemonDetails)
		if err != nil {
			return Pokemon{}, err
		}

		return pokemonDetails, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return Pokemon{}, err
	}

	pokemonDetails := Pokemon{}
	err = json.Unmarshal(dat, &pokemonDetails)
	if err != nil {
		return Pokemon{}, err
	}

	c.cache.Add(url, dat)
	return pokemonDetails, nil
}
