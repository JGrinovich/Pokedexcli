package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	pokecache "github.com/JGrinovich/pokedexcli/internal/pokecache"
)

type Client struct {
	cache *pokecache.Cache
}

func NewClient() *Client {
	return &Client{
		cache: pokecache.NewCache(5 * time.Second),
	}
}

func (c *Client) GetLocationAreas(url string) (LocationArea, error) {
	dat, ok := c.cache.Get(url)
	if ok {
		var results LocationArea
		err := json.Unmarshal(dat, &results)
		if err != nil {
			return LocationArea{}, err
		}
		return results, nil
	}
	res, err := http.Get(url)
	if err != nil {
		return LocationArea{}, err
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationArea{}, err
	}

	var results LocationArea
	err = json.Unmarshal(data, &results)
	if err != nil {
		return LocationArea{}, err
	}
	c.cache.Add(url, data)
	return results, nil
}

func (c *Client) GetLocationInfo(location_area string) ([]string, error) {

	dat, ok := c.cache.Get(location_area)
	if ok {
		var results LocationDetails
		err := json.Unmarshal(dat, &results)
		if err != nil {
			return []string{}, err
		}
		pkm_lst := []string{}
		for _, poke := range results.PokemonEncounters {
			pkm_lst = append(pkm_lst, poke.Pokemon.Name)
		}
		return pkm_lst, nil
	}

	url := "https://pokeapi.co/api/v2/location-area/" + location_area
	res, err := http.Get(url)
	if err != nil {
		return []string{}, err
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return []string{}, err
	}

	var results LocationDetails
	err = json.Unmarshal(data, &results)
	if err != nil {
		return []string{}, err
	}
	c.cache.Add(url, data)

	pkm_lst := []string{}
	for _, poke := range results.PokemonEncounters {
		pkm_lst = append(pkm_lst, poke.Pokemon.Name)
	}

	return pkm_lst, nil
}

func (c *Client) GetPokemon(name string) (Pokemon, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + name

	if dat, ok := c.cache.Get(url); ok {
		var p Pokemon
		err := json.Unmarshal(dat, &p)
		if err != nil {
			return Pokemon{}, err
		}
		return p, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return Pokemon{}, err
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}

	var p Pokemon
	err = json.Unmarshal(data, &p)
	if err != nil {
		return Pokemon{}, err
	}
	c.cache.Add(url, data)
	return p, nil
}
