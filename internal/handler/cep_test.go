package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rbonfanti/cep-api/internal/client"
	"github.com/rbonfanti/cep-api/internal/service"
)

type mockClient struct {
	resp *client.ViaCEPResponse
	err  error
}

func (m *mockClient) BuscarEndereco(ctx context.Context, cep string) (*client.ViaCEPResponse, error) {
	return m.resp, m.err
}

// novoMux monta o handler completo a partir de um mock do client.
func novoMux(mc *mockClient) *http.ServeMux {
	return New(service.New(mc)).Routes()
}

func TestBuscarCEP_Handler_Sucesso(t *testing.T) {
	mux := novoMux(&mockClient{
		resp: &client.ViaCEPResponse{
			CEP:        "01001000",
			Logradouro: "Praça da Sé",
			Localidade: "São Paulo",
			UF:         "SP",
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/cep/01001000", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status esperado 200, obtido %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type esperado application/json, obtido %q", ct)
	}

	var resultado client.ViaCEPResponse
	if err := json.NewDecoder(w.Body).Decode(&resultado); err != nil {
		t.Fatalf("erro ao decodificar resposta: %v", err)
	}
	if resultado.CEP != "01001000" {
		t.Errorf("CEP esperado 01001000, obtido %q", resultado.CEP)
	}
}

func TestBuscarCEP_Handler_CEPInvalido(t *testing.T) {
	mux := novoMux(&mockClient{})

	req := httptest.NewRequest(http.MethodGet, "/cep/0100", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status esperado 400, obtido %d", w.Code)
	}

	var resultado map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resultado); err != nil {
		t.Fatalf("erro ao decodificar resposta: %v", err)
	}
	esperado := "cep inválido: deve conter exatamente 8 dígitos numéricos"
	if resultado["error"] != esperado {
		t.Errorf("mensagem esperada %q, obtida %q", esperado, resultado["error"])
	}
}

func TestBuscarCEP_Handler_CEPNaoEncontrado(t *testing.T) {
	mux := novoMux(&mockClient{
		resp: &client.ViaCEPResponse{Erro: true},
	})

	req := httptest.NewRequest(http.MethodGet, "/cep/00000000", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("status esperado 404, obtido %d", w.Code)
	}

	var resultado map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resultado); err != nil {
		t.Fatalf("erro ao decodificar resposta: %v", err)
	}
	esperado := "cep não encontrado"
	if resultado["error"] != esperado {
		t.Errorf("mensagem esperada %q, obtida %q", esperado, resultado["error"])
	}
}
