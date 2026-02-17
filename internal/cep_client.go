package internal

type CepClient interface {
	GetCep(cep string) (*Cep, error)
}
