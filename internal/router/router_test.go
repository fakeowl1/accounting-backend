package routers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"accounting-backend/internal/database"
	"accounting-backend/internal/model"
	"accounting-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- 1. ROUTER SYSTEM INITIALIZATION TEST ---

func TestRouter_Initialization(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Passing a zero-value pointer completely avoids private unexported field issues
	// and cleanly satisfies the structural type requirement of the Router function.
	blankDB := &database.GormDatabase{}

	r := Router(blankDB)

	assert.NotNil(t, r)
	assert.NotEmpty(t, r.Routes())
}

func TestSwaggerRootRedirectsToUI(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := Router(&database.GormDatabase{})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/swagger", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusMovedPermanently, w.Code)
	assert.Equal(t, "/swagger/index.html", w.Header().Get("Location"))
}

// --- 2. MIDDLEWARE LOGIC TESTS ---

func TestErrorHandler_ApiErrorMapping(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ErrorHandler())

	// Route that injects a specific *model.ApiError into Gin context
	r.GET("/test-api-error", func(c *gin.Context) {
		baseErr := errors.New("something went wrong")
		apiErr := model.NewApiError(baseErr, http.StatusConflict, "auth")
		c.Error(apiErr)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test-api-error", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestErrorHandler_FallbackInternalServerError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ErrorHandler())

	// Route that injects a standard, unmapped system error
	r.GET("/test-random-error", func(c *gin.Context) {
		c.Error(errors.New("raw unhandled database crash"))
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test-random-error", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Internal Server Error")
}

func TestAuthMiddleware_MissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	myMock := new(database.GormDatabaseMock)
	tokenSrv := service.NewTokenService(myMock)

	r := gin.New()
	r.Use(AuthMiddleware(tokenSrv))
	r.GET("/protected", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil) // Request lacks the x-token header
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "API token required")
}

func TestAuthMiddleware_ExpiredOrInvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	myMock := new(database.GormDatabaseMock)
	tokenSrv := service.NewTokenService(myMock)

	r := gin.New()
	r.Use(AuthMiddleware(tokenSrv))
	r.GET("/protected", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Setup Step 1: FindToken executes and returns an intermediate token footprint
	stubbedToken := &model.Token{Token: "bad-token-123"}
	myMock.On("FindToken", mock.Anything, "bad-token-123").Return(stubbedToken, nil)

	// FIXED: Use mock.Anything on the second param to ignore dynamic inner property mutations (like UserID)
	myMock.On("FindUserByToken", mock.Anything, mock.Anything).Return((*model.User)(nil), errors.New("token mismatch or expired"))

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("x-token", "bad-token-123")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid or expired token")
}

func TestAuthMiddleware_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	myMock := new(database.GormDatabaseMock)
	tokenSrv := service.NewTokenService(myMock)

	r := gin.New()
	r.Use(AuthMiddleware(tokenSrv))
	r.GET("/protected", func(c *gin.Context) {
		currentUser, exists := c.Get("currentUser")
		if exists {
			user := currentUser.(*model.User)
			c.JSON(http.StatusOK, gin.H{"user_id": user.ID})
			return
		}
		c.Status(http.StatusInternalServerError)
	})

	stubbedToken := &model.Token{UserID: 77, Token: "valid-token"}
	stubbedUser := &model.User{ID: 77, Email: "valid@example.com"}

	myMock.On("FindToken", mock.Anything, "valid-token").Return(stubbedToken, nil)

	myMock.On("FindUserByToken", mock.Anything, mock.Anything).Return(stubbedUser, nil)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("x-token", "valid-token")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"user_id":77`)
}

func TestRequestLogger(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/test", nil)
	req.Header.Set("User-Agent", "Go-Test-Runner")

	params := gin.LogFormatterParams{
		Request:      req,
		ClientIP:     "127.0.0.1",
		TimeStamp:    time.Date(2026, time.June, 23, 12, 0, 0, 0, time.UTC),
		Method:       "GET",
		Path:         "/api/v1/test",
		StatusCode:   200,
		Latency:      15 * time.Millisecond,
		ErrorMessage: "no error",
	}

	logLine := RequestLogger(params)

	assert.Contains(t, logLine, "127.0.0.1")
	assert.Contains(t, logLine, "GET")
	assert.Contains(t, logLine, "/api/v1/test")
	assert.Contains(t, logLine, "200")
	assert.Contains(t, logLine, "Go-Test-Runner")
	assert.Contains(t, logLine, "no error")
}
