package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// ListLocations -
func (c *Client) ListPokemonInLocationArea(locationArea string) (LocationDetails, error) {
	url := baseURL + "/location-area/" + locationArea

	if val, ok := c.cache.Get(url); ok {
		locationDetailsResp := LocationDetails{}
		err := json.Unmarshal(val, &locationDetailsResp)
		if err != nil {
			return LocationDetails{}, err
		}

		return locationDetailsResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationDetails{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LocationDetails{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationDetails{}, err
	}

	locationDetailsResp := LocationDetails{}
	err = json.Unmarshal(dat, &locationDetailsResp)
	if err != nil {
		return LocationDetails{}, err
	}

	c.cache.Add(url, dat)
	return locationDetailsResp, nil
}
