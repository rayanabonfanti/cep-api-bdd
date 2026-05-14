package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/rbonfanti/cep-api/internal/service"
)

type CEPHandler struct {
	service *service.CEPService
}

func New(s *service.CEPService) *CEPHandler {
	return &CEPHandler{service: s}
}

func (h *CEPHandler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /cep/{cep}", h.buscarCEP)
	return mux
}

func (h *CEPHandler) buscarCEP(w http.ResponseWriter, r *http.Request) {
	cep := r.PathValue("cep")
	log.Printf("GET /cep/%s — requisição recebida", cep)

	resp, err := h.service.BuscarCEP(r.Context(), cep)
	if err != nil {
		status := statusDoErro(err)
		log.Printf("GET /cep/%s → %d %s", cep, status, err)
		writeError(w, status, err.Error())
		return
	}

	log.Printf("GET /cep/%s → 200 OK (%s, %s)", cep, resp.Localidade, resp.UF)
	writeJSON(w, http.StatusOK, resp)
}

// statusDoErro mapeia os erros conhecidos do service para o código HTTP correspondente.
func statusDoErro(err error) int {
	switch {
	case errors.Is(err, service.ErrCEPInvalido):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrCEPNaoEncontrado):
		return http.StatusNotFound
	case errors.Is(err, service.ErrServicoIndisponivel):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
