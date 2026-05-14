package service

import (
	"context"
	"errors"
	"unicode"

	"github.com/rbonfanti/cep-api/internal/client"
)

var (
	ErrCEPInvalido        = errors.New("cep inválido: deve conter exatamente 8 dígitos numéricos")
	ErrCEPNaoEncontrado   = errors.New("cep não encontrado")
	ErrServicoIndisponivel = errors.New("serviço temporariamente indisponível")
)

type CEPService struct {
	client client.Client
}

func New(c client.Client) *CEPService {
	return &CEPService{client: c}
}

func (s *CEPService) BuscarCEP(ctx context.Context, cep string) (*client.ViaCEPResponse, error) {
	if !cepValido(cep) {
		return nil, ErrCEPInvalido
	}

	resp, err := s.client.BuscarEndereco(ctx, cep)
	if err != nil {
		return nil, ErrServicoIndisponivel
	}

	if resp.Erro {
		return nil, ErrCEPNaoEncontrado
	}

	return resp, nil
}

func cepValido(cep string) bool {
	if len(cep) != 8 {
		return false
	}
	for _, r := range cep {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
