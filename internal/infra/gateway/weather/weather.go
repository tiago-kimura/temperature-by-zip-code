package weather

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

type Client interface {
	CurrentTempByCity(city string) (float64, error)
}

type client struct {
	base string
	key  string
}

func NewClient(key string) Client {
	return &client{base: "https://api.weatherapi.com/v1", key: key}
}

type currentResp struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

func (c *client) CurrentTempByCity(city string) (float64, error) {
	if c.key == "" {
		return 0, errors.New("weather api key not configured")
	}
	q := url.QueryEscape(city)
	url := fmt.Sprintf("%s/current.json?key=%s&q=%s", c.base, c.key, q)
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return 0, errors.New("weather api unauthorized")
	}

	var r currentResp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return 0, err
	}

	return r.Current.TempC, nil
}
