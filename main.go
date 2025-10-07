package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/JGrinovich/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config) error
}

type Config struct {
	Next     *string
	Previous *string
	Client   *pokeapi.Client
}

var commands = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},

	"help": {
		name:        "help",
		description: "Provides User Help",
		callback:    commandHelp,
	},

	"map": {
		name:        "map",
		description: "Shows 20 locations",
		callback:    commandMap,
	},

	"mapb": {
		name:        "mapb",
		description: "Shows Previous 20 locations",
		callback:    commandMapb,
	},
}

func main() {
	client := pokeapi.NewClient()
	cfg := &Config{}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		ok := scanner.Scan()
		if !ok {
			continue
		}
		line := scanner.Text()
		cleaned := cleanInput(line)
		if len(cleaned) == 0 {
			continue
		}
		cmd := cleaned[0]
		c, ok := commands[cmd]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := c.callback(cfg)
		if err != nil {
			fmt.Println(err)
		}

	}
}

func cleanInput(text string) []string {
	trim := strings.TrimSpace(text)
	lower := strings.ToLower(trim)
	split := strings.Fields(lower)
	return split
}

func commandExit(cfg *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config) error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex`)
	return nil
}

func commandMap(cfg *Config) error {
	var url string
	if cfg.Next == nil {
		url = "https://pokeapi.co/api/v2/location-area"
	} else {
		url = *cfg.Next
	}

	locationArea, err := cfg.Client.GetLocationAreas(url)
	if err != nil {
		return err
	}

	for _, Location := range locationArea.Results {
		fmt.Println(Location.Name)
	}

	cfg.Next = locationArea.Next
	cfg.Previous = locationArea.Previous

	return nil
}

func commandMapb(cfg *Config) error {
	var url string
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	url = *cfg.Previous

	locationArea, err := cfg.Client.GetLocationAreas(url)
	if err != nil {
		return err
	}

	for _, Location := range locationArea.Results {
		fmt.Println(Location.Name)
	}

	cfg.Next = locationArea.Next
	cfg.Previous = locationArea.Previous

	return nil
}
