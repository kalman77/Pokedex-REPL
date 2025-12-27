package commands

import (
	"fmt"
	"os"

	"kalman77/pokedexcli/repl/internal/pokeapi/types"
)

func CommandExit(config *types.Config, args ...string) error {
	fmt.Println("\nClosing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
