// Command db runs development migrations and seeds against DATABASE_URL.
package main

import (
	"context"
	"log"
	authrepo "mpp-be-consent/internal/auth/repository"
	"mpp-be-consent/internal/platform/pii"
	"mpp-be-consent/internal/platform/security/password"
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
	var filenames []string
	var err error
	if command == "migrate" || command == "seed" || command == "reset" {
		filenames, err = migrations.Names(command == "seed")
		if err != nil {
			log.Fatal(err)
		}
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
	if command == "down" || command == "reset" {
		if err = migrations.DownAll(ctx, tx, os.Getenv("DB_RESET_CONFIRM")); err != nil {
			_ = tx.Rollback()
			log.Fatal(err)
		}
	}
	for _, filename := range filenames {
		if err = migrations.Apply(ctx, tx, filename); err != nil {
			_ = tx.Rollback()
			log.Fatalf("%s failed: %v", command, err)
		}
	}
	if command == "reset" {
		seeds, readErr := migrations.Names(true)
		if readErr != nil {
			_ = tx.Rollback()
			log.Fatal(readErr)
		}
		for _, filename := range seeds {
			if err = migrations.Apply(ctx, tx, filename); err != nil {
				_ = tx.Rollback()
				log.Fatal(err)
			}
		}
	}

	if command == "seed" || command == "reset" {
		if err = authrepo.SeedSuperAdmin(ctx, tx, os.Getenv("SEED_SUPERADMIN_EMAIL"), os.Getenv("SEED_SUPERADMIN_PASSWORD"), password.Hasher{}); err != nil {
			_ = tx.Rollback()
			log.Fatal(err)
		}
	}
	if err = tx.Commit(); err != nil {
		log.Fatal("Commit failed")
	}
	log.Printf("%s completed", command)
}
