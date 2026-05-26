package db

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func Connect(databaseURL string) {
	var err error
	Pool, err = pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	if err := Pool.Ping(context.Background()); err != nil {
		log.Fatalf("db ping: %v", err)
	}
	fmt.Println("db connected")
}

func Close() {
	if Pool != nil {
		Pool.Close()
	}
}
