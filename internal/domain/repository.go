package domain

import (
	"context"
	"time"
)

type QuestionORM struct {
	Id        int
	Text      string
	CreatedAt time.Time
}

type AnswerORM struct {
	Id         int
	QuestionID int
	UserID     int
	Text       string
	CreatedAt  time.Time
}

type UserORM struct {
	Id   int
	Name string
}

type UsersRepoProvider interface {
	CreateUser(ctx context.Context, user *User) error
	DeleteUser(ctx context.Context, userId int) error
}

type AnswersRepoProvider interface {
	CreateAnswer(ctx context.Context, answers *Answer) error
	DeleteAnswer(ctx context.Context, answerId int) error
	GetAnswer(ctx context.Context, answerId int) (*Answer, error)
	GetAnswers(ctx context.Context, questionId int) ([]Answer, error)
}

type QuestionsRepoProvider interface {
	CreateQuestion(ctx context.Context, question *Question) error
	DeleteQuestion(ctx context.Context, questionId int) error
	GetQuestion(ctx context.Context, questionId int) (*Question, error)
	GetQuestions(ctx context.Context) ([]Question, error)
}
