package database

import (
	"accounting-backend/internal/model"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type GormDatabase struct {
	db *gorm.DB
}

func New(host, user, port, password, dbName, timezone string) (*GormDatabase, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=%s",
		host, user, password, dbName, port, timezone,
	)

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Silent,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(&model.User{}, &model.Account{}, &model.Token{}, &model.Transaction{}, &model.Transfer{})
	if err != nil {
		log.Fatalf("auto migrate: %v", err)
	}

	return &GormDatabase{db: db}, nil
}

func (d *GormDatabase) Close() {
	sqlDB, err := d.db.DB()
	if err != nil {
		return
	}

	if err := sqlDB.Close(); err != nil {
		log.Printf("close db: %v", err)
	}
}
