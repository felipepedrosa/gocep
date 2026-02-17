package internal

import (
	"fmt"
	"regexp"
)

const cepRegex = `^\d{5}-?\d{3}$`

var cepPattern = regexp.MustCompile(cepRegex)

type CepService struct {
	cepClient CepClient
}

func NewCepService(cepClient CepClient) *CepService {
	return &CepService{
		cepClient: cepClient,
	}
}

func (s *CepService) GetCep(cep string) (*Cep, error) {
	if cep == "" {
		return nil, fmt.Errorf("CEP cannot be empty")
	}

	if matched := cepPattern.MatchString(cep); !matched {
		return nil, fmt.Errorf("'%s' does not match the expected CEP format: '%s'", cep, cepPattern)
	}

	cepData, err := s.cepClient.GetCep(cep)

	if err != nil {
		return nil, fmt.Errorf("error when fetching CEP data from source: %w", err)
	}

	return cepData, nil
}
