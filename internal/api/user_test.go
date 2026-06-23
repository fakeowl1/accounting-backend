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

// setupUserAPIEngine builds the router and yields a function to extract the real request context
func setupUserAPIEngine() (*gin.Engine, *UserAPI, *database.GormDatabaseMock, func() *gin.Context) {
	gin.SetMode(gin.TestMode)
	myMock := new(database.GormDatabaseMock)

	userSrv := service.NewUserService(myMock)
	tokenSrv := service.NewTokenService(myMock)
	accountSrv := service.NewAccountService(myMock)
	api := NewUserAPI(userSrv, tokenSrv, accountSrv)

	router := gin.New()

	// This helper middleware intercepts and saves the exact context Gin executed
	var activeContext *gin.Context
	router.Use(func(c *gin.Context) {
		activeContext = c
		c.Next()
	})

	getContext := func() *gin.Context {
		return activeContext
	}

	return router, api, myMock, getContext
}

// --- 1. REGISTER USER ENDPOINT TESTS ---

func TestRegisterUser_Success(t *testing.T) {
	router, api, myMock, getContext := setupUserAPIEngine()

	payload := model.CreateUser{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Password:  "password123",
		Currency:  "USD",
	}
	body, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/users/signUp", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	myMock.On("UserExists", mock.Anything, payload.Email).Return(false, nil)
	myMock.On("AddUser", mock.Anything, mock.Anything).Return(nil)
	myMock.On("AddToken", mock.Anything, mock.Anything).Return(nil)
	myMock.On("AddAccount", mock.Anything, mock.Anything).Return(nil)

	router.POST("/users/signUp", api.RegisterUser)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, getContext().Errors)
	myMock.AssertExpectations(t)
}

func TestRegisterUser_ValidationError(t *testing.T) {
	router, api, _, getContext := setupUserAPIEngine()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/users/signUp", bytes.NewBufferString("{")) // Malformed JSON
	req.Header.Set("Content-Type", "application/json")

	router.POST("/users/signUp", api.RegisterUser)
	router.ServeHTTP(w, req)

	ctx := getContext()
	assert.NotNil(t, ctx, "Context should have been captured")
	assert.NotEmpty(t, ctx.Errors, "Expected validation errors to be captured via c.Error()")

	var apiErr *model.ApiError
	if assert.True(t, errors.As(ctx.Errors.Last().Err, &apiErr)) {
		assert.Equal(t, 422, apiErr.Code)
		assert.Equal(t, "validation", apiErr.Category)
	}
}

func TestRegisterUser_ConflictEmailAlreadyOccupied(t *testing.T) {
	router, api, myMock, getContext := setupUserAPIEngine()

	payload := model.CreateUser{
		FirstName: "Alex",
		LastName:  "M",
		Email:     "taken@example.com",
		Password:  "123",
		Currency:  "USD",
	}
	body, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/users/signUp", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	myMock.On("UserExists", mock.Anything, payload.Email).Return(true, nil)

	router.POST("/users/signUp", api.RegisterUser)
	router.ServeHTTP(w, req)

	ctx := getContext()
	assert.NotNil(t, ctx)
	assert.NotEmpty(t, ctx.Errors)

	var apiErr *model.ApiError
	if assert.True(t, errors.As(ctx.Errors.Last().Err, &apiErr)) {
		assert.Equal(t, 409, apiErr.Code)
		assert.Equal(t, "auth", apiErr.Category)
	}
	myMock.AssertExpectations(t)
}

func TestAuthUser_ValidationError(t *testing.T) {
	router, api, _, getContext := setupUserAPIEngine()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/users/login", bytes.NewBufferString("{bad-json"))
	req.Header.Set("Content-Type", "application/json")

	router.POST("/users/login", api.AuthUser)
	router.ServeHTTP(w, req)

	ctx := getContext()
	assert.NotEmpty(t, ctx.Errors)
	var apiErr *model.ApiError
	if assert.True(t, errors.As(ctx.Errors.Last().Err, &apiErr)) {
		assert.Equal(t, 422, apiErr.Code)
	}
}
