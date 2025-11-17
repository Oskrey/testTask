package delivery

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type QuestionRequest struct {
	Text string `json:"text,omitempty"`
}

type AnswerRequest struct {
	UserID int    `json:"user_id,omitempty"`
	Text   string `json:"text,omitempty"`
}
