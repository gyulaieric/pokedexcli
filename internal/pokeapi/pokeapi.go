package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gyulaieric/pokedexcli/internal/pokecache"
)

type Client struct {
	cache *pokecache.Cache
}

func NewClient(cacheInterval time.Duration) *Client {
	return &Client{
		cache: pokecache.NewCache(cacheInterval),
	}
}

type MapData struct {
	Count    int                 `json:"count"`
	Next     string              `json:"next"`
	Previous string              `json:"previous"`
	Results  []map[string]string `json:"results"`
}

func (c *Client) GetMapData(url string) (MapData, error) {
	data := MapData{}
	val, ok := c.cache.Get(url)
	if ok {
		fmt.Println("========== Found cached result ==========")
		err := json.Unmarshal(val, &data)
		if err != nil {
			return MapData{}, err
		}
		return data, nil
	}
	res, err := http.Get(url)
	if err != nil {
		return MapData{}, err
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		return MapData{}, fmt.Errorf("response failed with status code: %d and\nbody: %s", res.StatusCode, body)
	}
	if err != nil {
		return MapData{}, err
	}

	err = json.Unmarshal(body, &data)
	if err != nil {
		return MapData{}, err
	}

	c.cache.Add(url, body)
	return data, nil
}
