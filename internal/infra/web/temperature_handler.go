package web

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"

	"github.com/tiago-kimura/temperature-by-zip-code/internal/usecase"
)

type TemperatureHandler struct {
	usecase *usecase.GetTemperature
}

func NewTemperatureHandler(u *usecase.GetTemperature) *TemperatureHandler {
	return &TemperatureHandler{usecase: u}
}

type resp struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

func (h *TemperatureHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	cep := vars["cep"]

	c, f, k, err, code := h.usecase.GetTemperatureByCEP(cep)
	if err != nil {
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
		return
	}

	w.WriteHeader(200)
	json.NewEncoder(w).Encode(resp{TempC: c, TempF: f, TempK: k})
}
