package service

import (
	"accounting-backend/internal/model"
	"accounting-backend/internal/utils"
	"context"
)

type UserRepo interface {
	AddUser(ctx context.Context, user *model.User) error
	AddAccount(ctx context.Context, account *model.Account) error
	AddToken(ctx context.Context, token *model.Token) error
	UserExists(ctx context.Context, email string) (bool, error)
	FindUserByEmail(ctx context.Context, email string) (*model.User, error)
	FindUserByToken(ctx context.Context, token *model.Token) (*model.User, error)
}

type UserService struct {
	repo UserRepo
}

func NewUserService(repo UserRepo) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(ctx context.Context,
	firstName string, lastName string,
	email string, password string,
) (*model.User, error) {
	exists, err := s.repo.UserExists(ctx, email)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, model.ErrEmailAlreadyOccupied
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := model.User{
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		PasswordHash: hashedPassword,
	}

	err = s.repo.AddUser(ctx, &user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserService) AuthUser(ctx context.Context, email string, password string) (*model.User, error) {
	user, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	check := utils.CheckPassword(user.PasswordHash, password)
	if check != true {
		return nil, model.ErrInvalidCredentials
	}

	return user, nil
}
