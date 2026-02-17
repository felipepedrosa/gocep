package internal

type BrazilApiErrorResponse struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

func (e BrazilApiErrorResponse) Error() string {
	return e.Message
}
