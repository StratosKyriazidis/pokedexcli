package pokeapi

import (
	"encoding/json"
	"io"
	"math/rand"
	"net/http"
)

// CatchPokemon -
func (c *Client) CatchPokemon(pokemonName string) (bool, error) {
	url := baseURL + "/pokemon/" + pokemonName

	if val, ok := c.pokedex[pokemonName]; ok {
		success := catchAttempt(val.BaseExperience)
		return success, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}

	pokemon := Pokemon{}
	err = json.Unmarshal(dat, &pokemon)
	if err != nil {
		return false, err
	}

	if success := catchAttempt(pokemon.BaseExperience); success {
		c.pokedex[pokemon.Name] = pokemon
		return success, nil
	}

	return false, nil
}

func catchAttempt(bExp int) bool {
	if bExp <= 0 {
		return false
	}

	k := 20.0 // tweak this!
	p := k / float64(bExp)

	if p > 1 {
		p = 1
	}

	return rand.Float64() < p
}
