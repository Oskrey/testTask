package delivery

import (
	"TestTask/internal/domain"
	"TestTask/internal/logger"
	"github.com/go-chi/chi/v5"
	"net/http"
	"time"

	httpSwagger "github.com/swaggo/http-swagger"
)

func NewChiRouter(controller domain.ControllerProvider) http.Handler {

	r := chi.NewRouter()

	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)

			logger.Log.Infow("request",
				"method", r.Method,
				"path", r.URL.Path,
				"remote", r.RemoteAddr,
				"duration", time.Since(start),
			)
		})
	})
	// === Swagger UI ===
	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Get("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, "docs/swagger.json")
	})

	// === API Routes ===
	// Questions
	r.Route("/questions", func(r chi.Router) {
		r.Get("/", controller.GetQuestionsHandler)    // GET /questions
		r.Post("/", controller.CreateQuestionHandler) // POST /questions

		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", controller.GetQuestionHandler)       // GET /questions/{id}
			r.Delete("/", controller.DeleteQuestionHandler) // DELETE /questions/{id}

			// Answers for question
			r.Post("/answers", controller.CreateAnswerHandler) // POST /questions/{id}/answers
		})
	})

	// Answers
	r.Route("/answers/{id}", func(r chi.Router) {
		r.Get("/", controller.GetAnswerHandler)       // GET /answers/{id}
		r.Delete("/", controller.DeleteAnswerHandler) // DELETE /answers/{id}
	})

	// Users
	r.Route("/users", func(r chi.Router) {
		r.Post("/", controller.CreateUserHandler)       // POST /users
		r.Delete("/{id}", controller.DeleteUserHandler) // DELETE /users/{id}
	})

	return r
}
