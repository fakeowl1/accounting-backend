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

// Create user and return token
// /users/signUp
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

// //users/login
// Login user and return token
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
