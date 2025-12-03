package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/gyulaieric/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, *pokeapi.Client, string) error
}

type config struct {
	Next     string
	Previous string
}

var caughtPokemon map[string]pokeapi.PokemonData

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	var commands map[string]cliCommand
	commands = map[string]cliCommand{
		"map": {
			name:        "map",
			description: "Displays the names of 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of the previous 20 location areas in the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Displays a list of all Pokemon located in the given area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempts to catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Shows details about a Pokemon, if it's been caught",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Shows all the Pokemon you've caught so far",
			callback:    commandPokedex,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback: func(*config, *pokeapi.Client, string) error {
				return commandHelp(commands)
			},
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback: func(*config, *pokeapi.Client, string) error {
				return commandExit()
			},
		},
	}
	caughtPokemon = map[string]pokeapi.PokemonData{}

	client := pokeapi.NewClient(5 * time.Second)

	cfg := config{}

	for {
		fmt.Print("Pokedex > ")

		input := ""
		if scanner.Scan() {
			input = scanner.Text()
		}

		cleanedInput := cleanInput(input)
		inputCmd := cleanedInput[0]
		cmd, ok := commands[inputCmd]
		arg := ""
		if len(cleanedInput) > 1 {
			arg = cleanedInput[1]
		}
		if !ok {
			fmt.Println("Unknown command")
		} else {
			err := cmd.callback(&cfg, client, arg)
			if err != nil {
				fmt.Println(err)
			}
		}

		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input:", err)
		}
	}

}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cmds map[string]cliCommand) error {
	fmt.Print(`
Welcome to the Pokedex!
Usage:

`)
	for _, c := range cmds {
		fmt.Printf("%s: %s\n", c.name, c.description)
	}
	return nil
}

func commandMap(cfg *config, client *pokeapi.Client, _ string) error {
	url := ""
	if len(cfg.Next) == 0 {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		url = cfg.Next
	}
	mapData, err := client.GetMapData(url)
	if err != nil {
		return err
	}
	printMap(mapData)
	cfg.Next = mapData.Next
	cfg.Previous = mapData.Previous
	return nil
}

func commandMapb(cfg *config, client *pokeapi.Client, _ string) error {
	if len(cfg.Previous) == 0 {
		fmt.Println("you're on the first page")
		return nil
	}
	mapData, err := client.GetMapData(cfg.Previous)
	if err != nil {
		return err
	}
	printMap(mapData)
	cfg.Next = mapData.Next
	cfg.Previous = mapData.Previous
	return nil
}

func printMap(data pokeapi.MapData) {
	for _, location := range data.Results {
		if name, ok := location["name"]; ok {
			fmt.Println(name)
		}
	}
}

func commandExplore(_ *config, client *pokeapi.Client, area string) error {
	url := "https://pokeapi.co/api/v2/location-area/" + area
	locationData, err := client.GetLocationData(url)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", area)
	fmt.Println("Found Pokemon:")
	for _, encounter := range locationData.PokemonEncounters {
		fmt.Printf("- %s\n", encounter.Pokemon.Name)
	}
	return nil
}

func commandCatch(_ *config, client *pokeapi.Client, pokemon string) error {
	if _, ok := caughtPokemon[pokemon]; ok {
		return fmt.Errorf("you already have %s in your pokedex", pokemon)
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemon
	pokemonData, err := client.GetPokemonData(url)
	if err != nil {
		return err
	}
	chance := 200 * 100 / (pokemonData.BaseExperience + 200)
	roll := rand.Intn(100) + 1
	if roll <= chance {
		fmt.Printf("%s caught\n", pokemon)
		caughtPokemon[pokemon] = pokemonData
	} else {
		fmt.Printf("%s escaped\n", pokemon)
	}
	return nil
}

func commandInspect(_ *config, _ *pokeapi.Client, pokemon string) error {
	pokemonData, ok := caughtPokemon[pokemon]
	if !ok {
		return fmt.Errorf("you haven't found %s yet", pokemon)
	}
	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\n", pokemonData.Name, pokemonData.Height, pokemonData.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemonData.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range pokemonData.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}
	return nil
}

func commandPokedex(_ *config, _ *pokeapi.Client, _ string) error {
	if len(caughtPokemon) == 0 {
		return fmt.Errorf("you haven't caught any pokemon yet")
	}
	fmt.Println("Your Pokedex:")
	for _, pokemon := range caughtPokemon {
		fmt.Printf("  - %s\n", pokemon.Name)
	}
	return nil
}
