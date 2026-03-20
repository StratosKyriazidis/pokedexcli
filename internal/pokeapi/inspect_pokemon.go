package pokeapi

import "fmt"

// InspectPokemon -
func (c *Client) InspectPokemon(pokemonName string) {
	if val, ok := c.pokedex[pokemonName]; ok {
		fmt.Printf("Name: %s\n", val.Name)
		fmt.Printf("Height: %d\n", val.Height)
		fmt.Printf("Weight: %d\n", val.Weight)
		fmt.Println("Stats:")
		for _, v := range val.Stats {
			fmt.Printf("  -%s: %d\n", v.Stat.Name, v.BaseStat)
		}
		fmt.Println("Types:")
		for _, v := range val.Types {
			fmt.Printf("  - %s\n", v.Type.Name)
		}
	} else {
		fmt.Println("you have not caught that pokemon")
	}
}
