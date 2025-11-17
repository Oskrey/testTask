package delivery

import (
	"TestTask/internal/domain"
	"context"
	"net/http"

	"github.com/stretchr/testify/mock"
)

// === MockQuestionProvider ===
type MockQuestionProvider struct {
	mock.Mock
}

func (m *MockQuestionProvider) GetQuestions(ctx context.Context) ([]domain.Question, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Question), args.Error(1)
}

func (m *MockQuestionProvider) CreateQuestion(ctx context.Context, q *domain.Question) error {
	args := m.Called(ctx, q)
	return args.Error(0)
}

func (m *MockQuestionProvider) GetQuestion(ctx context.Context, id int) (*domain.Question, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Question), args.Error(1)
}

func (m *MockQuestionProvider) DeleteQuestion(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// === MockAnswerProvider ===
type MockAnswerProvider struct {
	mock.Mock
}

func (m *MockAnswerProvider) CreateAnswer(ctx context.Context, a *domain.Answer) error {
	args := m.Called(ctx, a)
	return args.Error(0)
}

func (m *MockAnswerProvider) GetAnswer(ctx context.Context, id int) (*domain.Answer, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Answer), args.Error(1)
}

func (m *MockAnswerProvider) DeleteAnswer(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// === MockUserProvider ===
type MockUserProvider struct {
	mock.Mock
}

func (m *MockUserProvider) CreateUser(ctx context.Context, u *domain.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

func (m *MockUserProvider) DeleteUser(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// === MockRespondProvider ===
type MockRespondProvider struct {
	mock.Mock
}

func (m *MockRespondProvider) OutputJSON(w http.ResponseWriter, data interface{}) {
	m.Called(w, data)
}

func (m *MockRespondProvider) ErrorBadRequest(w http.ResponseWriter, err error) {
	m.Called(w, err)
}

func (m *MockRespondProvider) ErrorUnauthorized(w http.ResponseWriter, err error) {
	m.Called(w, err)
}

func (m *MockRespondProvider) ErrorForbidden(w http.ResponseWriter, err error) {
	m.Called(w, err)
}

func (m *MockRespondProvider) ErrorConflict(w http.ResponseWriter, err error) {
	m.Called(w, err)
}

func (m *MockRespondProvider) ErrorInternal(w http.ResponseWriter, err error) {
	m.Called(w, err)
}
