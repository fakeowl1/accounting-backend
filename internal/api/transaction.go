package api

import (
	"accounting-backend/internal/model"
	"accounting-backend/internal/service"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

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

// UserIncome godoc
// @Summary Add income
// @Description Add an income transaction to the authenticated user's account
// @Tags transactions
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param x-token header string true "Authentication token"
// @Param request body model.IncomeTransaction true "Income details"
// @Success 200 {object} model.Transaction
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} model.ApiError
// @Failure 500 {object} map[string]any
// @Router /transaction/income [post]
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

// PayForCategory godoc
// @Summary Record a category expense
// @Description Create a transaction for an expense in a specific category
// @Tags transactions
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param x-token header string true "Authentication token"
// @Param request body model.CategoryTransaction true "Expense details"
// @Success 200 {object} model.Transaction
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} model.ApiError
// @Failure 500 {object} map[string]any
// @Router /transaction/pay [post]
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

// GetUserTransactions godoc
// @Summary Get transaction history
// @Description Return the authenticated user's transactions with pagination
// @Tags transactions
// @Produce json
// @Security ApiKeyAuth
// @Param x-token header string true "Authentication token"
// @Param offset query int false "Pagination offset" default(0)
// @Param limit query int false "Maximum number of transactions" default(10)
// @Success 200 {array} model.Transaction
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]any
// @Router /transaction/list [get]
func (ts *TransactionAPI) GetUserTransactions(c *gin.Context) {
	var data model.TransactionHistory
	if err := c.ShouldBind(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := c.MustGet("currentUser").(*model.User)

	transactions, err := ts.transactionSrv.GetUserTransactions(c, user.ID, data.Offset, data.Limit)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, transactions)
}
