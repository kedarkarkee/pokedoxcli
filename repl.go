package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/kedarkarkee/pokedoxcli/internal/pokecache"
)

type Config struct {
	Prev    string
	Next    string
	Cache   pokecache.Cache
	pokedox []PokemonInfo
}

type Location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type LocationResult struct {
	Count     int        `json:"count"`
	Next      string     `json:"next"`
	Prev      string     `json:"previous"`
	Locations []Location `json:"results"`
}

type PokemonAreaResult struct {
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon Pokemon `json:"pokemon"`
}

type Pokemon struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type PokemonInfo struct {
	Id             int           `json:"id"`
	Name           string        `json:"name"`
	BaseExperience int           `json:"base_experience"`
	Height         int           `json:"height"`
	Weight         int           `json:"weight"`
	Stats          []PokemonStat `json:"stats"`
	Types          []PokemonType `json:"types"`
}

type PokemonStat struct {
	BaseStat int `json:"base_stat"`
	Effort   int `json:"Effort"`
	Stat     struct {
		Name string `json:"name"`
	} `json:"stat"`
}

type PokemonType struct {
	Slot int `json:"slot"`
	Type struct {
		Name string `json:"name"`
	} `json:"type"`
}

func cleanInput(text string) []string {
	var splits []string

	splitted := strings.Split(strings.Trim(text, " "), " ")
	for _, s := range splitted {
		trimmed := strings.Trim(s, " ")
		if trimmed == "" {
			continue
		}
		splits = append(splits, strings.ToLower(trimmed))
	}
	return splits
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *Config, arg string) error
}

func commandExit(config *Config, arg string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *Config, arg string) error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex`)
	return nil
}

func commandMap(config *Config, arg string) error {
	url := config.Next

	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area?offset=0&limit=20"
	}
	body, err := fetchUrl(&config.Cache, url)

	if err != nil {
		return err
	}

	var result LocationResult

	err = json.Unmarshal(body, &result)

	if err != nil {
		return err
	}

	config.Prev = result.Prev
	config.Next = result.Next

	for _, loc := range result.Locations {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapBack(config *Config, arg string) error {
	if config.Prev == "" {
		return errors.New("you're on the first page")
	}
	config.Next = config.Prev
	config.Prev = ""
	return commandMap(config, arg)
}

func exploreArea(config *Config, arg string) error {
	if arg == "" {
		return errors.New("Please provide area")
	}
	fmt.Printf("Exploring %s...\n", arg)
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", arg)
	body, err := fetchUrl(&config.Cache, url)
	if err != nil {
		return err
	}
	var pokemonAreaResult PokemonAreaResult
	err = json.Unmarshal(body, &pokemonAreaResult)
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, p := range pokemonAreaResult.PokemonEncounters {
		fmt.Printf(" - %s\n", p.Pokemon.Name)
	}

	return nil
}

func catchPokemon(config *Config, arg string) error {
	if arg == "" {
		return errors.New("Please provide pokemon name")
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", arg)
	pokemon, err := fetchPokemonInfo(&config.Cache, arg)
	if err != nil {
		return err
	}
	catchChance := 100 - pokemon.BaseExperience/5

	if catchChance < 10 {
		catchChance = 10
	}
	if catchChance > 90 {
		catchChance = 90
	}

	roll := rand.Intn(100) + 1

	escaped := roll > catchChance

	if escaped {
		fmt.Printf("%s escaped!\n", arg)
	} else {
		fmt.Printf("%s was caught!\n", arg)
		config.pokedox = append(config.pokedox, pokemon)
	}
	return nil
}

func viewPokedox(config *Config, arg string) error {
	if len(config.pokedox) == 0 {
		return errors.New("No Pokemons caught")
	}
	fmt.Println("Your Pokedex:")
	for _, p := range config.pokedox {
		fmt.Printf(" - %s\n", p.Name)
	}
	return nil
}
func inspect(config *Config, arg string) error {
	if arg == "" {
		return errors.New("Please provide pokemon name")
	}
	idx := slices.IndexFunc(config.pokedox, func(p PokemonInfo) bool {
		return p.Name == arg
	})
	if idx == -1 {
		return errors.New(fmt.Sprintf("%s not caught yet!", arg))
	}
	pokemon := config.pokedox[idx]
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, typ := range pokemon.Types {
		fmt.Printf("  -%s\n", typ.Type.Name)
	}
	return nil
}

func fetchUrl(cache *pokecache.Cache, url string) ([]byte, error) {
	cacheData, ok := cache.Get(url)
	if ok {
		// fmt.Println("Got from cache")
		return cacheData, nil
	}
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	cache.Add(url, body)
	if err != nil {
		return nil, err
	}
	return body, nil
}

func fetchPokemonInfo(cache *pokecache.Cache, name string) (PokemonInfo, error) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s/", name)
	var pokemonInfo PokemonInfo
	body, err := fetchUrl(cache, url)
	if err != nil {
		return pokemonInfo, err
	}
	err = json.Unmarshal(body, &pokemonInfo)
	return pokemonInfo, err
}
