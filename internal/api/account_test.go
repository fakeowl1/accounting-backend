package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"accounting-backend/internal/database"
	"accounting-backend/internal/model"
	"accounting-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func setupAccountAPIEngine() (*gin.Engine, *AccountAPI, *database.GormDatabaseMock, func() *gin.Context) {
	gin.SetMode(gin.TestMode)
	myMock := new(database.GormDatabaseMock)

	tokenSrv := service.NewTokenService(myMock)
	accountSrv := service.NewAccountService(myMock)
	api := NewAccountAPI(tokenSrv, accountSrv)

	router := gin.New()

	var activeContext *gin.Context
	router.Use(func(c *gin.Context) {
		activeContext = c
		c.Next()
	})

	router.Use(func(c *gin.Context) {
		c.Set("currentUser", &model.User{ID: 7, Email: "alex@example.com"})
		c.Next()
	})

	getContext := func() *gin.Context {
		return activeContext
	}

	return router, api, myMock, getContext
}

func TestGetAccountDetails_Success(t *testing.T) {
	router, api, myMock, getContext := setupAccountAPIEngine()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/account", nil)

	stubbedAccount := &model.Account{
		ID:       101,
		Name:     "user_7",
		UserID:   7,
		Balance:  1250.00,
		Currency: "USD",
	}

	myMock.On("FindUserAccountByName", mock.Anything, "user_7").Return(stubbedAccount, nil)

	router.POST("/account", api.GetAccountDetails)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, getContext().Errors)
	myMock.AssertExpectations(t)
}

func TestGetAccountDetails_NotFound(t *testing.T) {
	router, api, myMock, getContext := setupAccountAPIEngine()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/account", nil)

	myMock.On("FindUserAccountByName", mock.Anything, "user_7").Return((*model.Account)(nil), model.ErrNotFound)

	router.POST("/account", api.GetAccountDetails)
	router.ServeHTTP(w, req)

	ctx := getContext()
	assert.NotEmpty(t, ctx.Errors)

	var apiErr *model.ApiError
	if assert.True(t, errors.As(ctx.Errors.Last().Err, &apiErr)) {
		assert.Equal(t, 404, apiErr.Code)
		assert.Equal(t, "not-found", apiErr.Category)
	}
	myMock.AssertExpectations(t)
}
