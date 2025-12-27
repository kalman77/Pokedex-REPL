package repl_types

import "kalman77/pokedexcli/repl/internal/pokeapi/types"

type Registry map[string]types.CliCommand

type REPL struct {
	CmdRegistry Registry
}
