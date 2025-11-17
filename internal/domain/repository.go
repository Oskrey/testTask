package domain

import (
	"context"
	"time"
)

type QuestionORM struct {
	Id        int       `gorm:"column:id;primaryKey"`
	Text      string    `gorm:"column:text;not null"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (QuestionORM) TableName() string {
	return "questions"
}

type AnswerORM struct {
	Id         int       `gorm:"primaryKey;column:id"`
	QuestionID int       `gorm:"column:question_id;index"`
	UserID     int       `gorm:"column:user_id;index"`
	Text       string    `gorm:"column:text;not null"`
	CreatedAt  time.Time `gorm:"column:created_at"`
}

func (AnswerORM) TableName() string {
	return "answers"
}

type UserORM struct {
	Id   int    `gorm:"primaryKey;column:id"`
	Name string `gorm:"column:name;not null"`
}

func (UserORM) TableName() string {
	return "users"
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
