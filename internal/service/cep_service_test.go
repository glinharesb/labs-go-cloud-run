package service

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFindCity_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"localidade": "São Paulo"}`))
	}))
	defer server.Close()

	svc := NewViaCEPService(server.URL)
	city, err := svc.FindCity("01001000")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if city != "São Paulo" {
		t.Fatalf("expected São Paulo, got %s", city)
	}
}

func TestFindCity_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"erro": "true"}`))
	}))
	defer server.Close()

	svc := NewViaCEPService(server.URL)
	_, err := svc.FindCity("99999999")
	if err != ErrCEPNotFound {
		t.Fatalf("expected ErrCEPNotFound, got %v", err)
	}
}

func TestFindCity_InvalidCEP(t *testing.T) {
	svc := NewViaCEPService("http://localhost")

	tests := []struct {
		name string
		cep  string
	}{
		{"letters", "abcdefgh"},
		{"short", "1234567"},
		{"long", "123456789"},
		{"with hyphen", "01001-000"},
		{"empty", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.FindCity(tt.cep)
			if err != ErrInvalidCEP {
				t.Fatalf("expected ErrInvalidCEP for %q, got %v", tt.cep, err)
			}
		})
	}
}
