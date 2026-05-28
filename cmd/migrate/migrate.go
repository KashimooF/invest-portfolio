package main

import (
	"context"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {

	ctx := context.Background()
	if err := godotenv.Load(); err != nil {

		log.Println("предупреждение: файл .env не найден используются системные переменные")
	}

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		log.Fatal("DATABASE_URL не установлена")
	}

	db, err := pgxpool.New(ctx, dbUrl)

	if err != nil {
		log.Fatal("Ошибка отрытия БД")
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatal("База не отвечает", err)
	}

	m, err := migrate.New(
		"file:///app/migrations",
		dbUrl,
	)

	if err != nil {
		log.Fatalf("Не удалось создать миграцию: %v", err)
	}

	command := "up"

	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	switch command {

	case "up":
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatal("Migrations Up falied", err)
		}
		log.Println("Migrations Up completed")
	case "down":
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			log.Fatal("Migrations Down failed", err)
		}
		log.Println("Migrations Down completed")
	default:
		log.Fatalf("Не известная команнда: %s", command)
	}
}
