package storage

import (
	"database/sql"
	"strings"
)

// PuzzleAttempt es un puzzle terminado (resuelto o no).
type PuzzleAttempt struct {
	PuzzleID     string
	PuzzleRating int
	Themes       []string
	Solved       bool
	Hints        int
	Rated        bool // si contó para el rating
	RatingBefore int
	RatingAfter  int
}

// PuzzleStats resume el progreso del jugador en puzzles.
type PuzzleStats struct {
	Rating int `json:"rating"`
	Played int `json:"played"` // intentos que contaron para el rating
	Solved int `json:"solved"` // de esos, resueltos
	Streak int `json:"streak"` // resueltos seguidos (los últimos)
}

// SavePuzzleAttempt guarda un intento.
func SavePuzzleAttempt(db *sql.DB, a PuzzleAttempt) error {
	_, err := db.Exec(
		`INSERT INTO puzzle_attempts (puzzle_id, puzzle_rating, themes, solved, hints, rated, rating_before, rating_after)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		a.PuzzleID, a.PuzzleRating, strings.Join(a.Themes, " "), a.Solved, a.Hints, a.Rated, a.RatingBefore, a.RatingAfter,
	)
	return err
}

// GetPuzzleStats calcula el rating y el progreso. startRating se usa si
// todavía no hay intentos.
func GetPuzzleStats(db *sql.DB, startRating int) (PuzzleStats, error) {
	st := PuzzleStats{Rating: startRating}
	err := db.QueryRow(`SELECT rating_after FROM puzzle_attempts ORDER BY id DESC LIMIT 1`).Scan(&st.Rating)
	if err != nil && err != sql.ErrNoRows {
		return st, err
	}
	if err := db.QueryRow(
		`SELECT COUNT(*), COALESCE(SUM(solved), 0) FROM puzzle_attempts WHERE rated = 1`,
	).Scan(&st.Played, &st.Solved); err != nil {
		return st, err
	}
	rows, err := db.Query(`SELECT solved FROM puzzle_attempts ORDER BY id DESC LIMIT 200`)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	for rows.Next() {
		var solved bool
		if err := rows.Scan(&solved); err != nil {
			return st, err
		}
		if !solved {
			break
		}
		st.Streak++
	}
	return st, rows.Err()
}

// RecentPuzzleIDs devuelve los puzzles ya intentados (los más recientes
// primero), para no repetirlos.
func RecentPuzzleIDs(db *sql.DB, limit int) (map[string]bool, error) {
	rows, err := db.Query(`SELECT puzzle_id FROM puzzle_attempts GROUP BY puzzle_id ORDER BY MAX(id) DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}
