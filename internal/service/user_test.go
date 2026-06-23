package service

import (
	"accounting-backend/internal/database"
	"accounting-backend/internal/model"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

func TestCreateUser_SuccessWhenUserDoesNotExist(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	us := NewUserService(myMock)

	email := "alex@gmail.com"
	password := "qwerty123"

	myMock.On("UserExists", ctx, email).Return(false, nil)

	myMock.On("AddUser", ctx, mock.MatchedBy(func(u *model.User) bool {
		err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
		return u.Email == email && u.FirstName == "Alex" && u.LastName == "M" && err == nil
	})).Return(nil)

	gotUser, gotErr := us.CreateUser(ctx, "Alex", "M", email, password)

	assert.NoError(t, gotErr)
	assert.NotNil(t, gotUser)
	assert.Equal(t, "Alex", gotUser.FirstName)
	assert.Equal(t, "M", gotUser.LastName)
	assert.Equal(t, email, gotUser.Email)

	myMock.AssertExpectations(t)
}

func TestCreateUser_FailsWhenUserAlreadyExists(t *testing.T) {
	ctx := context.Background()
	myMock := new(database.GormDatabaseMock)
	us := NewUserService(myMock)

	email := "alex@gmail.com"

	myMock.On("UserExists", ctx, email).Return(true, nil)

	gotUser, gotErr := us.CreateUser(ctx, "Alex", "M", email, "qwerty123")

	assert.Nil(t, gotUser)
	assert.Error(t, gotErr)

	assert.ErrorIs(t, gotErr, model.ErrEmailAlreadyOccupied)

	myMock.AssertExpectations(t)
}
