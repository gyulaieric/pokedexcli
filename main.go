package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/gyulaieric/pokedexcli/internal/utils"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	Next     string
	Previous string
}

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
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback: func(*config) error {
				return commandHelp(commands)
			},
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}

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
		if !ok {
			fmt.Println("Unknown command")
		} else {
			err := cmd.callback(&cfg)
			if err != nil {
				fmt.Println(err)
			}
		}

		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input:", err)
		}
	}

}

func commandExit(cfg *config) error {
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

func commandMap(cfg *config) error {
	url := ""
	if len(cfg.Next) == 0 {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		url = cfg.Next
	}
	mapData, err := utils.GetMapData(url)
	if err != nil {
		return err
	}
	cfg.Next = mapData.Next
	cfg.Previous = mapData.Previous
	return nil
}

func commandMapb(cfg *config) error {
	if len(cfg.Previous) == 0 {
		fmt.Println("you're on the first page")
		return nil
	}
	mapData, err := utils.GetMapData(cfg.Previous)
	if err != nil {
		return err
	}
	cfg.Next = mapData.Next
	cfg.Previous = mapData.Previous
	return nil
}
