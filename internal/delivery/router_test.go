package delivery

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"TestTask/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRouter_GetQuestions_Success(t *testing.T) {
	qMock := new(MockQuestionProvider)
	rMock := new(MockRespondProvider)

	questions := []domain.Question{
		{Id: 1, Text: "Go?", CreatedAt: time.Now().Truncate(time.Second)},
	}
	qMock.On("GetQuestions", mock.Anything).Return(questions, nil)
	rMock.On("OutputJSON", mock.Anything, mock.MatchedBy(func(resp *Response) bool {
		data := resp.Data.([]domain.Question)
		return resp.Success && len(data) == 1 && data[0].Id == 1
	})).Once()

	router := NewRouter(NewController(qMock, nil, nil, rMock))
	req := httptest.NewRequest("GET", "/questions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp.Success)
	assert.Len(t, resp.Data.([]interface{}), 1)

	qMock.AssertExpectations(t)
	rMock.AssertExpectations(t)
}

func TestRouter_CreateQuestion_Success(t *testing.T) {
	qMock := new(MockQuestionProvider)
	rMock := new(MockRespondProvider)

	input := domain.Question{Text: "New Q"}
	body, _ := json.Marshal(input)

	qMock.On("CreateQuestion", mock.Anything, mock.MatchedBy(func(q *domain.Question) bool {
		return q.Text == "New Q"
	})).Return(nil)
	rMock.On("OutputJSON", mock.Anything, mock.MatchedBy(func(r *Response) bool {
		return r.Success && r.Message == "user created"
	})).Once()

	router := NewRouter(NewController(qMock, nil, nil, rMock))
	req := httptest.NewRequest("POST", "/questions", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	qMock.AssertExpectations(t)
	rMock.AssertExpectations(t)
}

func TestRouter_CreateQuestion_InvalidJSON(t *testing.T) {
	qMock := new(MockQuestionProvider)
	rMock := new(MockRespondProvider)

	rMock.On("ErrorBadRequest", mock.Anything, mock.Anything).Once()

	router := NewRouter(NewController(qMock, nil, nil, rMock))
	req := httptest.NewRequest("POST", "/questions", bytes.NewBufferString(`{invalid`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	rMock.AssertExpectations(t)
}

func TestRouter_GetQuestion_Success(t *testing.T) {
	qMock := new(MockQuestionProvider)
	rMock := new(MockRespondProvider)

	question := &domain.Question{Id: 5, Text: "Found", CreatedAt: time.Now()}
	qMock.On("GetQuestion", mock.Anything, 5).Return(question, nil)
	rMock.On("OutputJSON", mock.Anything, mock.Anything).Once()

	router := NewRouter(NewController(qMock, nil, nil, rMock))
	req := httptest.NewRequest("GET", "/questions/5", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp.Success)
	data := resp.Data.(map[string]interface{})
	assert.Equal(t, float64(5), data["id"])
}

func TestRouter_GetQuestion_InvalidID(t *testing.T) {
	qMock := new(MockQuestionProvider)
	rMock := new(MockRespondProvider)

	rMock.On("ErrorBadRequest", mock.Anything, mock.Anything).Once()

	router := NewRouter(NewController(qMock, nil, nil, rMock))
	req := httptest.NewRequest("GET", "/questions/abc", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	rMock.AssertExpectations(t)
}

func TestRouter_DeleteQuestion_Success(t *testing.T) {
	qMock := new(MockQuestionProvider)
	rMock := new(MockRespondProvider)

	qMock.On("DeleteQuestion", mock.Anything, 3).Return(nil)
	rMock.On("OutputJSON", mock.Anything, mock.MatchedBy(func(r *Response) bool {
		return r.Message == "question deleted"
	})).Once()

	router := NewRouter(NewController(qMock, nil, nil, rMock))
	req := httptest.NewRequest("DELETE", "/questions/3", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	qMock.AssertExpectations(t)
	rMock.AssertExpectations(t)
}

func TestRouter_CreateAnswer_Success(t *testing.T) {
	aMock := new(MockAnswerProvider)
	rMock := new(MockRespondProvider)

	input := domain.Answer{QuestionID: 1, UserID: 10, Text: "Yes"}
	body, _ := json.Marshal(input)

	aMock.On("CreateAnswer", mock.Anything, mock.MatchedBy(func(a *domain.Answer) bool {
		return a.QuestionID == 1 && a.UserID == 10
	})).Return(nil)
	rMock.On("OutputJSON", mock.Anything, mock.MatchedBy(func(r *Response) bool {
		return r.Message == "answer created"
	})).Once()

	router := NewRouter(NewController(nil, aMock, nil, rMock))
	req := httptest.NewRequest("POST", "/questions/1/answers", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	aMock.AssertExpectations(t)
	rMock.AssertExpectations(t)
}

func TestRouter_GetAnswer_Success(t *testing.T) {
	aMock := new(MockAnswerProvider)
	rMock := new(MockRespondProvider)

	answer := &domain.Answer{Id: 7, Text: "No", QuestionID: 1}
	aMock.On("GetAnswer", mock.Anything, 7).Return(answer, nil)
	rMock.On("OutputJSON", mock.Anything, mock.Anything).Once()

	router := NewRouter(NewController(nil, aMock, nil, rMock))
	req := httptest.NewRequest("GET", "/answers/7", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRouter_DeleteAnswer_Success(t *testing.T) {
	aMock := new(MockAnswerProvider)
	rMock := new(MockRespondProvider)

	aMock.On("DeleteAnswer", mock.Anything, 4).Return(nil)
	rMock.On("OutputJSON", mock.Anything, mock.MatchedBy(func(r *Response) bool {
		return r.Message == "answer deleted"
	})).Once()

	router := NewRouter(NewController(nil, aMock, nil, rMock))
	req := httptest.NewRequest("DELETE", "/answers/4", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRouter_CreateUser_Success(t *testing.T) {
	uMock := new(MockUserProvider)
	rMock := new(MockRespondProvider)

	input := domain.User{Name: "Alice"}
	body, _ := json.Marshal(input)

	uMock.On("CreateUser", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
		return u.Name == "Alice"
	})).Return(nil)
	rMock.On("OutputJSON", mock.Anything, mock.MatchedBy(func(r *Response) bool {
		return r.Message == "user created"
	})).Once()

	router := NewRouter(NewController(nil, nil, uMock, rMock))
	req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	uMock.AssertExpectations(t)
	rMock.AssertExpectations(t)
}

func TestRouter_DeleteUser_Success(t *testing.T) {
	uMock := new(MockUserProvider)
	rMock := new(MockRespondProvider)

	uMock.On("DeleteUser", mock.Anything, 2).Return(nil)
	rMock.On("OutputJSON", mock.Anything, mock.MatchedBy(func(r *Response) bool {
		return r.Message == "user deleted"
	})).Once()

	router := NewRouter(NewController(nil, nil, uMock, rMock))
	req := httptest.NewRequest("GET", "/users/2", nil) // ВНИМАНИЕ: в router.go — GET /users/{id} → DeleteUserHandler
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	uMock.AssertExpectations(t)
	rMock.AssertExpectations(t)
}
