package service

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFindTemperature_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"current": {"temp_c": 28.5}}`))
	}))
	defer server.Close()

	svc := NewWeatherAPIService("test-key", server.URL)
	temp, err := svc.FindTemperature("São Paulo")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if temp != 28.5 {
		t.Fatalf("expected 28.5, got %f", temp)
	}
}

func TestFindTemperature_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	svc := NewWeatherAPIService("bad-key", server.URL)
	_, err := svc.FindTemperature("São Paulo")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestFindTemperature_NegativeTemp(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"current": {"temp_c": -5.3}}`))
	}))
	defer server.Close()

	svc := NewWeatherAPIService("test-key", server.URL)
	temp, err := svc.FindTemperature("Curitiba")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if temp != -5.3 {
		t.Fatalf("expected -5.3, got %f", temp)
	}
}
