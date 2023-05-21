package main

import (
	"context"
	"database/sql"
	_ "embed"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

//go:embed "schema.sql"
var ddl string

func main() {
	if err := run(); err != nil {
		log.Err(err).Send()
	}
}

func run() error {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr}).Level(zerolog.DebugLevel)
	ctx := context.Background()

	if err := godotenv.Load(".devenv"); err != nil {
		return err
	}

	db, err := sql.Open("sqlite3", "./hub.db")
	if err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx, ddl); err != nil {
		return err
	}

	// queries := database.New(db)

	if err := db.Ping(); err != nil {
		return err
	}
	log.Info().Msg("ping success")

	return nil
}
