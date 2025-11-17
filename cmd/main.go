package main

import (
	"TestTask/config"
	"TestTask/internal/Repository/postgres/gorm"
	"TestTask/internal/delivery"
	"TestTask/internal/logger"
	"TestTask/internal/usecase"
	"net/http"
)

// @title           TestTask API
// @version         1.0
// @description     API для вопросов, ответов и пользователей
// @host            localhost:8080
// @BasePath        /
func main() {
	config.Load(".env")

	db := gorm.NewRepo()
	userRepo := gorm.NewUserRepo(db)
	answerRepo := gorm.NewAnswerRepo(db)
	questionRepo := gorm.NewQuestionRepo(db, answerRepo)

	userService := usecase.NewUserService(userRepo)
	answerService := usecase.NewAnswerService(answerRepo)
	questionService := usecase.NewQuestionService(questionRepo)

	logger.Init()
	defer logger.Log.Sync()
	responder := delivery.NewResponder()
	controller := delivery.NewController(questionService, answerService, userService, responder)
	router := delivery.NewRouter(controller)
	//router := delivery.NewChiRouter(controller)

	logger.Log.Info("Сервер запущен на :8080")
	err := http.ListenAndServe(":8080", router)
	if err != nil {
		println(err)
	}
}
