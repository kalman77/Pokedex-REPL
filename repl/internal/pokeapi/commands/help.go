package commands

import (
	"fmt"

	"kalman77/pokedexcli/repl/shared"

	"kalman77/pokedexcli/repl/internal/pokeapi/types"
)

func CommandHelp(config *types.Config, args ...string) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
	for _, cmd := range shared.SingleRepl.CmdRegistry {
		fmt.Printf("%s: %s\n", cmd.Name, cmd.Description)
	}
	return nil
}
