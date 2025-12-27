package commands

import (
	"errors"
	"fmt"
	"kalman77/pokedexcli/repl/internal/pokeapi/types"
)

func CommandInspect(config *types.Config, args ...string) error {
	if len(args) != 1 {
		return errors.New("cannot execute command without a pokemon name to inspect")
	}

	pokemonName := args[0]

	if pokemon, found := config.CaughtPokemon[pokemonName]; found {
		fmt.Println("Name: " + pokemon.Name)
		fmt.Println("Height: " + fmt.Sprint(pokemon.Height))
		fmt.Println("Stats: ")
		for _, stat := range pokemon.Stats {
			fmt.Println("    - " + stat.Stat.Name + ": " + fmt.Sprint(stat.BaseStat))
		}
		fmt.Println("Types: ")
		for _, t := range pokemon.Types {
			fmt.Println("    - " + t.Type.Name + ": " + fmt.Sprint(t.Slot))
		}
	} else {
		fmt.Println("you have not caught that pokemon")
	}

	return nil
}
