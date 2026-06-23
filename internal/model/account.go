package model

import (
	"database/sql"
	"time"
)

type Account struct {
	ID     uint `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID uint

	Name      string       `gorm:"unique;type:varchar(128);not null" json:"name"`
	Balance   float32      `gorm:"type:decimal(11,2);not null;default:0" json:"balance" binding:"required"`
	Currency  string       `gorm:"type:varchar(3);not null" json:"currency" binding:"required"`
	CreatedAt time.Time    `gorm:"autoCreateTime" json:"createdAt"`
	DeletedAt sql.NullTime `json:"-"`
	Transfers []Transfer   `gorm:"foreignKey:AccountID;reference:ID"`
}
