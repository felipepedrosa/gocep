package internal

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetCep(t *testing.T) {
	tests := []struct {
		name        string
		cep         string
		mockStatus  int
		mockBody    string
		expectedCep string
		expectedErr string
	}{
		{
			name:        "valid CEP with dash",
			cep:         "01310-100",
			mockStatus:  http.StatusOK,
			mockBody:    `{"cep":"01310-100","state":"SP","city":"São Paulo","neighborhood":"Bela Vista","street":"Avenida Paulista"}`,
			expectedCep: "01310-100",
		},
		{
			name:        "valid CEP without dash",
			cep:         "01310100",
			mockStatus:  http.StatusOK,
			mockBody:    `{"cep":"01310100","state":"SP","city":"São Paulo","neighborhood":"Bela Vista","street":"Avenida Paulista"}`,
			expectedCep: "01310100",
		},
		{
			name:        "empty CEP",
			cep:         "",
			expectedErr: "CEP cannot be empty",
		},
		{
			name:        "invalid CEP format",
			cep:         "1234",
			expectedErr: "'1234' does not match the expected CEP format",
		},
		{
			name:        "client returns error",
			cep:         "01310-100",
			mockStatus:  http.StatusInternalServerError,
			mockBody:    `{"message":"internal server error"}`,
			expectedErr: "error when fetching CEP data from source",
		},
		{
			name:        "CEP not found",
			cep:         "00000-000",
			mockStatus:  http.StatusNotFound,
			mockBody:    `{"message":"CEP not found"}`,
			expectedErr: "error when fetching CEP data from source",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Casos que falham antes de chegar ao HTTP não precisam de servidor
			if tt.mockStatus == 0 {
				service := NewCepService(nil)
				_, err := service.GetCep(tt.cep)

				if !strings.Contains(err.Error(), tt.expectedErr) {
					t.Errorf("expected error containing '%s', got '%s'", tt.expectedErr, err.Error())
				}
				return
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				expectedPath := "/api/cep/v2/" + tt.cep
				if r.URL.Path != expectedPath {
					t.Errorf("expected path %s, got %s", expectedPath, r.URL.Path)
				}

				w.WriteHeader(tt.mockStatus)
				w.Write([]byte(tt.mockBody))
			}))
			defer server.Close()

			client := NewBrazilApiHttpClient(&http.Client{}, server.URL)
			service := NewCepService(client)

			result, err := service.GetCep(tt.cep)

			if tt.expectedErr != "" {
				if err == nil {
					t.Fatalf("expected error containing '%s', got nil", tt.expectedErr)
				}
				if !strings.Contains(err.Error(), tt.expectedErr) {
					t.Errorf("expected error containing '%s', got '%s'", tt.expectedErr, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result.Cep != tt.expectedCep {
				t.Errorf("expected CEP %s, got %s", tt.expectedCep, result.Cep)
			}
		})
	}
}
