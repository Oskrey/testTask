package Delivery

import (
	"TestTask/internal/domain"
	httpSwagger "github.com/swaggo/http-swagger"
	"net/http"
)

func NewRouter(controller domain.ControllerProvider) *http.ServeMux {
	router := http.NewServeMux()

	router.HandleFunc("GET /swagger/*", httpSwagger.WrapHandler)
	router.HandleFunc("GET /swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, "./docs/swagger.json")
	})

	// Questions
	router.HandleFunc("GET /questions", controller.GetQuestionsHandler)
	router.HandleFunc("POST /questions", controller.CreateQuestionHandler)
	router.HandleFunc("GET /questions/{id}", controller.GetQuestionHandler)
	router.HandleFunc("DELETE /questions/{id}", controller.DeleteQuestionHandler)

	// Answers
	router.HandleFunc("POST /questions/{id}/answers", controller.CreateAnswerHandler)
	router.HandleFunc("GET /answers/{id}", controller.GetAnswerHandler)
	router.HandleFunc("DELETE /answers/{id}", controller.DeleteAnswerHandler)

	// Users
	router.HandleFunc("POST /users", controller.CreateUserHandler)
	router.HandleFunc("GET /users/{id}", controller.DeleteUserHandler)

	return router
}
