package handler

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"regexp"

	"github.com/glinharesb/labs-go-cloud-run/internal/dto"
	"github.com/glinharesb/labs-go-cloud-run/internal/service"
)

var cepRegex = regexp.MustCompile(`^[0-9]{8}$`)

type WeatherHandler struct {
	CEPFinder     service.CEPFinder
	WeatherFinder service.WeatherFinder
}

func NewWeatherHandler(cep service.CEPFinder, weather service.WeatherFinder) *WeatherHandler {
	return &WeatherHandler{CEPFinder: cep, WeatherFinder: weather}
}

func (h *WeatherHandler) HandleGetWeather(w http.ResponseWriter, r *http.Request) {
	cep := r.PathValue("cep")

	if !cepRegex.MatchString(cep) {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	city, err := h.CEPFinder.FindCity(cep)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCEP) {
			http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
			return
		}
		if errors.Is(err, service.ErrCEPNotFound) {
			http.Error(w, "can not find zipcode", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tempC, err := h.WeatherFinder.FindTemperature(city)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tempF := tempC*1.8 + 32
	tempK := tempC + 273

	resp := dto.WeatherResponse{
		TempC: math.Round(tempC*10) / 10,
		TempF: math.Round(tempF*10) / 10,
		TempK: math.Round(tempK*10) / 10,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
