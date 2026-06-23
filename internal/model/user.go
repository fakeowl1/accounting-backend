package model

import (
	"database/sql"
	"time"
)

type Token struct {
	ID     uint `gorm:"primaryKey;autoIncrement" json:"-"`
	UserID uint `json:"-"`

	Token  string    `gorm:"unique;type:varchar(64);not null" header:"x-token" json:"token" binding:"required"`
	Expire time.Time `json:"expire"`
}

type UserToken struct {
	Token string `header:"x-token" json:"token" binding:"required"`
}

type User struct {
	ID uint `gorm:"column:id;primaryKey;autoIncrement"`

	FirstName    string    `gorm:"type:varchar(32);not null"`
	LastName     string    `gorm:"type:varchar(32);not null"`
	Email        string    `gorm:"uniqueIndex;type:varchar(128);not null"`
	PasswordHash string    `gorm:"type:varchar;not null"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	DeletedAt    sql.NullTime

	Tokens   []Token   `gorm:"foreignKey:UserID;references:ID"`
	Accounts []Account `gorm:"foreignKey:UserID;references:ID"`
}

type CreateUser struct {
	FirstName string `json:"firstName" binding:"required"`
	LastName  string `json:"lastName" binding:"required"`
	Email     string `json:"email" binding:"required"`
	Password  string `json:"password" binding:"required"`
	Currency  string `json:"currency" binding:"required"`
}

type Auth struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}
