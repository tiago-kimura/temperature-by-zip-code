package viacep

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testServer struct {
	response string
	status   int
}

func (ts *testServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(ts.status)
	fmt.Fprint(w, ts.response)
}

func TestGetCityByCEP_Valid(t *testing.T) {
	ts := &testServer{
		response: `{"localidade":"Cotia"}`,
		status:   http.StatusOK,
	}
	server := httptest.NewServer(ts)
	defer server.Close()

	c := &client{base: server.URL}
	city, err := c.GetCityByCEP("06709300")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if city != "Cotia" {
		t.Errorf("expected 'Cotia', got '%s'", city)
	}
}

func TestGetCityByCEP_NotFound(t *testing.T) {
	ts := &testServer{
		response: `{"erro":true}`,
		status:   http.StatusOK,
	}
	server := httptest.NewServer(ts)
	defer server.Close()

	c := &client{base: server.URL}
	city, err := c.GetCityByCEP("00000000")
	if err == nil || city != "" {
		t.Errorf("expected error and empty city, got '%s', %v", city, err)
	}
}

func TestGetCityByCEP_BadRequest(t *testing.T) {
	ts := &testServer{
		response: `{"erro":true}`,
		status:   http.StatusBadRequest,
	}
	server := httptest.NewServer(ts)
	defer server.Close()

	c := &client{base: server.URL}
	_, err := c.GetCityByCEP("badcep")
	if err == nil {
		t.Errorf("expected error for bad request, got nil")
	}
}

func TestGetCityByCEP_EmptyLocalidade(t *testing.T) {
	ts := &testServer{
		response: `{"localidade":""}`,
		status:   http.StatusOK,
	}
	server := httptest.NewServer(ts)
	defer server.Close()

	c := &client{base: server.URL}
	city, err := c.GetCityByCEP("06709300")
	if err == nil || city != "" {
		t.Errorf("expected error and empty city, got '%s', %v", city, err)
	}
}
