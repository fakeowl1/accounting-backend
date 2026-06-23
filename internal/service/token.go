package service

import (
	"accounting-backend/internal/model"
	"accounting-backend/internal/utils"
	"context"
	"time"
)

type TokenRepo interface {
	AddToken(ctx context.Context, token *model.Token) error
	FindUserByToken(ctx context.Context, token *model.Token) (*model.User, error)
}

type TokenService struct {
	repo TokenRepo
}

func NewTokenService(repo TokenRepo) *TokenService {
	return &TokenService{repo: repo}
}

func (s *TokenService) CreateUserToken(ctx context.Context, userID uint) (*model.Token, error) {
	token, err := utils.GenerateToken(32)
	if err != nil {
		return nil, err
	}

	currentTime := time.Now()
	expire := currentTime.Add(3 * time.Hour)

	tokenModel := model.Token{
		Token:  token,
		UserID: userID,
		Expire: expire,
	}

	err = s.repo.AddToken(ctx, &tokenModel)
	if err != nil {
		return nil, err
	}

	return &tokenModel, nil
}

func (s *TokenService) FindUserByToken(ctx context.Context, token string) (*model.User, error) {
	tokenModel := model.Token{
		Token: token,
	}

	user, err := s.repo.FindUserByToken(ctx, &tokenModel)
	if err != nil {
		return nil, err
	}

	return user, nil
}
