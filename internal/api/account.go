package api

import (
	"accounting-backend/internal/model"
	"accounting-backend/internal/service"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AccountAPI struct {
	accountSrv *service.AccountService
	tokenSrv   *service.TokenService
}

func NewAccountAPI(tokenSrv *service.TokenService, accountSrv *service.AccountService) *AccountAPI {
	return &AccountAPI{
		accountSrv: accountSrv,
		tokenSrv:   tokenSrv,
	}
}

// GetAccountDetails godoc
// @Summary Get account details
// @Description Return the authenticated user's account details
// @Tags accounts
// @Produce json
// @Security ApiKeyAuth
// @Param x-token header string true "Authentication token"
// @Success 200 {object} model.Account
// @Failure 401 {object} map[string]string
// @Failure 404 {object} model.ApiError
// @Failure 500 {object} map[string]any
// @Router /account [get]
func (aca *AccountAPI) GetAccountDetails(c *gin.Context) {
	user := c.MustGet("currentUser").(*model.User)

	account, err := aca.accountSrv.GetUserAccount(c, user.ID)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			err = model.NewApiError(err, 404, "not-found")
		}
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, account)
}
