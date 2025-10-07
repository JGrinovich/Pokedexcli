package main

import (
	"fmt"
	"strings"
)

func commandInspect(cfg *Config, pokename []string) error {
	if len(pokename) != 1 {
		return fmt.Errorf("please provide a single pokemon name")
	}
	lname := strings.ToLower(pokename[0])
	p, ok := cfg.Pokedex[lname]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}
	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("Weight: %d\n", p.Weight)
	fmt.Printf("Stats:\n")
	for _, stat := range p.Stats {
		fmt.Printf(" - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, t := range p.Types {
		fmt.Printf(" - %s\n", t.Type.Name)
	}
	return nil
}
