package database

import (
	"accounting-backend/internal/model"
	"context"

	"gorm.io/gorm"
)

func (d *GormDatabase) AddTransaction(
	ctx context.Context,
	transaction *model.Transaction,
) error {
	result := gorm.WithResult()
	err := gorm.G[model.Transaction](d.db, result).Create(ctx, transaction)

	return err
}

func (d *GormDatabase) FindUserTransactions(
	ctx context.Context,
	userId uint, offset int, limit int,
) ([]model.Transaction, error) {
	/*
		select *
		from transactions as trs
		WHERE ID in (
			select transaction_id from transfers
		)
		WHERE user_id = ?
		LIMIT 10
		OFFSET 10
	*/
	transactions, err := gorm.G[model.Transaction](d.db).
		Where("ID IN (?)", d.db.Model(&model.Transfer{}).
			Select("transaction_id"),
		).Where("user_id = ?", userId).Limit(limit).Offset(offset).Find(ctx)

	if err != nil {
		return nil, err
	}

	return transactions, err
}
