package gorm

import (
	"TestTask/internal/domain"
	"context"
	"gorm.io/gorm"
)

type QuestionRepo struct {
	database *gorm.DB
	answers  domain.AnswersRepoProvider
}

func NewQuestionRepo(database *gorm.DB, answers domain.AnswersRepoProvider) domain.QuestionsRepoProvider {
	return &QuestionRepo{database: database, answers: answers}
}

func (q *QuestionRepo) toORM(question *domain.Question) *domain.QuestionORM {
	return &domain.QuestionORM{
		Id:        question.Id,
		Text:      question.Text,
		CreatedAt: question.CreatedAt,
	}
}

func (q *QuestionRepo) fromORM(question *domain.QuestionORM) *domain.Question {
	return &domain.Question{
		Id:        question.Id,
		Text:      question.Text,
		CreatedAt: question.CreatedAt,
	}
}

func (q *QuestionRepo) CreateQuestion(ctx context.Context, question *domain.Question) error {
	result := q.database.WithContext(ctx).Create(q.toORM(question))
	return result.Error
}

func (q *QuestionRepo) DeleteQuestion(ctx context.Context, questionId int) error {
	result := q.database.WithContext(ctx).Delete(&domain.QuestionORM{}, questionId)
	return result.Error
}

func (q *QuestionRepo) GetQuestion(ctx context.Context, questionId int) (*domain.Question, error) {
	var question domain.QuestionORM
	result := q.database.WithContext(ctx).First(&question, questionId)

	dQuestion := q.fromORM(&question)
	answers, err := q.answers.GetAnswers(ctx, dQuestion.Id)
	if err != nil {
		return nil, err
	}
	dQuestion.Answers = answers

	return dQuestion, result.Error
}

func (q *QuestionRepo) GetQuestions(ctx context.Context) ([]domain.Question, error) {
	var questions []domain.QuestionORM
	result := q.database.WithContext(ctx).Find(&questions)

	newQuestions := make([]domain.Question, 0, len(questions))
	if result.Error == nil {
		for _, question := range questions {
			newQuestions = append(newQuestions, *q.fromORM(&question))
		}
	}

	for i := range newQuestions {
		answers, err := q.answers.GetAnswers(ctx, questions[i].Id)
		if err != nil {
			return nil, err
		}
		newQuestions[i].Answers = answers
	}

	return newQuestions, result.Error
}
