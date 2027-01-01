package database

import (
	"accounting-backend/internal/model"
	"context"
	"github.com/stretchr/testify/mock"
)

type GormDatabaseMock struct {
	mock.Mock
}

func (gdm *GormDatabaseMock) AddUser(ctx context.Context, user *model.User) error {
	args := gdm.Called(ctx, user)
	return args.Error(0)
}

func (gdm *GormDatabaseMock) AddAccount(ctx context.Context, account *model.Account) error {
	args := gdm.Called(ctx, account)
	return args.Error(0)
}

func (gdm *GormDatabaseMock) AddToken(ctx context.Context, token *model.Token) error {
	args := gdm.Called(ctx, token)
	return args.Error(0)
}

func (gdm *GormDatabaseMock) AddTransaction(ctx context.Context, tx *model.Transaction) error {
	args := gdm.Called(ctx, tx)
	return args.Error(0)
}

func (gdm *GormDatabaseMock) FindUserByEmail(ctx context.Context, email string) (*model.User, error) {
	args := gdm.Called(ctx, email)
	return args.Get(0).(*model.User), args.Error(1)
}

func (gdm *GormDatabaseMock) UserExists(ctx context.Context, email string) (bool, error) {
	args := gdm.Called(ctx, email)
	return args.Bool(0), args.Error(1)
}

func (gdm *GormDatabaseMock) FindUserByToken(ctx context.Context, token *model.Token) (*model.User, error) {
	args := gdm.Called(ctx, token)
	return args.Get(0).(*model.User), args.Error(1)
}

func (gdm *GormDatabaseMock) FindUserAccountByName(ctx context.Context, name string) (*model.Account, error) {
	args := gdm.Called(ctx, name)

	return args.Get(0).(*model.Account), args.Error(1)
}

func (gdm *GormDatabaseMock) UpdateAccountBalance(ctx context.Context, accountId uint, amount float32) error {
	args := gdm.Called(ctx, accountId, amount)
	return args.Error(0)
}

func (gdm *GormDatabaseMock) FindUserTransactions(
	ctx context.Context,
	userId uint, offset int, limit int,
) ([]model.Transaction, error) {
	args := gdm.Called(ctx, userId, offset, limit)

	return args.Get(0).([]model.Transaction), args.Error(1)
}
