package service

import (
	"context"
	"errors"
	"testing"

	"github.com/rbonfanti/cep-api/internal/client"
)

type mockClient struct {
	resp *client.ViaCEPResponse
	err  error
}

func (m *mockClient) BuscarEndereco(ctx context.Context, cep string) (*client.ViaCEPResponse, error) {
	return m.resp, m.err
}

func TestBuscarCEP_Sucesso(t *testing.T) {
	esperado := &client.ViaCEPResponse{
		CEP:        "01001000",
		Logradouro: "Praça da Sé",
		Localidade: "São Paulo",
		UF:         "SP",
	}
	svc := New(&mockClient{resp: esperado})

	resultado, err := svc.BuscarCEP(context.Background(), "01001000")
	if err != nil {
		t.Fatalf("esperado sem erro, obtido: %v", err)
	}
	if resultado.CEP != esperado.CEP {
		t.Errorf("CEP esperado %q, obtido %q", esperado.CEP, resultado.CEP)
	}
}

func TestBuscarCEP_CEPNaoEncontrado(t *testing.T) {
	svc := New(&mockClient{resp: &client.ViaCEPResponse{Erro: true}})

	_, err := svc.BuscarCEP(context.Background(), "00000000")
	if !errors.Is(err, ErrCEPNaoEncontrado) {
		t.Errorf("esperado ErrCEPNaoEncontrado, obtido %v", err)
	}
}

func TestBuscarCEP_FormatosInvalidos(t *testing.T) {
	casos := []struct {
		nome string
		cep  string
	}{
		{"menos de 8 dígitos", "0100100"},
		{"mais de 8 dígitos", "010010001"},
		{"com letras", "0100100a"},
		{"com hífen", "01001-000"},
		{"vazio", ""},
	}

	svc := New(&mockClient{})

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := svc.BuscarCEP(context.Background(), c.cep)
			if !errors.Is(err, ErrCEPInvalido) {
				t.Errorf("esperado ErrCEPInvalido, obtido %v", err)
			}
		})
	}
}

func TestBuscarCEP_ErroNoServico(t *testing.T) {
	svc := New(&mockClient{err: errors.New("timeout")})

	_, err := svc.BuscarCEP(context.Background(), "01001000")
	if !errors.Is(err, ErrServicoIndisponivel) {
		t.Errorf("esperado ErrServicoIndisponivel, obtido %v", err)
	}
}
