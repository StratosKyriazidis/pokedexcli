package main

import (
	"errors"
)

func commandInspect(cfg *config, pokemonNames ...string) error {
	if len(pokemonNames) == 0 {
		return errors.New("No pokemon name given")
	}

	cfg.pokeapiClient.InspectPokemon(pokemonNames[0])
	return nil
}
