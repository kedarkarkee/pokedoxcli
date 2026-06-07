package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/kedarkarkee/pokedoxcli/internal/pokecache"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Print information",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Location map",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Location map previous",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Explore Area",
			callback:    exploreArea,
		},
		"catch": {
			name:        "catch",
			description: "Catch the pokemon",
			callback:    catchPokemon,
		},
		"pokedox": {
			name:        "pokedox",
			description: "View the pokedox",
			callback:    viewPokedox,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect the pokemons",
			callback:    inspect,
		},
	}
	cache := pokecache.NewCache(60 * time.Second)
	config := &Config{
		Cache: cache,
	}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := cleanInput(input)
		var firstWord string
		if len(cleanedInput) > 0 {
			firstWord = cleanedInput[0]
		}
		userCmd, exists := commands[firstWord]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}
		var arg string
		if len(cleanedInput) > 1 {
			arg = cleanedInput[1]
		}
		err := userCmd.callback(config, arg)
		if err != nil {
			fmt.Println(err)
		}
	}
}
