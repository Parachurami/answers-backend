package main

import (
	"database/sql"
	"log"

	"github.com/Parachurami/cmd/api"
	"github.com/Parachurami/internals/env"
	_ "modernc.org/sqlite"
)

func main() {
	db, sqlErr := sql.Open("sqlite", "answers.db")
	if sqlErr != nil {
		log.Fatal(sqlErr)
	}
	defer db.Close()

	_, creationErr := db.Exec(`CREATE TABLE IF NOT EXISTS answers (
		id   INTEGER PRIMARY KEY AUTOINCREMENT,
		content TEXT NOT NULL,
		recipient  TEXT,
		createdAt DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	if creationErr != nil {
		log.Fatal(creationErr)
	}
	config := api.NewConfig(env.PORT)
	app := api.NewApplication(config, db)
	if err := app.Run(app.Mount()); err != nil {
		log.Fatal(err)
	}
}
