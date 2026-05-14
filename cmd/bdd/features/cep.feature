Feature: Consulta de CEP via API
  Como usuário da API
  Quero consultar endereços pelo CEP
  Para obter informações de logradouro, cidade e estado

  Background:
    Given a API está disponível

  Scenario Outline: CEP válido e existente retorna endereço completo com os dados corretos
    When eu faço GET no endpoint "/cep/<cep>"
    Then o status da resposta deve ser 200
    And o campo "localidade" deve ser "<cidade>"
    And o campo "uf" deve ser "<estado>"
    And a resposta deve bater com o snapshot "<snapshot>"

    Examples:
      | cep      | cidade          | estado | snapshot        |
      | 01001000 | São Paulo       | SP     | cep_sao_paulo   |
      | 20040020 | Rio de Janeiro  | RJ     | cep_rio         |
      | 30130010 | Belo Horizonte  | MG     | cep_bh          |

  Scenario Outline: CEP válido porém inexistente no banco de dados retorna não encontrado
    When eu faço GET no endpoint "/cep/<cep>"
    Then o status da resposta deve ser 404
    And o campo "error" deve ser "cep não encontrado"

    Examples:
      | cep      | descricao                              |
      | 00000000 | CEP reservado inexistente              |
      | 99999999 | CEP fora do range real de CEPs         |

  Scenario Outline: CEP com formato inválido é rejeitado antes de chamar o serviço externo
    When eu faço GET no endpoint "/cep/<cep>"
    Then o status da resposta deve ser 400
    And o campo "error" deve ser "cep inválido: deve conter exatamente 8 dígitos numéricos"

    Examples:
      | cep       | motivo_da_invalidade                    |
      | 1234      | menos de 8 dígitos numéricos            |
      | 123456789 | mais de 8 dígitos numéricos             |
      | abcdefgh  | letras ao invés de dígitos numéricos    |
      | 0100-100  | hífen não é permitido no formato        |
