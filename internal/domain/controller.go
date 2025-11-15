package domain

import (
	"net/http"
)

type ControllerProvider interface {
	GetQuestionsHandler(w http.ResponseWriter, r *http.Request)
	CreateQuestionHandler(w http.ResponseWriter, r *http.Request)
	GetQuestionHandler(w http.ResponseWriter, r *http.Request)
	DeleteQuestionHandler(w http.ResponseWriter, r *http.Request)

	CreateAnswerHandler(w http.ResponseWriter, r *http.Request)
	GetAnswerHandler(w http.ResponseWriter, r *http.Request)
	DeleteAnswerHandler(w http.ResponseWriter, r *http.Request)

	CreateUserHandler(w http.ResponseWriter, r *http.Request)
	DeleteUserHandler(w http.ResponseWriter, r *http.Request)
}
