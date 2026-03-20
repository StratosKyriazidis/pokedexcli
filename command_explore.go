package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, areaNames ...string) error {
	if len(areaNames) == 0 {
		return errors.New("No area name given")
	}

	if pokeEncResp, err := cfg.pokeapiClient.ListPokemon(areaNames[0]); err != nil {
		return err
	} else {
		for _, v := range pokeEncResp.Encounters {
			fmt.Println(v.Pokemon.Name)
		}
	}
	return nil
}
