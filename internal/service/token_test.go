package service

import (
	"accounting-backend/internal/database"
	"accounting-backend/internal/model"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateUserToken_Success(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	srv := NewTokenService(myMock)
	userID := uint(123)

	myMock.On("AddToken", ctx, mock.MatchedBy(func(token *model.Token) bool {
		hasValidTokenString := len(token.Token) == 32
		hasCorrectUserID := token.UserID == userID
		isExpiringInFuture := token.Expire.After(time.Now())

		return hasValidTokenString && hasCorrectUserID && isExpiringInFuture
	})).Return(nil)

	token, err := srv.CreateUserToken(ctx, userID)

	assert.NoError(t, err)
	assert.NotNil(t, token)
	assert.Equal(t, userID, token.UserID)
	assert.Len(t, token.Token, 32)
	myMock.AssertExpectations(t)
}

func TestCreateUserToken_DatabaseFailure(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	srv := NewTokenService(myMock)

	dbErr := errors.New("database disconnected")
	myMock.On("AddToken", ctx, mock.Anything).Return(dbErr)

	token, err := srv.CreateUserToken(ctx, uint(123))

	assert.ErrorIs(t, err, dbErr)
	assert.Nil(t, token)
	myMock.AssertExpectations(t)
}

func TestFindUserByToken_Success(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	srv := NewTokenService(myMock)
	tokenString := "sample_secure_session_token_string"

	expectedUser := &model.User{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john@example.com",
	}

	myMock.On("FindUserByToken", ctx, mock.MatchedBy(func(t *model.Token) bool {
		return t.Token == tokenString
	})).Return(expectedUser, nil)

	user, err := srv.FindUserByToken(ctx, tokenString)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "john@example.com", user.Email)
	myMock.AssertExpectations(t)
}

func TestFindUserByToken_InvalidOrExpiredToken(t *testing.T) {
	// Arrange
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	srv := NewTokenService(myMock)
	tokenString := "invalid_token"

	lookupErr := errors.New("token not found or expired")
	myMock.On("FindUserByToken", ctx, mock.Anything).Return((*model.User)(nil), lookupErr)

	user, err := srv.FindUserByToken(ctx, tokenString)

	assert.ErrorIs(t, err, lookupErr)
	assert.Nil(t, user)
	myMock.AssertExpectations(t)
}
