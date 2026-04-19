package db

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func InitDB(connStr string) {
	var err error

	DB, err = pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatal("Unable to connect to DB:", err)
	}

	if err = DB.Ping(context.Background()); err != nil {
		log.Fatal("DB not responding:", err)
	}

	log.Println("✅ Connected to PostgreSQL")

}
