package model

import (
	"time"
)

type Transaction struct {
	ID     uint `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID uint `json:"userID"`

	Name        string     `gorm:"type:varchar(128);not null" json:"name"`
	Currency    string     `gorm:"type:varchar(3);not null" json:"currency"`
	Category    string     `gorm:"type:varchar(128);not null" json:"category"`
	Description string     `gorm:"type:varchar(255);not null" json:"description"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"createdAt"`
	Transfers   []Transfer `gorm:"foreignKey:TransactionID;reference:ID" json:"transfers"`
}

type IncomeTransaction struct {
	Amount float32 `json:"amount" binding:"required"`
}

type CategoryTransaction struct {
	Amount      float32 `json:"amount" binding:"required"`
	Category    string  `json:"category" binding:"required"`
	Description string  `json:"description" binding:"required"`
}

type TransactionHistory struct {
	Token  string `header:"x-token" binding:"required"`
	Offset int    `form:"offset,default=0"`
	Limit  int    `form:"limit,default=10"`
}
