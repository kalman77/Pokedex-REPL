package repl

import (
	"bufio"
	"fmt"
	"os"
	"sync"
	"time"

	"kalman77/pokedexcli/repl/shared"
	repl_types "kalman77/pokedexcli/repl/types"

	api "kalman77/pokedexcli/repl/internal/pokeapi/API"
	"kalman77/pokedexcli/repl/internal/pokeapi/commands"
	"kalman77/pokedexcli/repl/internal/pokeapi/types"
)

type REPL struct {
	*repl_types.REPL
}

var (
	replInstance *REPL  = &REPL{shared.SingleRepl}
	singleRepl   **REPL = &replInstance
	once         sync.Once
)

func GetInstance() *REPL {
	if (*singleRepl).REPL == nil || len((*singleRepl).GetRegistry()) == 0 {
		once.Do(
			func() {
				(*singleRepl).createRegistry()
			})
	}

	return *singleRepl
}

func (repl *REPL) createRegistry() {
	repl.SetRegistry(commands.CommandsReg)
}

func (repl *REPL) GetRegistry() repl_types.Registry {
	return (*repl).CmdRegistry
}

func (repl *REPL) SetRegistry(newRegistry repl_types.Registry) {
	(*repl).CmdRegistry = newRegistry
}

func (repl *REPL) Start(cfg ...*types.Config) {
	config := &types.Config{
		Client:        api.NewClient(time.Minute * 5),
		CaughtPokemon: map[string]types.RespPokemon{},
	}
	if cfg != nil {
		config = cfg[0]
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		var input []string = CleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		command := input[0]
		args := []string{}
		if len(input) > 1 {
			args = input[1:]
		}

		if cmd, exists := (*repl).CmdRegistry[command]; exists {
			if cmd.Callback != nil {
				err := cmd.Callback(config, args...)
				if err != nil {
					fmt.Println(err)
				}
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
