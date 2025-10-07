package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/JGrinovich/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, []string) error
}

type Config struct {
	Next     *string
	Previous *string
	Client   *pokeapi.Client
	Pokedex  map[string]pokeapi.Pokemon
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
		description: "Shows 20 Locations",
		callback:    commandMap,
	},

	"mapb": {
		name:        "mapb",
		description: "Shows Previous 20 Locations",
		callback:    commandMapb,
	},

	"explore": {
		name:        "explore",
		description: "Shows Pokemon of Current Location",
		callback:    commandExplore,
	},

	"catch": {
		name:        "catch",
		description: "Catches a Pokemon",
		callback:    commandCatch,
	},

	"inspect": {
		name:        "inspect",
		description: "View Pokemon Stats",
		callback:    commandInspect,
	},

	"pokedex": {
		name:        "pokedex",
		description: "List of Caught Pokemon",
		callback:    commandPokedex,
	},
}

func main() {
	rand.Seed(time.Now().UnixNano())
	client := pokeapi.NewClient()
	cfg := &Config{
		Client:  client,
		Pokedex: make(map[string]pokeapi.Pokemon),
	}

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
		err := c.callback(cfg, cleaned[1:])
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

func commandExit(cfg *Config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config, args []string) error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex`)
	return nil
}

func commandMap(cfg *Config, args []string) error {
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

func commandMapb(cfg *Config, args []string) error {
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

func commandExplore(cfg *Config, location_area []string) error {
	if len(location_area) == 0 {
		return fmt.Errorf("please provide a location area")
	}
	locationinfo, err := cfg.Client.GetLocationInfo(location_area[0])
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, pokemon := range locationinfo {
		fmt.Printf(" - %s\n", pokemon)
	}
	return nil
}
