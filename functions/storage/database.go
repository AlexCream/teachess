package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DataDir devuelve la carpeta de datos del usuario (en Windows:
// %APPDATA%\Teachess) y la crea si no existe.
func DataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "Teachess")
	return dir, os.MkdirAll(dir, 0o755)
}

// migrations se aplican en orden; la posición en la lista es la versión.
// Nunca modificar una migración ya publicada: añadir una nueva al final.
var migrations = []string{
	// 1: tabla base de partidas
	`CREATE TABLE IF NOT EXISTS games (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		player_name TEXT,
		result TEXT,
		final_position TEXT,
		pgn TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`,
	// 2: color del jugador, nivel del bot, nº de jugadas y análisis guardado (JSON)
	`ALTER TABLE games ADD COLUMN player_color TEXT NOT NULL DEFAULT 'w';
	 ALTER TABLE games ADD COLUMN level INTEGER NOT NULL DEFAULT 0;
	 ALTER TABLE games ADD COLUMN ply_count INTEGER NOT NULL DEFAULT 0;
	 ALTER TABLE games ADD COLUMN reason TEXT NOT NULL DEFAULT '';
	 ALTER TABLE games ADD COLUMN analysis TEXT;`,
	// 3: intentos de puzzles (el rating actual es el rating_after del último)
	`CREATE TABLE puzzle_attempts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		puzzle_id TEXT NOT NULL,
		puzzle_rating INTEGER NOT NULL,
		themes TEXT NOT NULL DEFAULT '',
		solved INTEGER NOT NULL,
		hints INTEGER NOT NULL DEFAULT 0,
		rated INTEGER NOT NULL,
		rating_before INTEGER NOT NULL,
		rating_after INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX idx_puzzle_attempts_puzzle ON puzzle_attempts(puzzle_id);`,
	// 4: tipo de partida (bot, dos jugadores o importada) y tableros personalizados
	`ALTER TABLE games ADD COLUMN kind TEXT NOT NULL DEFAULT 'bot';
	CREATE TABLE boards (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		fen TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`,
}

// InitDB abre (o crea) la base de datos y aplica las migraciones pendientes.
// La conexión devuelta se comparte durante toda la vida de la app.
func InitDB() (*sql.DB, error) {
	dir, err := DataDir()
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "teachess.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite: un solo escritor

	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	for i := version; i < len(migrations); i++ {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migración %d: %w", i+1, err)
		}
		if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// Migrate aplica las migraciones a una base de datos ya abierta (para tests).
func Migrate(db *sql.DB) error { return migrate(db) }
