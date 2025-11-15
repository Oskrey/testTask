package main

import (
	"TestTask/internal/Delivery"
	"TestTask/internal/Repository/postrges/gorm"
	"TestTask/internal/usecase"
	"github.com/joho/godotenv"
	"log"
	"net/http"
)

func main() {
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("no .env file found")
	}

	db := gorm.NewRepo()
	userRepo := gorm.NewUserRepo(db)
	answerRepo := gorm.NewAnswerRepo(db)
	questionRepo := gorm.NewQuestionRepo(db, answerRepo)

	userService := usecase.NewUserService(userRepo)
	answerService := usecase.NewAnswerService(answerRepo)
	questionService := usecase.NewQuestionService(questionRepo)

	responder := Delivery.NewResponder()
	controller := Delivery.NewController(questionService, answerService, userService, responder)
	router := Delivery.NewRouter(controller)

	log.Println("Server starting on :8080")
	err := http.ListenAndServe(":8080", router)
	if err != nil {
		println(err)
	}
}
