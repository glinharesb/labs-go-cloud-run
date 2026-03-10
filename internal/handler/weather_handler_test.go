package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/glinharesb/labs-go-cloud-run/internal/dto"
	"github.com/glinharesb/labs-go-cloud-run/internal/service"
)

type mockCEPFinder struct {
	city string
	err  error
}

func (m *mockCEPFinder) FindCity(cep string) (string, error) {
	return m.city, m.err
}

type mockWeatherFinder struct {
	temp float64
	err  error
}

func (m *mockWeatherFinder) FindTemperature(city string) (float64, error) {
	return m.temp, m.err
}

func newRequest(cep string) *http.Request {
	r := httptest.NewRequest("GET", "/weather/"+cep, nil)
	r.SetPathValue("cep", cep)
	return r
}

func TestHandleGetWeather_Success(t *testing.T) {
	h := NewWeatherHandler(
		&mockCEPFinder{city: "São Paulo"},
		&mockWeatherFinder{temp: 28.5},
	)

	w := httptest.NewRecorder()
	h.HandleGetWeather(w, newRequest("01001000"))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp dto.WeatherResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.TempC != 28.5 {
		t.Fatalf("expected temp_C 28.5, got %f", resp.TempC)
	}
	if resp.TempF != 83.3 {
		t.Fatalf("expected temp_F 83.3, got %f", resp.TempF)
	}
	if resp.TempK != 301.5 {
		t.Fatalf("expected temp_K 301.5, got %f", resp.TempK)
	}
}

func TestHandleGetWeather_InvalidCEP(t *testing.T) {
	h := NewWeatherHandler(&mockCEPFinder{}, &mockWeatherFinder{})

	tests := []struct {
		name string
		cep  string
	}{
		{"letters", "abcdefgh"},
		{"short", "1234"},
		{"long", "123456789"},
		{"with hyphen", "01001-000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.HandleGetWeather(w, newRequest(tt.cep))

			if w.Code != http.StatusUnprocessableEntity {
				t.Fatalf("expected 422, got %d", w.Code)
			}
		})
	}
}

func TestHandleGetWeather_CEPNotFound(t *testing.T) {
	h := NewWeatherHandler(
		&mockCEPFinder{err: service.ErrCEPNotFound},
		&mockWeatherFinder{},
	)

	w := httptest.NewRecorder()
	h.HandleGetWeather(w, newRequest("99999999"))

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestHandleGetWeather_NegativeTemp(t *testing.T) {
	h := NewWeatherHandler(
		&mockCEPFinder{city: "Curitiba"},
		&mockWeatherFinder{temp: -5.0},
	)

	w := httptest.NewRecorder()
	h.HandleGetWeather(w, newRequest("80010000"))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp dto.WeatherResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.TempC != -5.0 {
		t.Fatalf("expected temp_C -5.0, got %f", resp.TempC)
	}
	if resp.TempF != 23.0 {
		t.Fatalf("expected temp_F 23.0, got %f", resp.TempF)
	}
	if resp.TempK != 268.0 {
		t.Fatalf("expected temp_K 268.0, got %f", resp.TempK)
	}
}

func TestHandleGetWeather_ZeroTemp(t *testing.T) {
	h := NewWeatherHandler(
		&mockCEPFinder{city: "Cidade"},
		&mockWeatherFinder{temp: 0.0},
	)

	w := httptest.NewRecorder()
	h.HandleGetWeather(w, newRequest("12345678"))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp dto.WeatherResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.TempC != 0.0 {
		t.Fatalf("expected temp_C 0.0, got %f", resp.TempC)
	}
	if resp.TempF != 32.0 {
		t.Fatalf("expected temp_F 32.0, got %f", resp.TempF)
	}
	if resp.TempK != 273.0 {
		t.Fatalf("expected temp_K 273.0, got %f", resp.TempK)
	}
}
