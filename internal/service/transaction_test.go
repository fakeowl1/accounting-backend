package service

import (
	"accounting-backend/internal/database"
	"accounting-backend/internal/model"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestIncomeTransaction_SuccessWithExistingAccounts(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	srv := NewTransactionService(myMock)

	userID := uint(1)
	amount := float32(100.0)

	userAccount := &model.Account{ID: 10, Name: "user_1", Balance: 500.0, Currency: "USD"}
	systemAccount := &model.Account{ID: 20, Name: "user_1_income", Balance: 1000.0, Currency: "USD"}

	myMock.On("FindUserAccountByName", ctx, "user_1").Return(userAccount, nil)
	myMock.On("UpdateAccountBalance", ctx, uint(10), float32(600.0)).Return(nil) // User + 100
	myMock.On("FindUserAccountByName", ctx, "user_1_income").Return(systemAccount, nil)
	myMock.On("UpdateAccountBalance", ctx, uint(20), float32(900.0)).Return(nil) // System - 100

	myMock.On("AddTransaction", ctx, mock.MatchedBy(func(tx *model.Transaction) bool {
		return tx.Category == "income" && len(tx.Transfers) == 2 && tx.Currency == "USD"
	})).Return(nil)

	result, err := srv.IncomeTransaction(ctx, userID, amount)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	myMock.AssertExpectations(t)
}

func TestIncomeTransaction_SuccessCreatesMissingSystemAccount(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	srv := NewTransactionService(myMock)
	userID := uint(2)
	amount := float32(50.0)

	userAccount := &model.Account{ID: 11, Name: "user_2", Balance: 200.0, Currency: "EUR"}

	myMock.On("FindUserAccountByName", ctx, "user_2").Return(userAccount, nil)
	myMock.On("UpdateAccountBalance", ctx, uint(11), float32(250.0)).Return(nil)

	myMock.On("FindUserAccountByName", ctx, "user_2_income").Return((*model.Account)(nil), model.ErrNotFound)

	myMock.On("AddAccount", ctx, mock.MatchedBy(func(a *model.Account) bool {
		return a.Name == "user_2_income" && a.Currency == "EUR"
	})).Return(nil)

	myMock.On("UpdateAccountBalance", ctx, uint(0), float32(-50.0)).Return(nil) // ID is 0 because mock insert doesn't set auto-increment tags
	myMock.On("AddTransaction", ctx, mock.Anything).Return(nil)

	_, err := srv.IncomeTransaction(ctx, userID, amount)

	assert.NoError(t, err)
	myMock.AssertExpectations(t)
}

func TestIncomeTransaction_UserAccountUpdateFailure(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	srv := NewTransactionService(myMock)

	userAccount := &model.Account{ID: 10, Name: "user_1", Balance: 500.0}
	myMock.On("FindUserAccountByName", ctx, "user_1").Return(userAccount, nil)

	myMock.On("UpdateAccountBalance", ctx, uint(10), mock.Anything).Return(errors.New("db storage error"))

	_, err := srv.IncomeTransaction(ctx, uint(1), 100.0)
	assert.Error(t, err)
}

func TestIncomeTransaction_FailsWhenUserAccountNotFound(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	srv := NewTransactionService(myMock)
	myMock.On("FindUserAccountByName", ctx, "user_3").Return((*model.Account)(nil), errors.New("db error"))

	_, err := srv.IncomeTransaction(ctx, uint(3), 100.0)

	assert.Error(t, err)
}

func TestCategoryTransaction_Success(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	srv := NewTransactionService(myMock)
	userID := uint(1)
	amount := float32(30.0)

	userAccount := &model.Account{ID: 10, Name: "user_1", Balance: 500.0, Currency: "USD"}
	systemAccount := &model.Account{ID: 30, Name: "user_1_groceries", Balance: 0.0, Currency: "USD"}

	myMock.On("FindUserAccountByName", ctx, "user_1").Return(userAccount, nil)
	myMock.On("UpdateAccountBalance", ctx, uint(10), float32(470.0)).Return(nil) // User - 30 (Expense)
	myMock.On("FindUserAccountByName", ctx, "user_1_groceries").Return(systemAccount, nil)
	myMock.On("UpdateAccountBalance", ctx, uint(30), float32(30.0)).Return(nil) // System + 30

	myMock.On("AddTransaction", ctx, mock.MatchedBy(func(tx *model.Transaction) bool {
		return tx.Category == "groceries" && tx.Description == "Dinner items"
	})).Return(nil)

	result, err := srv.CategoryTransaction(ctx, userID, "groceries", "Dinner items", amount)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	myMock.AssertExpectations(t)
}

func TestCategoryTransaction_FailsOnBalanceUpdateError(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	srv := NewTransactionService(myMock)

	userAccount := &model.Account{ID: 10, Name: "user_1", Balance: 500.0, Currency: "USD"}

	myMock.On("FindUserAccountByName", ctx, "user_1").Return(userAccount, nil)
	myMock.On("UpdateAccountBalance", ctx, mock.Anything, mock.Anything).Return(errors.New("write timeout"))

	_, err := srv.CategoryTransaction(ctx, uint(1), "rent", "Monthly rent", 1000.0)

	assert.Error(t, err)
}
