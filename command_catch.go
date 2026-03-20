package main

import (
	"errors"
	"fmt"
)

func commandCatch(cfg *config, pokemonNames ...string) error {
	if len(pokemonNames) == 0 {
		return errors.New("No pokemon name given")
	}

	if success, err := cfg.pokeapiClient.CatchPokemon(pokemonNames[0]); err != nil {
		return err
	} else {
		fmt.Printf("Throwing a Pokeball at %s...\n", pokemonNames[0])
		if success {
			fmt.Printf("%s was caught!\n", pokemonNames[0])
			fmt.Println("You may now inspect it with the inspect command.")
		} else {
			fmt.Printf("%s escaped!\n", pokemonNames[0])
		}
		return nil
	}
}
