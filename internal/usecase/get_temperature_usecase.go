package usecase

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/tiago-kimura/temperature-by-zip-code/internal/infra/gateway/viacep"
	"github.com/tiago-kimura/temperature-by-zip-code/internal/infra/gateway/weather"
)

type GetTemperatureInterface interface {
	GetTemperatureByCEP(cep string) (c float64, f float64, k float64, status int, err error)
}
type GetTemperature struct {
	viacep  viacep.Client
	weather weather.Client
}

func NewGetTemperature(v viacep.Client, w weather.Client) *GetTemperature {
	return &GetTemperature{viacep: v, weather: w}
}

var cepRegex = regexp.MustCompile(`^[0-9]{8}$`)

func (u *GetTemperature) GetTemperatureByCEP(cep string) (c float64, f float64, k float64, status int, err error) {
	cep = strings.TrimSpace(cep)
	cep = strings.ReplaceAll(cep, "-", "")
	fmt.Println("CEP:", cep)
	if !cepRegex.MatchString(cep) {
		return 0, 0, 0, 422, errors.New("invalid zipcode")
	}

	city, err := u.viacep.GetCityByCEP(cep)
	if err != nil {
		return 0, 0, 0, 404, errors.New("can not find zipcode")
	}

	tempC, err := u.weather.CurrentTempByCity(city)
	if err != nil {
		// map to 502
		return 0, 0, 0, 502, fmt.Errorf("error querying weather: %w", err)
	}

	tempF := tempC*1.8 + 32
	tempK := tempC + 273

	return tempC, tempF, tempK, 200, nil
}
