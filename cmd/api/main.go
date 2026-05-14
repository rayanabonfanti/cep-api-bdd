package main

import (
	"log"
	"net/http"
	"os"

	"github.com/rbonfanti/cep-api/internal/client"
	"github.com/rbonfanti/cep-api/internal/handler"
	"github.com/rbonfanti/cep-api/internal/service"
)

func main() {
	baseURL := os.Getenv("VIACEP_BASE_URL")
	if baseURL == "" {
		baseURL = "https://viacep.com.br/ws"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	c := client.NewHTTPClient(baseURL)
	svc := service.New(c)
	h := handler.New(svc)
	mux := h.Routes()

	log.Printf("servidor iniciado na porta %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("erro ao iniciar servidor: %v", err)
	}
}
