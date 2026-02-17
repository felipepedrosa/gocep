# 📦 gocep

> **Projeto de estudos em Go** — desenvolvido por um dev Java/Kotlin explorando o ecossistema Go.

## Sobre o Projeto

`gocep` é um projeto de aprendizado pessoal criado com o objetivo de explorar a linguagem Go na prática. Como desenvolvedor com background em **Java e Kotlin**, este projeto serve como laboratório para entender as diferenças e particularidades de Go, especialmente em relação a:

- Integração com APIs HTTP externas
- Escrita de testes em Go
- Organização de projetos com a estrutura de pacotes idiomática do Go

A aplicação realiza a **consulta de endereços a partir de um CEP** (Código de Endereçamento Postal), consumindo uma API pública e retornando os dados formatados.

## 🎯 Objetivos de Aprendizado

Este projeto foi criado para praticar conceitos fundamentais de Go, com foco em:

- Requisições HTTP com o pacote `net/http`
- Deserialização de JSON com `encoding/json`
- Estrutura de projetos Go (`cmd/` e `internal/`)
- Escrita de testes unitários e de integração com o pacote `testing`
- Tratamento de erros no estilo Go (sem exceções)
- Módulos Go (`go.mod` / `go.sum`)

## 🗂️ Estrutura do Projeto

```
gocep/
├── cmd/
│   └── main.go                          # Ponto de entrada da aplicação
├── internal/
│   ├── cep.go                           # Struct/modelo do domínio CEP
│   ├── cep_client.go                    # Interface do client de CEP
│   ├── cep_service.go                   # Lógica de negócio / serviço
│   ├── cep_service_test.go              # Testes do serviço
│   ├── brazil_api_cep_response.go       # DTO de resposta da BrasilAPI
│   ├── brazil_api_error_response.go     # DTO de resposta de erro da BrasilAPI
│   ├── brazil_api_http_client.go        # Implementação HTTP do client
│   └── brazil_api_http_client_test.go   # Testes do client HTTP
├── go.mod                               # Definição do módulo e dependências
├── go.sum                               # Checksums das dependências
├── LICENSE
└── README.md
```

A estrutura segue a convenção recomendada pela comunidade Go, separando o entrypoint da aplicação (`cmd/`) da lógica interna (`internal/`), o que evita que pacotes externos importem código interno acidentalmente — um conceito bem diferente do que estamos acostumados com visibilidade em Java/Kotlin.

## 🚀 Como Executar

**Pré-requisito:** Go instalado (versão 1.18+)

```bash
# Clone o repositório
git clone https://github.com/felipepedrosa/gocep.git
cd gocep

# Execute a aplicação
go run cmd/main.go -cep 01001-00
```

## 🧪 Testes

```bash
# Com verbose
go test -v ./...
```

## 🔍 Principais Diferenças Notadas (Go vs Java/Kotlin)

| Conceito | Java/Kotlin | Go |
|---|---|---|
| Tratamento de erros | Exceptions (`try/catch`) | Retorno múltiplo `(value, error)` |
| Visibilidade | `public`, `private`, `protected` | Maiúscula = exportado, minúscula = interno |
| Herança/Polimorfismo | Classes e interfaces | Interfaces implícitas e composição |
| Null safety | Nullable types (Kotlin) | Ponteiros e verificação manual |
| Build | Maven/Gradle | `go build` nativo |
| Testes | JUnit / Kotest | Pacote `testing` nativo |

## 📚 Recursos Utilizados

- [Tour of Go](https://go.dev/tour/) — introdução oficial à linguagem
- [BrasilAPI](https://brasilapi.com.br/) — API pública de consulta de CEPs e outros dados brasileiros
- [Effective Go](https://go.dev/doc/effective_go) — boas práticas da linguagem

## ⚠️ Aviso

Este é um **projeto de estudos**, não destinado ao uso em produção. O código pode conter implementações ingênuas ou não otimizadas, que fazem parte do processo de aprendizado.

## 📄 Licença

Distribuído sob a licença [GPL-3.0](LICENSE).