package commands

import (
	"errors"
	"fmt"
	api "kalman77/pokedexcli/repl/internal/pokeapi/API"
	"kalman77/pokedexcli/repl/internal/pokeapi/consts"
	"kalman77/pokedexcli/repl/internal/pokeapi/types"
	"math/rand"
)

func CommandCatch(config *types.Config, args ...string) error {
	if len(args) != 1 {
		return errors.New("cannot execute command without a pokemon name to catch")
	}

	pokemonName := args[0]
	targetUrl := consts.BaseURL + "/pokemon/" + pokemonName

	pokemon, err := api.PokeGet(&config.Client, targetUrl, &types.RespPokemon{})
	if err != nil {
		return err
	}

	fmt.Println("Throwing a Pokeball at " + pokemon.Name + "...")

	if rand.Intn(pokemon.BaseExperience*2) >= pokemon.BaseExperience {
		fmt.Println(pokemon.Name + " escaped!")
	} else {
		fmt.Println(pokemon.Name + " was caught!")
	}

	config.CaughtPokemon[pokemon.Name] = *pokemon

	return nil
}
