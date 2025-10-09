package weather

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

func TestCurrentTempByCity_Valid(t *testing.T) {
	ts := &testServer{
		response: `{"current":{"temp_c":25.5}}`,
		status:   http.StatusOK,
	}
	server := httptest.NewServer(ts)
	defer server.Close()

	c := &client{base: server.URL, key: "validkey"}
	temp, err := c.CurrentTempByCity("Cotia")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if temp != 25.5 {
		t.Errorf("expected 25.5, got %f", temp)
	}
}

func TestCurrentTempByCity_NoKey(t *testing.T) {
	c := &client{base: "http://any", key: ""}
	_, err := c.CurrentTempByCity("Cotia")
	if err == nil || err.Error() != "weather api key not configured" {
		t.Errorf("expected key error, got %v", err)
	}
}

func TestCurrentTempByCity_Unauthorized(t *testing.T) {
	ts := &testServer{
		response: `{"error":"unauthorized"}`,
		status:   http.StatusUnauthorized,
	}
	server := httptest.NewServer(ts)
	defer server.Close()

	c := &client{base: server.URL, key: "invalid"}
	_, err := c.CurrentTempByCity("Cotia")
	if err == nil || err.Error() != "weather api unauthorized" {
		t.Errorf("expected unauthorized error, got %v", err)
	}
}

func TestCurrentTempByCity_BadJSON(t *testing.T) {
	ts := &testServer{
		response: `invalid json`,
		status:   http.StatusOK,
	}
	server := httptest.NewServer(ts)
	defer server.Close()

	c := &client{base: server.URL, key: "validkey"}
	_, err := c.CurrentTempByCity("Cotia")
	if err == nil {
		t.Errorf("expected json decode error, got nil")
	}
}
