package main

import (
	"fmt"
	"math/rand"
	"strings"
)

func commandCatch(cfg *Config, pokename []string) error {
	if len(pokename) != 1 {
		return fmt.Errorf("please provide a single pokemon name")
	}
	lname := strings.ToLower(pokename[0])
	fmt.Printf("Throwing a Pokeball at %s...\n", lname)
	p, err := cfg.Client.GetPokemon(lname)
	if err != nil {
		return err
	}
	chance := clamp(70-p.BaseExperience/5, 5, 90)
	roll := rand.Intn(100)
	if roll < chance {
		fmt.Println(lname, "was caught!")
		cfg.Pokedex[lname] = p
	} else {
		fmt.Println(lname, "escaped!")
	}
	return nil
}

func clamp(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
