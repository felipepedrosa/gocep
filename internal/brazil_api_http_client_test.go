package internal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestClient(t *testing.T, serverUrl string) *BrazilApiHttpClient {
	t.Helper()
	client := NewBrazilApiHttpClient(&http.Client{}, serverUrl)
	return client
}

func TestGetCep_EmptyCep_ReturnsError(t *testing.T) {
	client := NewDefaultBrazilApiHttpClient(&http.Client{})

	result, err := client.GetCep("")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "cep cannot be empty" {
		t.Fatalf("expected 'cep cannot be empty', got '%s'", err.Error())
	}
	if result != nil {
		t.Fatal("expected nil result")
	}
}

func TestGetCep_ValidCep_ReturnsSuccess(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				response := BrazilApiCepResponse{
					Cep:          "01001000",
					State:        "SP",
					City:         "São Paulo",
					Neighborhood: "Sé",
					Street:       "Praça da Sé",
				}
				json.NewEncoder(w).Encode(response)
			},
		),
	)

	defer server.Close()
	client := newTestClient(t, server.URL)

	result, err := client.GetCep("01001000")

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result == nil {
		t.Fatal("expected result, got nil")
	}
	if result.Cep != "01001000" {
		t.Fatalf("expected cep '01001000', got '%s'", result.Cep)
	}
}

func TestGetCep_ApiReturnsErrorStatus_ReturnsDecodedError(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				errorResponse := BrazilApiErrorResponse{
					Message: "CEP 99999999 not found",
					Type:    "service_error",
					Name:    "CepPromiseError",
				}
				json.NewEncoder(w).Encode(errorResponse)
			},
		),
	)

	defer server.Close()
	client := newTestClient(t, server.URL)

	result, err := client.GetCep("99999999")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if result != nil {
		t.Fatal("expected nil result")
	}

	if err.Error() != "CEP 99999999 not found" {
		t.Fatalf("expected error message 'CEP 99999999 not found', got '%s'", err.Error())
	}
}

func TestGetCep_InvalidJsonSuccessResponse_ReturnsError(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("invalid json"))
			},
		),
	)

	defer server.Close()
	client := newTestClient(t, server.URL)

	result, err := client.GetCep("01001000")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if result != nil {
		t.Fatal("expected nil result")
	}
}

func TestGetCep_InvalidJsonErrorResponse_ReturnsError(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte("invalid json"))
			},
		),
	)

	defer server.Close()
	client := newTestClient(t, server.URL)

	result, err := client.GetCep("99999999")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if result != nil {
		t.Fatal("expected nil result")
	}
}

func TestGetCep_CorrectURLIsCalled(t *testing.T) {
	calledPath := ""
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				calledPath = r.URL.Path
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(BrazilApiCepResponse{Cep: "01001000"})
			},
		),
	)

	defer server.Close()
	client := newTestClient(t, server.URL)

	client.GetCep("01001000")

	expectedPath := "/api/cep/v2/01001000"
	if calledPath != expectedPath {
		t.Fatalf("expected path '%s', got '%s'", expectedPath, calledPath)
	}
}

func TestNewBrazilApiHttpClient_EmptyBaseUrl_UsesDefault(t *testing.T) {
	client := NewBrazilApiHttpClient(&http.Client{}, "")

	if client.baseURL != "https://brasilapi.com.br" {
		t.Fatalf("expected default base URL, got '%s'", client.baseURL)
	}
}

func TestNewBrazilApiHttpClient_CustomBaseUrl_UsesProvided(t *testing.T) {
	customURL := "https://custom.api.com"
	client := NewBrazilApiHttpClient(&http.Client{}, customURL)

	if client.baseURL != customURL {
		t.Fatalf("expected '%s', got '%s'", customURL, client.baseURL)
	}
}

func TestNewDefaultBrazilApiHttpClient_SetsDefaultBaseUrl(t *testing.T) {
	client := NewDefaultBrazilApiHttpClient(&http.Client{})

	if client.baseURL != "https://brasilapi.com.br" {
		t.Fatalf("expected default base URL, got '%s'", client.baseURL)
	}
}

func TestNewBrazilApiHttpClient_HandleIntegrationErrors(t *testing.T) {
	tests := []struct {
		name           string
		cep            string
		mockStatus     int
		mockBody       string
		expectedErrMsg string
	}{
		{
			name:           "handle bad request error from integration",
			cep:            "00000-000",
			mockStatus:     http.StatusBadRequest,
			mockBody:       `{"name":"BadRequestError","message":"CEP deve conter exatamente 8 dígitos","type":"validation_error"}`,
			expectedErrMsg: "CEP deve conter exatamente 8 dígitos",
		},
		{
			name:           "handle not found error from integration",
			cep:            "00000-000",
			mockStatus:     http.StatusNotFound,
			mockBody:       `{"name":"NotFoundError","message":"CEP NAO ENCONTRADO","type":"service_error"}`,
			expectedErrMsg: "CEP NAO ENCONTRADO",
		},
		{
			name:           "handle internal server error from integration",
			cep:            "00000-000",
			mockStatus:     http.StatusInternalServerError,
			mockBody:       `{"name":"InternalError","message":"Erro interno no serviço de CEP","type":"internal_error"}`,
			expectedErrMsg: "Erro interno no serviço de CEP",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {
						w.WriteHeader(test.mockStatus)
						w.Write([]byte(test.mockBody))
					},
				),
			)

			defer server.Close()
			client := newTestClient(t, server.URL)

			result, err := client.GetCep("00000000")

			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if result != nil {
				t.Fatal("expected nil result")
			}

			if err.Error() != test.expectedErrMsg {
				t.Fatalf("expected error message '%s', got '%s'", test.expectedErrMsg, err.Error())
			}
		})
	}
}
