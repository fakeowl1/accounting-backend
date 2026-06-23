package database

import (
	"accounting-backend/internal/model"
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

func (d *GormDatabase) UserExists(ctx context.Context, email string) (bool, error) {
	count, err := gorm.G[model.User](d.db).Where("email = ? AND deleted_at IS NULL", email).Count(ctx, "id")
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (d *GormDatabase) AddUser(ctx context.Context, user *model.User) error {
	result := gorm.WithResult()
	err := gorm.G[model.User](d.db, result).Create(ctx, user)

	return err
}

func (d *GormDatabase) AddToken(ctx context.Context, token *model.Token) error {
	result := gorm.WithResult()
	err := gorm.G[model.Token](d.db, result).Create(ctx, token)

	return err
}

func (d *GormDatabase) FindUserByEmail(ctx context.Context, email string) (*model.User, error) {
	user, err := gorm.G[model.User](d.db).Where("email = ?", email).First(ctx)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrInvalidCredentials
		}
		return nil, err
	}

	return &user, nil
}

func (d *GormDatabase) FindUserByToken(ctx context.Context, token *model.Token) (*model.User, error) {
	user, err := gorm.G[model.User](d.db).
		Where("id IN (?)", d.db.Model(&model.Token{}).
			Select("user_id").
			Where("token = ? AND expire > ?", token.Token, time.Now())).
		Where("deleted_at IS NULL").
		First(ctx)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrInvalidToken
		}
		return nil, err
	}

	return &user, err
}
