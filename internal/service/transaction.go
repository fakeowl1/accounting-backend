package service

import (
	"accounting-backend/internal/model"
	"context"
	"errors"
	"fmt"
)

type TransactionRepo interface {
	AddTransaction(ctx context.Context, transaction *model.Transaction) error
	UpdateAccountBalance(ctx context.Context, accountId uint, amount float32) error
	FindUserAccountByName(ctx context.Context, name string) (*model.Account, error)
	AddAccount(ctx context.Context, account *model.Account) error
	FindUserTransactions(ctx context.Context, userID uint, offset int, limit int) ([]model.Transaction, error)
}

type TransactionService struct {
	repo TransactionRepo
}

func NewTransactionService(repo TransactionRepo) *TransactionService {
	return &TransactionService{
		repo,
	}
}

func (ts *TransactionService) CreateTransfer(
	ctx context.Context,
	accountID uint,
	amount float32,
) (*model.Transfer, error) {
	transfer := model.Transfer{
		AccountID: accountID,
		Amount:    amount,
	}

	return &transfer, nil
}

func (ts *TransactionService) CreateTransaction(
	ctx context.Context,
	userID uint,
	category, currency, description string,
	amount float32,
	transfers []model.Transfer,
) (*model.Transaction, error) {
	transaction := model.Transaction{
		UserID:      userID,
		Currency:    currency,
		Category:    category,
		Description: description,
		Transfers:   transfers,
	}

	err := ts.repo.AddTransaction(ctx, &transaction)
	if err != nil {
		return nil, err
	}

	return &transaction, nil
}

func (ts *TransactionService) IncomeTransaction(
	ctx context.Context,
	userID uint,
	amount float32,
) (*model.Transaction, error) {
	category := "income"
	description := "User income"

	userAccountName := fmt.Sprintf("user_%d", userID)
	systemAccountName := fmt.Sprintf("user_%d_income", userID)

	userAccount, err := ts.repo.FindUserAccountByName(ctx, userAccountName)
	if err != nil {
		return nil, err
	}

	newUserAccountBalance := userAccount.Balance + amount
	err = ts.repo.UpdateAccountBalance(ctx, userAccount.ID, newUserAccountBalance)
	if err != nil {
		return nil, err
	}

	systemAccount, err := ts.repo.FindUserAccountByName(ctx, systemAccountName)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			accountModel := model.Account{
				Name:     systemAccountName,
				UserID:   userID,
				Currency: userAccount.Currency,
			}
			err := ts.repo.AddAccount(ctx, &accountModel)
			if err != nil {
				return nil, err
			}
			systemAccount = &accountModel
		} else {
			return nil, err
		}
	}

	newSystemAccountBalance := systemAccount.Balance - amount
	err = ts.repo.UpdateAccountBalance(ctx, systemAccount.ID, newSystemAccountBalance)
	if err != nil {
		return nil, err
	}

	transferOut, _ := ts.CreateTransfer(ctx, userAccount.ID, amount)
	transferIn, _ := ts.CreateTransfer(ctx, systemAccount.ID, -amount)

	transfers := []model.Transfer{
		*transferIn, *transferOut,
	}

	transaction, err := ts.CreateTransaction(ctx, userID, category, userAccount.Currency, description, amount, transfers)
	if err != nil {
		return nil, err
	}

	return transaction, nil
}

func (ts *TransactionService) CategoryTransaction(
	ctx context.Context,
	userID uint,
	category, description string,
	amount float32,
) (*model.Transaction, error) {
	userAccountName := fmt.Sprintf("user_%d", userID)
	systemAccountName := fmt.Sprintf("user_%d_%s", userID, category)

	userAccount, err := ts.repo.FindUserAccountByName(ctx, userAccountName)
	if err != nil {
		return nil, err
	}

	newUserAccountBalance := userAccount.Balance - amount
	err = ts.repo.UpdateAccountBalance(ctx, userAccount.ID, newUserAccountBalance)
	if err != nil {
		return nil, err
	}

	systemAccount, err := ts.repo.FindUserAccountByName(ctx, systemAccountName)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			accountModel := model.Account{
				Name:     systemAccountName,
				UserID:   userID,
				Currency: userAccount.Currency,
			}
			err := ts.repo.AddAccount(ctx, &accountModel)
			if err != nil {
				return nil, err
			}
			systemAccount = &accountModel
		} else {
			return nil, err
		}
	}

	newSystemAccountBalance := systemAccount.Balance + amount
	err = ts.repo.UpdateAccountBalance(ctx, systemAccount.ID, newSystemAccountBalance)
	if err != nil {
		return nil, err
	}

	transferOut, _ := ts.CreateTransfer(ctx, userAccount.ID, -amount)
	transferIn, _ := ts.CreateTransfer(ctx, systemAccount.ID, amount)

	transfers := []model.Transfer{
		*transferIn, *transferOut,
	}

	transaction, err := ts.CreateTransaction(ctx, userID, category, userAccount.Currency, description, amount, transfers)
	if err != nil {
		return nil, err
	}

	return transaction, nil
}

func (ts *TransactionService) GetUserTransactions(
	ctx context.Context,
	userID uint, offset int, limit int,
) ([]model.Transaction, error) {
	transactions, err := ts.repo.FindUserTransactions(ctx, userID, offset, limit)
	if err != nil {
		return nil, err
	}

	return transactions, nil
}
