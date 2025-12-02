package http

type ErrorResponse struct {
	Result bool     `json:"result"`
	Errors []string `json:"errors,omitempty"`
	Error  string   `json:"error,omitempty"`
}
