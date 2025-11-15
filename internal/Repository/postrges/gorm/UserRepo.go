package gorm

import (
	"TestTask/internal/domain"
	"context"
	"gorm.io/gorm"
)

type UserRepo struct {
	database *gorm.DB
}

func NewUserRepo(database *gorm.DB) domain.UsersRepoProvider {
	return &UserRepo{database: database}
}

func (u *UserRepo) toORM(user *domain.User) *domain.UserORM {
	return &domain.UserORM{
		Id:   user.Id,
		Name: user.Name,
	}
}
func (u *UserRepo) fromORM(user *domain.UserORM) *domain.User {
	return &domain.User{
		Id:   user.Id,
		Name: user.Name,
	}
}
func (u *UserRepo) CreateUser(ctx context.Context, user *domain.User) error {
	result := u.database.Create(u.toORM(user))
	return result.Error
}

func (u *UserRepo) DeleteUser(ctx context.Context, userId int) error {
	result := u.database.Delete(&domain.UserORM{}, userId)
	return result.Error
}
