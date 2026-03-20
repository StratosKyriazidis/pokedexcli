package pokeapi

import "fmt"

// ShowPokedex -
func (c *Client) ShowPokedex() {
	if len(c.pokedex) == 0 {
		fmt.Println("You have caught no Pokemon!")
		return
	}
	fmt.Println("Your Pokedex:")
	for _, v := range c.pokedex {
		fmt.Printf("  - %s\n", v.Name)
	}
}
