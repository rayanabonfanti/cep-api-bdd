package steps

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/cucumber/godog"
)

type CEPSteps struct {
	appURL       string
	snapshotDir  string
	skipSnapshot bool
	response     *http.Response
	body         []byte
}

type Option func(*CEPSteps)

func WithSkipSnapshot() Option {
	return func(s *CEPSteps) { s.skipSnapshot = true }
}

func WithSnapshotDir(dir string) Option {
	return func(s *CEPSteps) { s.snapshotDir = dir }
}

func Register(sc *godog.ScenarioContext, appURL string, opts ...Option) {
	s := &CEPSteps{
		appURL:      appURL,
		snapshotDir: "testdata/snapshots",
	}
	for _, o := range opts {
		o(s)
	}
	sc.Step(`^a API está disponível$`, s.apiDisponivel)
	sc.Step(`^eu faço GET no endpoint "([^"]*)"$`, s.fazGET)
	sc.Step(`^o status da resposta deve ser (\d+)$`, s.verificaStatus)
	sc.Step(`^o campo "([^"]*)" deve ser "([^"]*)"$`, s.verificaCampo)
	sc.Step(`^o campo "([^"]*)" deve estar presente e não vazio$`, s.verificaCampoPresente)
	sc.Step(`^a resposta deve bater com o snapshot "([^"]*)"$`, s.verificaSnapshot)
}

func (s *CEPSteps) apiDisponivel() error {
	return nil
}

func (s *CEPSteps) fazGET(path string) error {
	resp, err := http.Get(s.appURL + path)
	if err != nil {
		return fmt.Errorf("erro ao fazer GET em %s%s: %w", s.appURL, path, err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return fmt.Errorf("erro ao ler body: %w", err)
	}
	s.response = resp
	s.body = body
	return nil
}

func (s *CEPSteps) verificaStatus(expected int) error {
	if s.response == nil {
		return fmt.Errorf("nenhuma resposta disponível")
	}
	if s.response.StatusCode != expected {
		return fmt.Errorf("status esperado %d, obtido %d. Body: %s", expected, s.response.StatusCode, s.body)
	}
	return nil
}

func (s *CEPSteps) bodyComoMapa() (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal(s.body, &m); err != nil {
		return nil, fmt.Errorf("body não é JSON válido: %w. Body: %s", err, s.body)
	}
	return m, nil
}

func (s *CEPSteps) verificaCampo(campo, valorEsperado string) error {
	m, err := s.bodyComoMapa()
	if err != nil {
		return err
	}
	val, ok := m[campo]
	if !ok {
		return fmt.Errorf("campo %q não encontrado no body. Body: %s", campo, s.body)
	}
	if valorObtido := fmt.Sprintf("%v", val); valorObtido != valorEsperado {
		return fmt.Errorf("campo %q: esperado %q, obtido %q", campo, valorEsperado, valorObtido)
	}
	return nil
}

func (s *CEPSteps) verificaCampoPresente(campo string) error {
	m, err := s.bodyComoMapa()
	if err != nil {
		return err
	}
	val, ok := m[campo]
	if !ok {
		return fmt.Errorf("campo %q não encontrado no body. Body: %s", campo, s.body)
	}
	if fmt.Sprintf("%v", val) == "" {
		return fmt.Errorf("campo %q está vazio", campo)
	}
	return nil
}

func (s *CEPSteps) verificaSnapshot(nome string) error {
	if s.skipSnapshot {
		return nil
	}
	snapshotPath := filepath.Join(s.snapshotDir, nome+".json")

	var atual map[string]any
	if err := json.Unmarshal(s.body, &atual); err != nil {
		return fmt.Errorf("body não é JSON válido: %w. Body: %s", err, s.body)
	}

	atualFormatado, err := json.MarshalIndent(atual, "", "  ")
	if err != nil {
		return fmt.Errorf("erro ao formatar JSON atual: %w", err)
	}

	_, statErr := os.Stat(snapshotPath)
	updateSnapshots := os.Getenv("UPDATE_SNAPSHOTS") == "true"

	if os.IsNotExist(statErr) || updateSnapshots {
		if err := os.MkdirAll(s.snapshotDir, 0755); err != nil {
			return fmt.Errorf("erro ao criar diretório de snapshots: %w", err)
		}
		if err := os.WriteFile(snapshotPath, atualFormatado, 0644); err != nil {
			return fmt.Errorf("erro ao salvar snapshot %q: %w", snapshotPath, err)
		}
		return nil
	}

	if statErr != nil {
		return fmt.Errorf("erro ao verificar snapshot %q: %w", snapshotPath, statErr)
	}

	conteudoSalvo, err := os.ReadFile(snapshotPath)
	if err != nil {
		return fmt.Errorf("erro ao ler snapshot %q: %w", snapshotPath, err)
	}

	var esperado map[string]any
	if err := json.Unmarshal(conteudoSalvo, &esperado); err != nil {
		return fmt.Errorf("snapshot %q não é JSON válido: %w", snapshotPath, err)
	}

	atualJSON, _ := json.Marshal(atual)
	esperadoJSON, _ := json.Marshal(esperado)

	if string(atualJSON) != string(esperadoJSON) {
		return fmt.Errorf("snapshot %q diverge.\nEsperado:\n%s\n\nObtido:\n%s",
			nome, string(conteudoSalvo), string(atualFormatado))
	}

	return nil
}
