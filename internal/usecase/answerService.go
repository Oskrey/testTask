package usecase

import (
	"TestTask/internal/domain"
	"context"
)

type AnswerService struct {
	repo domain.AnswersRepoProvider
}

func NewAnswerService(repo domain.AnswersRepoProvider) domain.AnswerProvider {
	return &AnswerService{repo: repo}
}

func (a *AnswerService) CreateAnswer(ctx context.Context, answer *domain.Answer) error {
	return a.repo.CreateAnswer(ctx, answer)
}

func (a *AnswerService) GetAnswer(ctx context.Context, answerID int) (*domain.Answer, error) {
	return a.repo.GetAnswer(ctx, answerID)
}

func (a *AnswerService) DeleteAnswer(ctx context.Context, answerID int) error {
	return a.repo.DeleteAnswer(ctx, answerID)
}
