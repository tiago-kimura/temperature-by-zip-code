package web

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi"
)

type mockUsecase struct {
	c, f, k float64
	code    int
	err     error
}

func (m *mockUsecase) GetTemperatureByCEP(cep string) (float64, float64, float64, int, error) {
	return m.c, m.f, m.k, m.code, m.err
}

func TestGetWeather_Success(t *testing.T) {
	h := TemperatureHandler{usecase: &mockUsecase{c: 25, f: 77, k: 298, code: 200, err: nil}}

	r := httptest.NewRequest("GET", "/temperature/06709300", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("cep", "06709300")
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	h.GetWeather(w, r)

	if w.Code != 200 {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	var respObj struct {
		TempC float64 `json:"temp_C"`
		TempF float64 `json:"temp_F"`
		TempK float64 `json:"temp_K"`
	}
	if err := json.NewDecoder(w.Body).Decode(&respObj); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if respObj.TempC != 25 || respObj.TempF != 77 || respObj.TempK != 298 {
		t.Errorf("unexpected response: %+v", respObj)
	}
}

func TestGetWeather_Error(t *testing.T) {
	h := TemperatureHandler{usecase: &mockUsecase{c: 0, f: 0, k: 0, code: 422, err: errInvalidZipcode}}

	r := httptest.NewRequest("GET", "/temperature/invalid", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("cep", "invalid")
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	h.GetWeather(w, r)

	if w.Code != 422 {
		t.Fatalf("expected status 422, got %d", w.Code)
	}
	var respObj map[string]string
	if err := json.NewDecoder(w.Body).Decode(&respObj); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if respObj["message"] != errInvalidZipcode.Error() {
		t.Errorf("unexpected error message: %s", respObj["message"])
	}
}

var errInvalidZipcode = &mockError{"invalid zipcode"}

type mockError struct {
	msg string
}

func (e *mockError) Error() string {
	return e.msg
}
