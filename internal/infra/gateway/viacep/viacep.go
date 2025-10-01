package viacep

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type Client interface {
	GetCityByCEP(cep string) (string, error)
}

type client struct {
	base string
}

func NewClient() Client {
	return &client{base: "https://viacep.com.br/ws"}
}

type response struct {
	Localidade string `json:"localidade"`
	Erro       bool   `json:"erro,omitempty"`
}

func (c *client) GetCityByCEP(cep string) (string, error) {
	url := fmt.Sprintf("%s/%s/json/", c.base, cep)
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusNotFound {
		return "", errors.New("can not find zipcode")
	}

	var r response
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", err
	}

	if r.Erro {
		return "", errors.New("can not find zipcode")
	}

	if r.Localidade == "" {
		return "", errors.New("can not find zipcode")
	}

	return r.Localidade, nil
}
