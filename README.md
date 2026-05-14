# CEP API

API REST em Go puro para consulta de endereços a partir de CEPs brasileiros, integrando com o serviço público [ViaCEP](https://viacep.com.br).

Nenhum framework web é utilizado — apenas a stdlib do Go e o [godog](https://github.com/cucumber/godog) para testes BDD.

---

## O que é BDD

**Behavior-Driven Development** (BDD) é uma prática de desenvolvimento em que os comportamentos esperados do sistema são descritos em linguagem natural, usando a sintaxe **Gherkin** (`Given / When / Then`), antes ou junto com a implementação.

O ciclo é:

1. **Red** — Escreva um cenário Gherkin que descreve um comportamento. O teste falha porque o código ainda não existe.
2. **Green** — Implemente o mínimo necessário para o cenário passar.
3. **Refactor** — Melhore o código mantendo todos os cenários verdes.

A vantagem é que os arquivos `.feature` funcionam simultaneamente como documentação viva e como testes automatizados. Qualquer pessoa — inclusive não-desenvolvedores — consegue ler e entender o que a API deve fazer.

---

## Scenario Outlines

Um `Scenario Outline` permite parametrizar um único cenário para múltiplas entradas de dados, evitando repetição.

```gherkin
Scenario Outline: CEP válido retorna endereço correto
  When eu faço GET no endpoint "/cep/<cep>"
  Then o status da resposta deve ser 200
  And o campo "localidade" deve ser "<cidade>"

  Examples:
    | cep      | cidade          |
    | 01001000 | São Paulo       |
    | 20040020 | Rio de Janeiro  |
```

Os `<campos>` entre colchetes angulares no título e nos steps são substituídos pelos valores de cada linha da tabela `Examples:` na execução. O resultado são cenários independentes, um por linha — cada um com seu próprio nome e rastreabilidade no relatório de testes.

---

## Campos dinâmicos nos step definitions

Quando o Gherkin tem um valor variável — como o CEP na linha `eu faço GET no endpoint "/cep/<cep>"` — o godog usa **regex capture groups** para extrair esse valor e passá-lo como parâmetro para a função Go correspondente.

Exemplo no step definition:

```go
sc.Step(`^eu faço GET no endpoint "([^"]*)"$`, s.fazGET)

func (s *CEPSteps) fazGET(path string) error {
    resp, err := http.Get(s.appURL + path)
    // ...
}
```

O trecho `([^"]*)` captura qualquer string entre aspas duplas. O godog injeta o valor capturado como argumento na função. Para cada linha de `Examples:`, o valor de `<cep>` é substituído em `/cep/<cep>` antes de ser passado ao step.

---

## Snapshots (golden files)

Em vez de manter JSONs esperados escritos manualmente — sujeitos a erros de digitação e desatualização — este projeto usa **snapshots gerados automaticamente**.

**Como funciona:**

- Na primeira execução de `make bdd`, para cada cenário com `a resposta deve bater com o snapshot "nome"`, o body da resposta é salvo em `cmd/bdd/testdata/snapshots/nome.json`.
- Nas execuções seguintes, o body atual é comparado com o arquivo salvo. Se divergir, o teste falha com um diff legível.
- Para atualizar os snapshots (ex: após uma mudança intencional no contrato), basta rodar `make update-snapshots`.

**Por que isso é melhor que JSON manual:**

- O dado esperado **emerge do comportamento real** da aplicação — não de uma suposição.
- Atualizações no contrato são aplicadas com um único comando, sem risco de divergência entre teste e implementação.
- O diff no caso de falha aponta exatamente o que mudou.

Os arquivos de snapshot ficam em `cmd/bdd/testdata/snapshots/` e devem ser versionados no git para que o CI compare contra eles.

---

## BDD com mock vs Smoke Test

| Aspecto                  | BDD (`make bdd`)                          | Smoke Test (`make smoke-test`)          |
|--------------------------|-------------------------------------------|-----------------------------------------|
| Propósito                | Verificar comportamento da lógica interna | Verificar que o ambiente está no ar     |
| Feature file             | `cmd/bdd/features/cep.feature`            | Mesmo — reutiliza `bdd/features/`       |
| Step definitions         | `cmd/bdd/steps/`                          | Mesmo — reutiliza `bdd/steps/`          |
| Requer app rodando?      | Não — sobe servidores internamente        | Sim — requer `make run` em paralelo     |
| Chama ViaCEP real?       | Não — usa mock determinístico             | Sim — chama `viacep.com.br` de verdade  |
| Snapshots                | Gera e compara golden files               | Pulados (`WithSkipSnapshot`)            |
| Velocidade               | Milissegundos                             | Segundos (depende da rede)              |
| Quando usar              | A cada commit, CI/CD                      | Após deploy, validação de ambiente      |

---

## Estrutura do projeto

```
cep-api/
├── cmd/
│   ├── api/
│   │   └── main.go                    # Ponto de entrada da API
│   ├── bdd/
│   │   ├── suite_test.go              # Orquestrador do BDD: sobe mock + app via httptest
│   │   ├── features/
│   │   │   └── cep.feature            # Cenários Gherkin (compartilhado com smoke-test)
│   │   ├── steps/
│   │   │   ├── mock_viacep.go         # Mock do ViaCEP como http.Handler
│   │   │   └── cep_steps.go           # Step definitions + lógica de snapshot (compartilhado)
│   │   └── testdata/
│   │       └── snapshots/             # Arquivos JSON gerados automaticamente
│   └── smoke-test/
│       └── suite_test.go              # Orquestrador do smoke test — reutiliza bdd/features e bdd/steps
├── internal/
│   ├── client/
│   │   ├── model.go                   # Struct ViaCEPResponse
│   │   └── viacep.go                  # Interface Client + HTTPClient
│   ├── handler/
│   │   ├── cep.go                     # Handler HTTP + roteamento
│   │   └── cep_test.go                # Testes unitários do handler
│   └── service/
│       ├── cep.go                     # Regras de negócio + validação de CEP
│       └── cep_test.go                # Testes unitários do service
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

---

## Como rodar

### Pré-requisitos

- Go 1.25+
- Conexão com internet (apenas para smoke tests)

### Passo a passo completo

Para rodar tudo de uma vez (unit tests + BDD + smoke test com app iniciada automaticamente):

```bash
make all
```

Para rodar cada etapa individualmente, siga a sequência:

```bash
# 1. Testes unitários — rápido, sem dependências externas
make test

# 2. Testes BDD — sem precisar de app rodando
make bdd

# 3. Sobe a API (em um terminal separado)
make run

# 4. Smoke tests — em outro terminal, enquanto a API está rodando
make smoke-test
```

---

### Testes unitários

Testa as camadas `service` e `handler` isoladamente com mocks:

```bash
make test
```

### Testes BDD

Sobe a aplicação internamente com um mock do ViaCEP. Não requer nenhum processo externo rodando:

```bash
make bdd
```

Na primeira execução, os snapshots são gerados automaticamente em `cmd/bdd/testdata/snapshots/`. Para regenerar após uma mudança intencional no contrato:

```bash
make update-snapshots
```

### Subir a API localmente

```bash
make run
```

A API ficará disponível em `http://localhost:8080`. Por padrão, usa `https://viacep.com.br/ws` como backend. Para apontar para outra URL:

```bash
VIACEP_BASE_URL=http://outro-servico make run
```

### Smoke tests

Com a API rodando em outro terminal (`make run`), execute:

```bash
make smoke-test
```

Para apontar para um ambiente diferente (staging, produção):

```bash
CEP_API_URL=https://meu-ambiente.exemplo.com make smoke-test
```

---

## Endpoints

### `GET /cep/{cep}`

Busca o endereço correspondente ao CEP informado.

**Parâmetros:**

| Campo | Tipo   | Descrição                          |
|-------|--------|------------------------------------|
| `cep` | string | CEP com exatamente 8 dígitos numéricos, sem hífen |

**Respostas:**

| Status | Situação                        | Exemplo do body                                              |
|--------|---------------------------------|--------------------------------------------------------------|
| 200    | CEP encontrado                  | `{"cep":"01001-000","logradouro":"Praça da Sé",...}`         |
| 400    | Formato de CEP inválido         | `{"error":"cep inválido: deve conter exatamente 8 dígitos numéricos"}` |
| 404    | CEP não existe na base          | `{"error":"cep não encontrado"}`                             |
| 503    | ViaCEP indisponível             | `{"error":"serviço temporariamente indisponível"}`           |
