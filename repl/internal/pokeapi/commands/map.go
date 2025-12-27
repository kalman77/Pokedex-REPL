package commands

import (
	"errors"
	"fmt"

	api "kalman77/pokedexcli/repl/internal/pokeapi/API"
	"kalman77/pokedexcli/repl/internal/pokeapi/consts"
	"kalman77/pokedexcli/repl/internal/pokeapi/types"
)

func commandMap(forward bool, config *types.Config) error {
	if config.Next == nil {
		tmp := consts.BaseURL + "/location-area"
		config.Next = &tmp
	}
	targetUrl := ""
	if forward {
		targetUrl = *config.Next
	} else {
		targetUrl = *config.Previous
	}

	locations, err := api.PokeGet(&config.Client, targetUrl, &types.RespShallowLocations{})
	if err != nil {
		return err
	}

	config.Next = locations.Next
	config.Previous = locations.Previous

	for _, area := range locations.Results {
		fmt.Println(" - ", area.Name)
	}

	return nil
}

func CommandMapForward(config *types.Config, args ...string) error {
	return commandMap(true, config)
}

func CommandMapBackward(config *types.Config, args ...string) error {
	if config.Previous == nil {
		return errors.New("you're on the first page")
	}

	return commandMap(false, config)
}
