package usecase

import (
	"errors"
	"testing"
)

type mockViaCep struct {
	city string
	err  error
}

func (m *mockViaCep) GetCityByCEP(cep string) (string, error) {
	return m.city, m.err
}

type mockWeather struct {
	temp float64
	err  error
}

func (m *mockWeather) CurrentTempByCity(city string) (float64, error) {
	return m.temp, m.err
}

func TestGetTemperatureByCEP_Valid(t *testing.T) {
	viaCep := &mockViaCep{city: "Cotia", err: nil}
	weather := &mockWeather{temp: 25.0, err: nil}
	uc := NewGetTemperature(viaCep, weather)

	c, f, k, status, err := uc.GetTemperatureByCEP("06709300")
	if err != nil || status != 200 {
		t.Fatalf("expected success, got err=%v, status=%d", err, status)
	}
	if c != 25.0 || f != 77.0 || k != 298.0 {
		t.Errorf("unexpected temperature values: c=%f, f=%f, k=%f", c, f, k)
	}
}

func TestGetTemperatureByCEP_InvalidCEP(t *testing.T) {
	viaCep := &mockViaCep{}
	weather := &mockWeather{}
	uc := NewGetTemperature(viaCep, weather)

	_, _, _, status, err := uc.GetTemperatureByCEP("06709*300")
	if err == nil || status != 422 {
		t.Errorf("expected invalid zipcode error, got err=%v, status=%d", err, status)
	}
}

func TestGetTemperatureByCEP_NotFound(t *testing.T) {
	viaCep := &mockViaCep{city: "", err: errors.New("can not find zipcode")}
	weather := &mockWeather{}
	uc := NewGetTemperature(viaCep, weather)

	_, _, _, status, err := uc.GetTemperatureByCEP("06709300")
	if err == nil || status != 404 {
		t.Errorf("expected not found error, got err=%v, status=%d", err, status)
	}
}

func TestGetTemperatureByCEP_WeatherError(t *testing.T) {
	viaCep := &mockViaCep{city: "Cotia", err: nil}
	weather := &mockWeather{temp: 0, err: errors.New("weather error")}
	uc := NewGetTemperature(viaCep, weather)

	_, _, _, status, err := uc.GetTemperatureByCEP("06709300")
	if err == nil || status != 502 {
		t.Errorf("expected weather error, got err=%v, status=%d", err, status)
	}
}
