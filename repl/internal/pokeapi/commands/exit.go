package commands

import (
	"errors"
	"fmt"
	"os"

	"kalman77/pokedexcli/repl/internal/pokeapi/types"
)

func CommandExit(config *types.Config, args ...string) error {
	if len(args) > 0 {
		return errors.New("exit command takes no arguments!")
	}

	fmt.Println("\nClosing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
