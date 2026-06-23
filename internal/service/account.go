package service

import (
	"context"
	"fmt"

	"accounting-backend/internal/model"
)

type AccountRepo interface {
	AddAccount(ctx context.Context, account *model.Account) error
	FindUserAccountByName(ctx context.Context, name string) (*model.Account, error)
}

type AccountService struct {
	repo AccountRepo
}

func NewAccountService(repo AccountRepo) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) NewAccount(ctx context.Context, userID uint, currency string) error {
	accountName := fmt.Sprintf("user_%d", userID)
	account := model.Account{
		Name:     accountName,
		UserID:   userID,
		Currency: currency,
	}

	err := s.repo.AddAccount(ctx, &account)
	return err
}

func (s *AccountService) NewCategoryAccount(ctx context.Context, userID uint, currency string, category string) error {
	name := fmt.Sprintf("user_%d_%s", userID, category)
	account := model.Account{
		Name:     name,
		UserID:   userID,
		Currency: currency,
	}

	err := s.repo.AddAccount(ctx, &account)

	return err
}

func (s *AccountService) GetUserAccount(ctx context.Context, UserID uint) (*model.Account, error) {
	name := fmt.Sprintf("user_%d", UserID)
	account, err := s.repo.FindUserAccountByName(ctx, name)
	if err != nil {
		return nil, err
	}

	return account, err
}
