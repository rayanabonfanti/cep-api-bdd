package client

import (
	"encoding/json"
	"strings"
)

// FlexBool aceita tanto bool quanto string "true"/"false" no JSON.
// O ViaCEP às vezes retorna {"erro":"true"} como string em vez de bool.
type FlexBool bool

func (f *FlexBool) UnmarshalJSON(data []byte) error {
	var b bool
	if err := json.Unmarshal(data, &b); err == nil {
		*f = FlexBool(b)
		return nil
	}

	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	*f = FlexBool(strings.EqualFold(s, "true"))
	return nil
}

type ViaCEPResponse struct {
	CEP         string   `json:"cep"`
	Logradouro  string   `json:"logradouro"`
	Complemento string   `json:"complemento"`
	Bairro      string   `json:"bairro"`
	Localidade  string   `json:"localidade"`
	UF          string   `json:"uf"`
	Estado      string   `json:"estado"`
	Regiao      string   `json:"regiao"`
	IBGE        string   `json:"ibge"`
	GIA         string   `json:"gia"`
	DDD         string   `json:"ddd"`
	SIAFI       string   `json:"siafi"`
	Erro        FlexBool `json:"erro"`
}
