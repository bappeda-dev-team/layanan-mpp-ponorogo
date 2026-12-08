// Command db runs development migrations and seeds against DATABASE_URL.
package main

import (
	"context"
	"log"
	"mpp-be-consent/internal/bootstrap/dbsetup"
	"mpp-be-consent/internal/platform/pii"
	"os"
	"time"

	"mpp-be-consent/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatal("Cannot read .env")
	}
	if os.Getenv("APP_ENV") != "development" {
		log.Fatal("Requires APP_ENV=development")
	}
	if len(os.Args) != 2 {
		log.Fatal("Usage: go run ./cmd/db [check|migrate|seed|down|reset]")
	}
	command := os.Args[1]
	if command != "check" && command != "migrate" && command != "seed" && command != "down" && command != "reset" {
		log.Fatal("Unknown command")
	}
	if _, err := pii.Load(); err != nil {
		log.Fatal(err)
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Invalid database configuration")
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		log.Fatal("Cannot connect to local PostgreSQL. Check service, database name, port and credentials in .env.")
	}
	if command == "check" {
		log.Print("PostgreSQL connection OK")
		return
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		log.Fatal("Cannot begin transaction")
	}
	if err = migrations.Lock(ctx, tx); err == nil && (command == "down" || command == "reset") {
		err = migrations.DownAll(ctx, tx, os.Getenv("DB_RESET_CONFIRM"))
	}
	if err == nil && (command == "migrate" || command == "reset") {
		err = migrations.ApplyPending(ctx, tx, os.Getenv("DB_MIGRATION_BASELINE"))
	}
	if err == nil && (command == "seed" || command == "reset") {
		err = dbsetup.Seed(ctx, tx, true)
	}
	if err != nil {
		_ = tx.Rollback()
		log.Fatalf("%s failed: %v", command, err)
	}
	if err = tx.Commit(); err != nil {
		log.Fatal("Commit failed")
	}
	log.Printf("%s completed", command)
}
