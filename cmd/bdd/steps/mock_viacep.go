package steps

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode"
)

type MockViaCEP struct{}

func NewMockViaCEP() *MockViaCEP {
	return &MockViaCEP{}
}

func (m *MockViaCEP) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// path format: /{cep}/json/
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 1 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	cep := parts[0]

	if len(cep) != 8 || !soDigitos(cep) {
		http.Error(w, "cep inválido", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	switch cep {
	case "00000000", "99999999":
		json.NewEncoder(w).Encode(map[string]any{"erro": true})
	case "01001000":
		json.NewEncoder(w).Encode(stubSaoPaulo())
	case "20040020":
		json.NewEncoder(w).Encode(stubRio())
	case "30130010":
		json.NewEncoder(w).Encode(stubBH())
	default:
		json.NewEncoder(w).Encode(stubGenerico(cep))
	}
}

func soDigitos(s string) bool {
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func stubSaoPaulo() map[string]any {
	return map[string]any{
		"cep":         "01001-000",
		"logradouro":  "Praça da Sé",
		"complemento": "lado ímpar",
		"bairro":      "Sé",
		"localidade":  "São Paulo",
		"uf":          "SP",
		"estado":      "São Paulo",
		"regiao":      "Sudeste",
		"ibge":        "3550308",
		"gia":         "1004",
		"ddd":         "11",
		"siafi":       "7107",
		"erro":        false,
	}
}

func stubRio() map[string]any {
	return map[string]any{
		"cep":         "20040-020",
		"logradouro":  "Avenida Rio Branco",
		"complemento": "de 1 a 399",
		"bairro":      "Centro",
		"localidade":  "Rio de Janeiro",
		"uf":          "RJ",
		"estado":      "Rio de Janeiro",
		"regiao":      "Sudeste",
		"ibge":        "3304557",
		"gia":         "",
		"ddd":         "21",
		"siafi":       "6001",
		"erro":        false,
	}
}

func stubBH() map[string]any {
	return map[string]any{
		"cep":         "30130-010",
		"logradouro":  "Rua da Bahia",
		"complemento": "de 1 a 340",
		"bairro":      "Centro",
		"localidade":  "Belo Horizonte",
		"uf":          "MG",
		"estado":      "Minas Gerais",
		"regiao":      "Sudeste",
		"ibge":        "3106200",
		"gia":         "",
		"ddd":         "31",
		"siafi":       "4123",
		"erro":        false,
	}
}

func stubGenerico(cep string) map[string]any {
	return map[string]any{
		"cep":         cep[:5] + "-" + cep[5:],
		"logradouro":  "Rua Genérica",
		"complemento": "",
		"bairro":      "Bairro Genérico",
		"localidade":  "Cidade Genérica",
		"uf":          "SP",
		"estado":      "São Paulo",
		"regiao":      "Sudeste",
		"ibge":        "0000000",
		"gia":         "",
		"ddd":         "11",
		"siafi":       "0000",
		"erro":        false,
	}
}
