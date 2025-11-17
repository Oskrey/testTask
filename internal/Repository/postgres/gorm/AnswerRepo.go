package gorm

import (
	"TestTask/internal/domain"
	"context"
	"gorm.io/gorm"
)

type AnswerRepo struct {
	database *gorm.DB
}

func NewAnswerRepo(database *gorm.DB) domain.AnswersRepoProvider {
	return &AnswerRepo{database: database}
}

func (a *AnswerRepo) toORM(answer *domain.Answer) *domain.AnswerORM {
	return &domain.AnswerORM{
		Id:         answer.Id,
		QuestionID: answer.QuestionID,
		UserID:     answer.UserID,
		Text:       answer.Text,
		CreatedAt:  answer.CreatedAt,
	}
}

func (a *AnswerRepo) fromORM(answer *domain.AnswerORM) *domain.Answer {
	return &domain.Answer{
		Id:         answer.Id,
		QuestionID: answer.QuestionID,
		UserID:     answer.UserID,
		Text:       answer.Text,
		CreatedAt:  answer.CreatedAt,
	}
}

func (a *AnswerRepo) CreateAnswer(ctx context.Context, answer *domain.Answer) error {
	user := a.database.WithContext(ctx).Create(a.toORM(answer))
	return user.Error
}

func (a *AnswerRepo) DeleteAnswer(ctx context.Context, answerId int) error {
	result := a.database.WithContext(ctx).Delete(&domain.AnswerORM{}, answerId)
	return result.Error
}

func (a *AnswerRepo) GetAnswer(ctx context.Context, answerId int) (*domain.Answer, error) {
	var answer domain.AnswerORM
	result := a.database.WithContext(ctx).First(&answer, answerId)
	return a.fromORM(&answer), result.Error
}

func (a *AnswerRepo) GetAnswers(ctx context.Context, questionId int) ([]domain.Answer, error) {
	var answers []domain.AnswerORM
	result := a.database.WithContext(ctx).Where("question_id = ?", questionId).Find(&answers)

	newAnswers := make([]domain.Answer, 0, len(answers))
	if result.Error == nil {
		for _, answer := range answers {
			newAnswers = append(newAnswers, *a.fromORM(&answer))
		}
	}

	return newAnswers, result.Error
}
