package pokeapi

import (
	"net/http"
	"time"

	"github.com/StratosKyriazidis/pokedexcli/internal/pokecache"
)

// Client -
type Client struct {
	cache      pokecache.Cache
	pokedex    map[string]Pokemon
	httpClient http.Client
}

// NewClient -
func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache:   pokecache.NewCache(cacheInterval),
		pokedex: make(map[string]Pokemon),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
