package api

import (
	"accounting-backend/internal/model"
	"accounting-backend/internal/service"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// New user expenses
// POST /income

type TransactionAPI struct {
	tokenSrv       *service.TokenService
	transactionSrv *service.TransactionService
}

func NewTransactionAPI(tokenSrv *service.TokenService, transactionSrv *service.TransactionService) *TransactionAPI {
	return &TransactionAPI{
		tokenSrv:       tokenSrv,
		transactionSrv: transactionSrv,
	}
}

func (ts *TransactionAPI) UserIncome(c *gin.Context) {
	var data model.IncomeTransaction

	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := c.MustGet("currentUser").(*model.User)

	transaction, err := ts.transactionSrv.IncomeTransaction(c, user.ID, data.Amount)

	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			err = model.NewApiError(err, 404, "auth")
		}
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, transaction)
}

func (ts *TransactionAPI) PayForCategory(c *gin.Context) {
	var data model.CategoryTransaction

	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := c.MustGet("currentUser").(*model.User)

	transaction, err := ts.transactionSrv.CategoryTransaction(c, user.ID, data.Category, data.Description, data.Amount)

	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			err = model.NewApiError(err, 404, "auth")
		}
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, transaction)
}

// Get all user transactions
// GET /api/v1/transactions?offset=0&limit=10
// func GetUserTransactions(c *gin.Context) {
// 	var data TransactionHistory
// 	if err := c.ShouldBind(&data); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}
//
// 	user, err := services.FindUserByToken(c, data.Token)
// 	if err != nil {
// 		c.Error(err)
// 		return
// 	}
//
// 	transactions, err := services.GetUserTransactions(c, user.ID, data.Offset, data.Limit)
// 	if err != nil {
// 		c.Error(err)
// 		return
// 	}
// }
