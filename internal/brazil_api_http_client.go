package internal

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type BrazilApiHttpClient struct {
	httpClient http.Client
	baseURL    string
}

func NewBrazilApiHttpClient(httpClient *http.Client, baseUrl string) *BrazilApiHttpClient {
	if baseUrl == "" {
		baseUrl = "https://brasilapi.com.br"
	}

	return &BrazilApiHttpClient{
		httpClient: *httpClient,
		baseURL:    baseUrl,
	}
}

func NewDefaultBrazilApiHttpClient(httpClient *http.Client) *BrazilApiHttpClient {
	return &BrazilApiHttpClient{
		httpClient: *httpClient,
		baseURL:    "https://brasilapi.com.br",
	}
}

func (c *BrazilApiHttpClient) GetCep(cep string) (*Cep, error) {
	if cep == "" {
		return nil, fmt.Errorf("cep cannot be empty")
	}
	url := fmt.Sprintf("%s/api/cep/v2/%s", c.baseURL, cep)
	response, err := c.httpClient.Get(url)

	if err != nil {
		return nil, fmt.Errorf("error making HTTP request: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode != 200 {
		var cepErrorResponse BrazilApiErrorResponse
		if err = json.NewDecoder(response.Body).Decode(&cepErrorResponse); err != nil {
			return nil, fmt.Errorf("error while decoding error response body: %w", err)
		}

		return nil, cepErrorResponse
	}

	var cepResponse BrazilApiCepResponse
	if err = json.NewDecoder(response.Body).Decode(&cepResponse); err != nil {
		return nil, fmt.Errorf("error while decoding response body: %w", err)
	}

	return cepResponse.ToDomain(), nil
}
