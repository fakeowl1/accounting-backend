package main

import (
	"accounting-backend/internal/database"
	"accounting-backend/internal/router"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alexsasharegan/dotenv"
)

// @title Accounting Backend API
// @version 1.0
// @description REST API for user accounts and transactions
// @BasePath /
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name x-token
func main() {
	err := dotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	var (
		host     = os.Getenv("POSTGRES_HOST")
		user     = os.Getenv("POSTGRES_USER")
		password = os.Getenv("POSTGRES_PASSWORD")
		dbName   = os.Getenv("POSTGRES_DB")
		port     = os.Getenv("POSTGRES_PORT")
		timezone = os.Getenv("TIMEZONE")
	)

	db, err := database.New(host, user, port, password, dbName, timezone)
	if err != nil {
		panic(err)
	}

	router := routers.Router(db)
	router.SetTrustedProxies(nil)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: router.Handler(),
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutdown Server ...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Println("Server Shutdown:", err)
		db.Close()
	}

	log.Println("Server exiting")
}
