package bdd_test

import (
	"net/http/httptest"
	"testing"

	"github.com/cucumber/godog"
	"github.com/rbonfanti/cep-api/cmd/bdd/steps"
	"github.com/rbonfanti/cep-api/internal/client"
	"github.com/rbonfanti/cep-api/internal/handler"
	"github.com/rbonfanti/cep-api/internal/service"
)

func TestBDD(t *testing.T) {
	mockViaCEP := steps.NewMockViaCEP()
	mockServer := httptest.NewServer(mockViaCEP)
	defer mockServer.Close()

	c := client.NewHTTPClient(mockServer.URL)
	svc := service.New(c)
	h := handler.New(svc)
	appServer := httptest.NewServer(h.Routes())
	defer appServer.Close()

	suite := godog.TestSuite{
		Name: "cep-api",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			steps.Register(sc, appServer.URL)
		},
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"features"},
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("BDD falhou")
	}
}
