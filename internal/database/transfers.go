package database

import (
	"accounting-backend/internal/model"
	"context"

	"gorm.io/gorm"
)

func (d *GormDatabase) AddTransfer(
	ctx context.Context,
	transfer model.Transfer,
) error {
	result := gorm.WithResult()
	err := gorm.G[model.Transfer](d.db, result).Create(ctx, &transfer)

	return err
}
