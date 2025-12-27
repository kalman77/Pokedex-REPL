package api

import (
	"net/http"
	"time"

	"kalman77/pokedexcli/repl/internal/pokecache"
)

type PokeClient struct {
	cache  pokecache.Cache
	client http.Client
}

func NewClient(cacheInterval time.Duration) PokeClient {
	return PokeClient{
		cache:  *pokecache.NewCache(cacheInterval),
		client: http.Client{},
	}
}
