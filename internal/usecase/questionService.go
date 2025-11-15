package usecase

import (
	"TestTask/internal/domain"
	"context"
)

type QuestionService struct {
	repo domain.QuestionsRepoProvider
}

func NewQuestionService(repo domain.QuestionsRepoProvider) domain.QuestionProvider {
	return &QuestionService{repo: repo}
}

func (q *QuestionService) GetQuestions(ctx context.Context) ([]domain.Question, error) {
	return q.repo.GetQuestions(ctx)
}

func (q *QuestionService) CreateQuestion(ctx context.Context, question *domain.Question) error {
	return q.repo.CreateQuestion(ctx, question)
}

func (q *QuestionService) GetQuestion(ctx context.Context, id int) (*domain.Question, error) {
	return q.repo.GetQuestion(ctx, id)
}
func (q *QuestionService) DeleteQuestion(ctx context.Context, id int) error {
	return q.repo.DeleteQuestion(ctx, id)
}
