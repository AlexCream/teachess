package storage

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func InitDB() error {
	db, err := sql.Open("sqlite", "./chess.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	schema := `
	CREATE TABLE IF NOT EXISTS games (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		player_name TEXT,
		result TEXT,
		final_position TEXT,
		pgn TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err = db.Exec(schema)
	return err
}
