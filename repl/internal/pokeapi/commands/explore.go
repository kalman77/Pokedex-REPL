package commands

import (
	"errors"
	"fmt"

	api "kalman77/pokedexcli/repl/internal/pokeapi/API"
	"kalman77/pokedexcli/repl/internal/pokeapi/consts"
	"kalman77/pokedexcli/repl/internal/pokeapi/types"
)

func CommandExplore(config *types.Config, args ...string) error {
	if len(args) != 1 {
		return errors.New("cannot execute command without an area name")
	}

	areaName := args[0]
	targetUrl := consts.BaseURL + "/location-area/" + areaName

	location, err := api.PokeGet(&config.Client, targetUrl, &types.RespExploreLocation{})
	if err != nil {
		return err
	}

	fmt.Println("Exploring", location.Name, "...")
	fmt.Println("Found Pokemon:")
	for _, pokemon := range location.Pokemons {
		fmt.Println(" - ", pokemon.Pokemon.Name)
	}

	return nil
}
