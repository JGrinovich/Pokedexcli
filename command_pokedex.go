package main

import (
	"fmt"
)

func commandPokedex(cfg *Config, pokename []string) error {
	if len(cfg.Pokedex) <= 0 {
		return fmt.Errorf("you have no pokemon")
	}
	fmt.Println("Your Pokedex:")
	for name, _ := range cfg.Pokedex {
		fmt.Printf(" - %s\n", name)
	}
	return nil
}
