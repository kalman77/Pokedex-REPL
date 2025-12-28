package commands

import (
	repl_types "kalman77/pokedexcli/repl/types"
)

var CommandsReg = repl_types.Registry{
	"help": {
		Name:        "help",
		Description: "   Displays a help message",
		Callback:    CommandHelp,
	},
	"map": {
		Name: "map",
		Description: "    Displays the names of 20 location areas in the Pokemon world.\n" +
			"         Each subsequent call to map should display the next 20 locations, and so on.",
		Callback: CommandMapForward,
	},
	"mapb": {
		Name: "mapb",
		Description: "   It's similar to the map command, however, instead of displaying the next 20 locations,\n" +
			"         it displays the previous 20 locations. It's a way to go back.",
		Callback: CommandMapBackward,
	},
	"explore": {
		Name: "explore",
		Description: "It takes the name of a location area as an argument,\n" +
			"         and returns list of all the Pokémon located there.",
		Callback: CommandExplore,
	},
	"catch": {
		Name: "catch",
		Description: "  Catching Pokemon adds them to the user's Pokedex.\n" +
			"         It takes the name of a Pokemon as an argument",
		Callback: CommandCatch,
	},
	"inspect": {
		Name: "inspect",
		Description: "It takes the name of a Pokemon and prints the \n" +
			"         name, height, weight, stats and type(s) of the Pokemon",
		Callback: CommandInspect,
	},
	"pokedex": {
		Name: "pokedex",
		Description: "It takes no arguments but prints a list of all \n" +
			"         the names of the Pokemon the user has caught",
		Callback: CommandPokedex,
	},
	"exit": {
		Name:        "exit",
		Description: "   Exit the Pokedex",
		Callback:    CommandExit,
	},
}
