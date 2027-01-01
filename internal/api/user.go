package api

import (
	"errors"
	"net/http"

	"accounting-backend/internal/model"
	"accounting-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type UserAPI struct {
	userSrv    *service.UserService
	tokenSrv   *service.TokenService
	accountSrv *service.AccountService
}

func NewUserAPI(userSrv *service.UserService, tokenSrv *service.TokenService, accountSrv *service.AccountService) *UserAPI {
	return &UserAPI{
		userSrv:    userSrv,
		tokenSrv:   tokenSrv,
		accountSrv: accountSrv,
	}
}

// RegisterUser godoc
// @Summary Register a user
// @Description Create a user and their default account, then return an authentication token
// @Tags users
// @Accept json
// @Produce json
// @Param request body model.CreateUser true "User registration details"
// @Success 200 {object} model.Token
// @Failure 409 {object} model.ApiError
// @Failure 422 {object} model.ApiError
// @Failure 500 {object} map[string]any
// @Router /user/signUp [post]
func (ua *UserAPI) RegisterUser(c *gin.Context) {
	var data model.CreateUser

	if err := c.ShouldBind(&data); err != nil {
		err := errors.New("Validation error: " + err.Error())
		err = model.NewApiError(err, 422, "validation")
		c.Error(err)
		return
	}

	user, err := ua.userSrv.CreateUser(
		c, data.FirstName, data.LastName,
		data.Email, data.Password,
	)
	if err != nil {
		if errors.Is(err, model.ErrEmailAlreadyOccupied) {
			err = model.NewApiError(err, 409, "auth")
		}
		c.Error(err)
		return
	}

	token, err := ua.tokenSrv.CreateUserToken(c, user.ID)
	if err != nil {
		c.Error(err)
		return
	}

	err = ua.accountSrv.NewAccount(c, user.ID, data.Currency)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, token)
}

// AuthUser godoc
// @Summary Authenticate a user
// @Description Validate user credentials and return an authentication token
// @Tags users
// @Accept json
// @Produce json
// @Param request body model.Auth true "User login credentials"
// @Success 200 {object} model.Token
// @Failure 401 {object} model.ApiError
// @Failure 422 {object} model.ApiError
// @Failure 500 {object} map[string]any
// @Router /user/login [post]
func (ua *UserAPI) AuthUser(c *gin.Context) {
	var data model.Auth

	if err := c.ShouldBind(&data); err != nil {
		err := errors.New("Validation error: " + err.Error())
		err = model.NewApiError(err, 422, "validation")
		c.Error(err)
		return
	}

	user, err := ua.userSrv.AuthUser(c, data.Email, data.Password)
	if err != nil {
		if errors.Is(err, model.ErrInvalidCredentials) {
			err = model.NewApiError(err, 401, "auth")
		}
		c.Error(err)
		return
	}

	token, err := ua.tokenSrv.CreateUserToken(c, user.ID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, token)
}
