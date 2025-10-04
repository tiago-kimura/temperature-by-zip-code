package usecase

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type ViaCepClient interface {
	GetCityByCEP(cep string) (string, error)
}

type WeatherClient interface {
	CurrentTempByCity(city string) (float64, error)
}

type GetTemperature struct {
	viacep  ViaCepClient
	weather WeatherClient
}

func NewGetTemperature(v ViaCepClient, w WeatherClient) *GetTemperature {
	return &GetTemperature{viacep: v, weather: w}
}

var cepRegex = regexp.MustCompile(`^[0-9]{8}$`)

func (u *GetTemperature) GetTemperatureByCEP(cep string) (c float64, f float64, k float64, err error, status int) {
	cep = strings.TrimSpace(cep)
	cep = strings.ReplaceAll(cep, "-", "")
	fmt.Println("CEP:", cep)
	if !cepRegex.MatchString(cep) {
		return 0, 0, 0, errors.New("invalid zipcode"), 422
	}

	city, err := u.viacep.GetCityByCEP(cep)
	if err != nil {
		return 0, 0, 0, errors.New("can not find zipcode"), 404
	}

	tempC, err := u.weather.CurrentTempByCity(city)
	if err != nil {
		// map to 502
		return 0, 0, 0, fmt.Errorf("error querying weather: %w", err), 502
	}

	tempF := tempC*1.8 + 32
	tempK := tempC + 273

	return tempC, tempF, tempK, nil, 200
}
