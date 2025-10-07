package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/JGrinovich/pokedexcli/internal/pokecache/pokecache"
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
