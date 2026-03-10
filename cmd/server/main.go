package main

import (
	"log"
	"net/http"
	"os"

	"github.com/glinharesb/labs-go-cloud-run/internal/handler"
	"github.com/glinharesb/labs-go-cloud-run/internal/service"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		log.Fatal("WEATHER_API_KEY environment variable is required")
	}

	cepService := service.NewViaCEPService("https://viacep.com.br")
	weatherService := service.NewWeatherAPIService(apiKey, "https://api.weatherapi.com")
	weatherHandler := handler.NewWeatherHandler(cepService, weatherService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /weather/{cep}", weatherHandler.HandleGetWeather)

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
