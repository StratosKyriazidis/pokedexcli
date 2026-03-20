package main

func commandPokedex(cfg *config, _ ...string) error {
	cfg.pokeapiClient.ShowPokedex()
	return nil
}
