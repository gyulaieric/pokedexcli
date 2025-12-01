package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type mapData struct {
	Count    int                 `json:"count"`
	Next     string              `json:"next"`
	Previous string              `json:"previous"`
	Results  []map[string]string `json:"results"`
}

func GetMapData(url string) (mapData, error) {
	data := mapData{}
	res, err := http.Get(url)
	if err != nil {
		return mapData{}, err
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		return mapData{}, fmt.Errorf("response failed with status code: %d and\nbody: %s", res.StatusCode, body)
	}
	if err != nil {
		return mapData{}, err
	}

	err = json.Unmarshal(body, &data)
	if err != nil {
		return mapData{}, err
	}

	for _, location := range data.Results {
		if name, ok := location["name"]; ok {
			fmt.Println(name)
		} else {
			fmt.Println("Unnamed location")
		}
	}
	return data, nil
}
