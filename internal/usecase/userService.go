package usecase

import (
	"TestTask/internal/domain"
	"context"
)

type UserService struct {
	repo domain.UsersRepoProvider
}

func NewUserService(repo domain.UsersRepoProvider) domain.UserProvider {
	return &UserService{repo: repo}
}

func (u *UserService) CreateUser(ctx context.Context, user *domain.User) error {
	return u.repo.CreateUser(ctx, user)
}
func (u *UserService) DeleteUser(ctx context.Context, userID int) error {
	return u.DeleteUser(ctx, userID)
}
