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

func TestNewAccount_Success(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	s := NewAccountService(myMock)

	// Setup mock expectation
	myMock.On("AddAccount", ctx, mock.MatchedBy(func(a *model.Account) bool {
		return a.Name == "user_5" && a.UserID == 5 && a.Currency == "USD"
	})).Return(nil)

	// Execute action
	err := s.NewAccount(ctx, 5, "USD")

	// Verify results
	assert.NoError(t, err)
	myMock.AssertExpectations(t)
}

func TestNewAccount_DatabaseError(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	s := NewAccountService(myMock)

	// Simulate database failure
	myMock.On("AddAccount", ctx, mock.Anything).Return(errors.New("db connection failed"))

	// Execute action
	err := s.NewAccount(ctx, 5, "USD")

	// Verify results
	assert.Error(t, err)
	myMock.AssertExpectations(t)
}

// --- 2. TEST NEW CATEGORY ACCOUNT ---

func TestNewCategoryAccount_Success(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	s := NewAccountService(myMock)

	// Setup mock expectation for category naming format
	myMock.On("AddAccount", ctx, mock.MatchedBy(func(a *model.Account) bool {
		return a.Name == "user_10_groceries" && a.UserID == 10 && a.Currency == "EUR"
	})).Return(nil)

	// Execute action
	err := s.NewCategoryAccount(ctx, 10, "EUR", "groceries")

	// Verify results
	assert.NoError(t, err)
	myMock.AssertExpectations(t)
}

// --- 3. TEST GET USER ACCOUNT ---

func TestGetUserAccount_Success(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	s := NewAccountService(myMock)
	stubbedAccount := &model.Account{
		Name:     "user_42",
		UserID:   42,
		Currency: "USD",
	}

	// Setup database mock to return our custom account structure
	myMock.On("FindUserAccountByName", ctx, "user_42").Return(stubbedAccount, nil)

	// Execute action
	account, err := s.GetUserAccount(ctx, 42)

	// Verify results
	assert.NoError(t, err)
	assert.Equal(t, "user_42", account.Name)
	assert.Equal(t, uint(42), account.UserID)
	myMock.AssertExpectations(t)
}

func TestGetUserAccount_NotFound(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	s := NewAccountService(myMock)
	// Setup mock to return an explicit nil pointer and a not found error
	myMock.On("FindUserAccountByName", ctx, "user_99").Return((*model.Account)(nil), errors.New("record not found"))

	// Execute action
	account, err := s.GetUserAccount(ctx, 99)

	// Verify results
	assert.Error(t, err)
	assert.Nil(t, account)
	myMock.AssertExpectations(t)
}
