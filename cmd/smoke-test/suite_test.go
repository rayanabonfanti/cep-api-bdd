package smoketest_test

import (
	"os"
	"testing"

	"github.com/cucumber/godog"
	"github.com/rbonfanti/cep-api/cmd/bdd/steps"
)

func TestSmoke(t *testing.T) {
	baseURL := os.Getenv("CEP_API_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	suite := godog.TestSuite{
		Name: "cep-api-smoke",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			steps.Register(sc, baseURL, steps.WithSkipSnapshot())
		},
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../bdd/features"},
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("Smoke test falhou")
	}
}
