package storage

import (
	"database/sql"
)

type GameSummary struct {
	ID            int
	Name          string
	PlayerName    string
	Result        string
	FinalPosition string
	CreatedAt     string
}

func SaveGame(db *sql.DB, name, player, result, finalPos, pgn string) error {
	_, err := db.Exec(
		`INSERT INTO games (name, player_name, result, final_position, pgn) VALUES (?, ?, ?, ?, ?)`,
		name, player, result, finalPos, pgn,
	)
	return err
}

func ListGames(db *sql.DB, playerFilter string) ([]GameSummary, error) {
	query := `SELECT id, name, player_name, result, final_position, created_at FROM games WHERE 1=1`
	args := []any{}

	if playerFilter != "" {
		query += ` AND player_name LIKE ?`
		args = append(args, "%"+playerFilter+"%")
	}
	query += ` ORDER BY created_at DESC`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var games []GameSummary
	for rows.Next() {
		var g GameSummary
		if err := rows.Scan(&g.ID, &g.Name, &g.PlayerName, &g.Result, &g.FinalPosition, &g.CreatedAt); err != nil {
			return nil, err
		}
		games = append(games, g)
	}
	return games, rows.Err()
}
