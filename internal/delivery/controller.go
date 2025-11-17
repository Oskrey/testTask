package delivery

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

// @Summary      Получить все вопросы
// @Description  Возвращает список всех вопросов
// @Tags         questions
// @Accept       json
// @Produce      json
// @Success      200 {object} Response{data=[]domain.Question}
// @Failure      500 {object} Response
// @Router       /questions [get]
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

// @Summary      Создать вопрос
// @Description  Создаёт новый вопрос
// @Tags         questions
// @Accept       json
// @Produce      json
// @Param        question body QuestionRequest true "Question data"
// @Success      200 {object} Response{message=string}
// @Failure      400 {object} Response
// @Failure      500 {object} Response
// @Router       /questions [post]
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

// @Summary      Получить вопрос по ID
// @Description  Возвращает вопрос по ID
// @Tags         questions
// @Accept       json
// @Produce      json
// @Param        id path int true "Question ID"
// @Success      200 {object} Response{data=domain.Question}
// @Failure      400 {object} Response
// @Router       /questions/{id} [get]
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

// @Summary      Удалить вопрос
// @Description  Удаляет вопрос по ID
// @Tags         questions
// @Accept       json
// @Produce      json
// @Param        id path int true "Question ID"
// @Success      200 {object} Response{message=string}
// @Failure      400 {object} Response
// @Router       /questions/{id} [delete]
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

// @Summary      Создать ответ на вопрос
// @Description  Добавляет новый ответ к указанному вопросу
// @Tags         answers
// @Accept       json
// @Produce      json
// @Param        id     path     int           true  "Question ID"
// @Param        answer body     AnswerRequest true  "Answer data"
// @Success      200    {object} Response     "answer created"
// @Failure      400    {object} Response     "invalid JSON or wrong question_id"
// @Failure      500    {object} Response     "internal server error"
// @Router       /questions/{id}/answers [post]
func (c *Controller) CreateAnswerHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.responder.ErrorBadRequest(w, fmt.Errorf("wrong id"))
		return
	}
	var answer domain.Answer
	err = json.NewDecoder(r.Body).Decode(&answer)
	if err != nil {
		c.responder.ErrorBadRequest(w, err)
		return
	}
	answer.QuestionID = id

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

// @Summary      Получить ответ по ID
// @Description  Возвращает ответ с указанным ID
// @Tags         answers
// @Accept       json
// @Produce      json
// @Param        id  path  int  true  "Answer ID"
// @Success      200 {object} Response{data=domain.Answer}
// @Failure      400 {object} Response "wrong id or answer not found"
// @Router       /answers/{id} [get]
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

// @Summary      Удалить ответ
// @Description  Удаляет ответ по ID
// @Tags         answers
// @Accept       json
// @Produce      json
// @Param        id  path  int  true  "Answer ID"
// @Success      200 {object} Response "answer deleted"
// @Failure      400 {object} Response "wrong id or answer not found"
// @Router       /answers/{id} [delete]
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

// @Summary      Создать пользователя
// @Description  Регистрирует нового пользователя
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user body domain.User true "User data"
// @Success      200 {object} Response "user created"
// @Failure      400 {object} Response "invalid JSON"
// @Failure      500 {object} Response "internal server error"
// @Router       /users [post]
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

// @Summary      Удалить пользователя
// @Description  Удаляет пользователя по ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id  path  int  true  "User ID"
// @Success      200 {object} Response "user deleted"
// @Failure      400 {object} Response "wrong id or user not found"
// @Router       /users/{id} [get]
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
