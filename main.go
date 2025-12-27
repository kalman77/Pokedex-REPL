package main

import (
	"kalman77/pokedexcli/repl"
)

func main() {
	var repl = repl.GetInstance()
	repl.Start()
}
