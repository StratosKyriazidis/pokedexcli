package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// ListPokemon -
func (c *Client) ListPokemon(areaName string) (PokemonEncountersRes, error) {
	url := baseURL + "/location-area/" + areaName

	if val, ok := c.cache.Get(url); ok {
		pokeEncResp := PokemonEncountersRes{}
		err := json.Unmarshal(val, &pokeEncResp)
		if err != nil {
			return PokemonEncountersRes{}, err
		}

		return pokeEncResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonEncountersRes{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return PokemonEncountersRes{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return PokemonEncountersRes{}, err
	}

	pokeEncResp := PokemonEncountersRes{}
	err = json.Unmarshal(dat, &pokeEncResp)
	if err != nil {
		return PokemonEncountersRes{}, err
	}

	c.cache.Add(url, dat)
	return pokeEncResp, nil
}
