package domain

import (
	"context"
	"time"
)

type Question struct {
	Id        int       `json:"id,omitempty"`
	Text      string    `json:"text,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	Answers   []Answer  `json:"answers,omitempty"`
}

type QuestionProvider interface {
	GetQuestions(ctx context.Context) ([]Question, error)
	CreateQuestion(ctx context.Context, question *Question) error
	GetQuestion(ctx context.Context, id int) (*Question, error)
	DeleteQuestion(ctx context.Context, id int) error
}

type Answer struct {
	Id         int       `json:"id,omitempty"`
	QuestionID int       `json:"question_id,omitempty"`
	UserID     int       `json:"user_id,omitempty"`
	Text       string    `json:"text,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type AnswerProvider interface {
	CreateAnswer(ctx context.Context, answer *Answer) error
	GetAnswer(ctx context.Context, answerID int) (*Answer, error)
	DeleteAnswer(ctx context.Context, answerID int) error
}

type User struct {
	Id   int    `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type UserProvider interface {
	CreateUser(ctx context.Context, user *User) error
	DeleteUser(ctx context.Context, userID int) error
}
