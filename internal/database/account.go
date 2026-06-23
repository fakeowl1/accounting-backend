package database

import (
	"accounting-backend/internal/model"
	"context"
	"errors"

	"gorm.io/gorm"
)

func (d *GormDatabase) AddAccount(ctx context.Context, account *model.Account) error {
	result := gorm.WithResult()
	err := gorm.G[model.Account](d.db, result).Create(ctx, account)

	return err
}

func (d *GormDatabase) UpdateAccountBalance(ctx context.Context, accountID uint, amount float32) error {
	_, err := gorm.G[model.Account](d.db).Where("id = ?", accountID).Update(ctx, "balance", amount)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ErrNotFound
		}
	}

	return err
}

func (d *GormDatabase) FindUserAccountByUserUserId(ctx context.Context, userId uint) (*model.Account, error) {
	accounts, err := gorm.G[model.Account](d.db).Where("user_id = ?", userId).Find(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}

	return &accounts[0], err
}

func (d *GormDatabase) FindUserAccountByName(ctx context.Context, name string) (*model.Account, error) {
	account, err := gorm.G[model.Account](d.db).Where("name = ?", name).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}

	return &account, err
}
