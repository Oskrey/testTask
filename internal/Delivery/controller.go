package Delivery

import (
	"TestTask/internal/domain"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type Controller struct {
	questionService domain.QuestionProvider
	answerService   domain.AnswerProvider
	userService     domain.UserProvider
	responder       domain.RespondProvider
}

func NewController(questionService domain.QuestionProvider, answerService domain.AnswerProvider,
	userService domain.UserProvider, responder domain.RespondProvider) domain.ControllerProvider {
	return &Controller{questionService: questionService, answerService: answerService, userService: userService, responder: responder}
}
func (c *Controller) GetQuestionsHandler(w http.ResponseWriter, r *http.Request) {
	questions, err := c.questionService.GetQuestions(r.Context())
	if err != nil {
		c.responder.ErrorInternal(w, err)
		return
	}

	c.responder.OutputJSON(w, &Response{
		Success: true,
		Data:    questions,
	})

}

func (c *Controller) CreateQuestionHandler(w http.ResponseWriter, r *http.Request) {
	var question domain.Question
	err := json.NewDecoder(r.Body).Decode(&question)
	if err != nil {
		c.responder.ErrorBadRequest(w, err)
		return
	}

	err = c.questionService.CreateQuestion(r.Context(), &question)
	if err != nil {
		c.responder.ErrorInternal(w, err)
		return
	}

	c.responder.OutputJSON(w, &Response{
		Success: true,
		Message: "user created",
	})
}

func (c *Controller) GetQuestionHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.responder.ErrorBadRequest(w, fmt.Errorf("wrong id"))
		return
	}

	question, err := c.questionService.GetQuestion(r.Context(), id)
	if err != nil {
		c.responder.ErrorBadRequest(w, err)
		return
	}

	c.responder.OutputJSON(w, &Response{
		Success: true,
		Data:    question,
	})
}

func (c *Controller) DeleteQuestionHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.responder.ErrorBadRequest(w, fmt.Errorf("wrong id"))
		return
	}

	err = c.questionService.DeleteQuestion(r.Context(), id)
	if err != nil {
		c.responder.ErrorBadRequest(w, err)
		return
	}

	c.responder.OutputJSON(w, &Response{
		Success: true,
		Message: "question deleted",
	})
}

func (c *Controller) CreateAnswerHandler(w http.ResponseWriter, r *http.Request) {
	var answer domain.Answer
	err := json.NewDecoder(r.Body).Decode(&answer)
	if err != nil {
		c.responder.ErrorBadRequest(w, err)
		return
	}

	err = c.answerService.CreateAnswer(r.Context(), &answer)
	if err != nil {
		c.responder.ErrorInternal(w, err)
		return
	}

	c.responder.OutputJSON(w, &Response{
		Success: true,
		Message: "answer created",
	})
}

func (c *Controller) GetAnswerHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.responder.ErrorBadRequest(w, fmt.Errorf("wrong id"))
		return
	}

	answer, err := c.answerService.GetAnswer(r.Context(), id)
	if err != nil {
		c.responder.ErrorBadRequest(w, err)
		return
	}

	c.responder.OutputJSON(w, &Response{
		Success: true,
		Data:    answer,
	})
}
func (c *Controller) DeleteAnswerHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.responder.ErrorBadRequest(w, fmt.Errorf("wrong id"))
		return
	}

	err = c.answerService.DeleteAnswer(r.Context(), id)
	if err != nil {
		c.responder.ErrorBadRequest(w, err)
		return
	}

	c.responder.OutputJSON(w, &Response{
		Success: true,
		Message: "answer deleted",
	})
}

func (c *Controller) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var user domain.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		c.responder.ErrorBadRequest(w, err)
		return
	}

	err = c.userService.CreateUser(r.Context(), &user)
	if err != nil {
		c.responder.ErrorInternal(w, err)
		return
	}

	c.responder.OutputJSON(w, &Response{
		Success: true,
		Message: "user created",
	})
}
func (c *Controller) DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.responder.ErrorBadRequest(w, fmt.Errorf("wrong id"))
		return
	}

	err = c.userService.DeleteUser(r.Context(), id)
	if err != nil {
		c.responder.ErrorBadRequest(w, err)
		return
	}

	c.responder.OutputJSON(w, &Response{
		Success: true,
		Message: "user deleted",
	})
}
