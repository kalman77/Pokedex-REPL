package commands

import (
	"errors"
	"fmt"
	"kalman77/pokedexcli/repl/internal/pokeapi/types"
)

func CommandPokedex(config *types.Config, args ...string) error {
	if len(args) > 0 {
		return errors.New("pokedex command takes no arguments!")
	}

	if len(config.CaughtPokemon) > 0 {
		fmt.Println("Your Pokedex:")
		for _, v := range config.CaughtPokemon {
			fmt.Println("    - " + v.Name)
		}
	} else {
		fmt.Println("there are no pokemons in the pokedex yet.")
	}

	return nil
}
