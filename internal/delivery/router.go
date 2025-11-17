package delivery

import (
	"TestTask/internal/domain"
	"TestTask/internal/logger"
	httpSwagger "github.com/swaggo/http-swagger"
	"net/http"
	"time"
)

func NewRouter(controller domain.ControllerProvider) http.Handler {
	router := http.NewServeMux()

	router.HandleFunc("GET /swagger/*", httpSwagger.WrapHandler)
	router.HandleFunc("GET /swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, "docs/swagger.json")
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
	router.HandleFunc("DELETE /users/{id}", controller.DeleteUserHandler)

	return loggingMiddleware(router)
}

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lw *loggingResponseWriter) WriteHeader(code int) {
	lw.statusCode = code
	lw.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lw := &loggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(lw, r)

		logger.Log.Infow("request",
			"method", r.Method,
			"path", r.URL.Path,
			"remote", r.RemoteAddr,
			"duration", time.Since(start),
			"status", lw.statusCode,
		)
	})
}
