package service

import (
	"context"
	"stugo/internal/domain"
	"stugo/internal/repository"
)

type UserService struct {
	repo *repository.UserRepo
}

func NewUserService(repo *repository.UserRepo) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) GetUserById(ctx context.Context, userId domain.UserId) (*domain.User, error) {
	user, err := s.repo.FindUserById(ctx, userId)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) CreateUser(ctx context.Context, request *domain.CreateUserRequest) error {
	return s.repo.CreateUser(ctx, request)
}
