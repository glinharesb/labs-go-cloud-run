package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"

	"github.com/glinharesb/labs-go-cloud-run/internal/dto"
)

var (
	ErrInvalidCEP  = errors.New("invalid zipcode")
	ErrCEPNotFound = errors.New("can not find zipcode")
	cepRegex       = regexp.MustCompile(`^[0-9]{8}$`)
)

type CEPFinder interface {
	FindCity(cep string) (string, error)
}

type ViaCEPService struct {
	BaseURL string
}

func NewViaCEPService(baseURL string) *ViaCEPService {
	return &ViaCEPService{BaseURL: baseURL}
}

func (s *ViaCEPService) FindCity(cep string) (string, error) {
	if !cepRegex.MatchString(cep) {
		return "", ErrInvalidCEP
	}

	resp, err := http.Get(fmt.Sprintf("%s/ws/%s/json/", s.BaseURL, cep))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result dto.ViaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.Erro == "true" || result.Localidade == "" {
		return "", ErrCEPNotFound
	}

	return result.Localidade, nil
}
