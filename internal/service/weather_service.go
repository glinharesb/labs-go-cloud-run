package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/glinharesb/labs-go-cloud-run/internal/dto"
)

type WeatherFinder interface {
	FindTemperature(city string) (float64, error)
}

type WeatherAPIService struct {
	APIKey  string
	BaseURL string
}

func NewWeatherAPIService(apiKey, baseURL string) *WeatherAPIService {
	return &WeatherAPIService{APIKey: apiKey, BaseURL: baseURL}
}

func (s *WeatherAPIService) FindTemperature(city string) (float64, error) {
	requestURL := fmt.Sprintf("%s/v1/current.json?key=%s&q=%s", s.BaseURL, s.APIKey, url.QueryEscape(city))

	resp, err := http.Get(requestURL)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("weather API returned status %d", resp.StatusCode)
	}

	var result dto.WeatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	return result.Current.TempC, nil
}
