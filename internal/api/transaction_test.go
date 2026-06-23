package api

import (
	"bytes"
	"encoding/json"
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

// Helper setup to initialize router context and mock backends cleanly
func setupTransactionAPIEngine() (*gin.Engine, *TransactionAPI, *database.GormDatabaseMock, func() *gin.Context) {
	gin.SetMode(gin.TestMode)
	myMock := new(database.GormDatabaseMock)

	tokenSrv := service.NewTokenService(myMock)
	transactionSrv := service.NewTransactionService(myMock)
	api := NewTransactionAPI(tokenSrv, transactionSrv)

	router := gin.New()

	var activeContext *gin.Context
	router.Use(func(c *gin.Context) {
		activeContext = c
		c.Next()
	})

	router.Use(func(c *gin.Context) {
		c.Set("currentUser", &model.User{ID: 42, Email: "test@example.com"})
		c.Next()
	})

	getContext := func() *gin.Context {
		return activeContext
	}

	return router, api, myMock, getContext
}

func TestUserIncome_Success(t *testing.T) {
	router, api, myMock, getContext := setupTransactionAPIEngine()

	payload := model.IncomeTransaction{Amount: 500.50}
	body, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/income", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	userAccount := &model.Account{ID: 10, Name: "user_42", Balance: 0.0, Currency: "USD"}
	systemAccount := &model.Account{ID: 20, Name: "user_42_income", Balance: 0.0, Currency: "USD"}

	myMock.On("FindUserAccountByName", mock.Anything, "user_42").Return(userAccount, nil)
	myMock.On("UpdateAccountBalance", mock.Anything, uint(10), float32(500.50)).Return(nil)
	myMock.On("FindUserAccountByName", mock.Anything, "user_42_income").Return(systemAccount, nil)
	myMock.On("UpdateAccountBalance", mock.Anything, uint(20), float32(-500.50)).Return(nil)
	myMock.On("AddTransaction", mock.Anything, mock.Anything).Return(nil)

	router.POST("/income", api.UserIncome)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, getContext().Errors)
	myMock.AssertExpectations(t)
}

func TestUserIncome_AccountNotFound(t *testing.T) {
	router, api, myMock, getContext := setupTransactionAPIEngine()

	payload := model.IncomeTransaction{Amount: 100.0}
	body, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/income", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	myMock.On("FindUserAccountByName", mock.Anything, "user_42").Return((*model.Account)(nil), model.ErrNotFound)

	router.POST("/income", api.UserIncome)
	router.ServeHTTP(w, req)

	ctx := getContext()
	assert.NotEmpty(t, ctx.Errors)

	var apiErr *model.ApiError
	if assert.True(t, errors.As(ctx.Errors.Last().Err, &apiErr)) {
		assert.Equal(t, 404, apiErr.Code)
		assert.Equal(t, "auth", apiErr.Category)
	}
}

func TestPayForCategory_Success(t *testing.T) {
	router, api, myMock, getContext := setupTransactionAPIEngine()

	payload := model.CategoryTransaction{
		Category:    "groceries",
		Description: "weekly shopping",
		Amount:      75.25,
	}
	body, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/category", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	userAccount := &model.Account{ID: 10, Name: "user_42", Balance: 200.0, Currency: "EUR"}
	systemAccount := &model.Account{ID: 30, Name: "user_42_groceries", Balance: 0.0, Currency: "EUR"}

	myMock.On("FindUserAccountByName", mock.Anything, "user_42").Return(userAccount, nil)
	myMock.On("UpdateAccountBalance", mock.Anything, uint(10), float32(124.75)).Return(nil)
	myMock.On("FindUserAccountByName", mock.Anything, "user_42_groceries").Return(systemAccount, nil)
	myMock.On("UpdateAccountBalance", mock.Anything, uint(30), float32(75.25)).Return(nil)
	myMock.On("AddTransaction", mock.Anything, mock.Anything).Return(nil)

	router.POST("/category", api.PayForCategory)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, getContext().Errors)
	myMock.AssertExpectations(t)
}

func TestPayForCategory_InvalidJSON(t *testing.T) {
	router, api, _, _ := setupTransactionAPIEngine()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/category", bytes.NewBufferString("malformed"))
	req.Header.Set("Content-Type", "application/json")

	router.POST("/category", api.PayForCategory)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
