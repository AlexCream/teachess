package storage

import (
	"database/sql"
	"errors"
	"strings"
)

// Board es un tablero personalizado guardado desde el editor.
type Board struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	FEN       string `json:"fen"`
	CreatedAt string `json:"createdAt"`
}

// SaveBoard guarda un tablero nuevo, o lo actualiza si id > 0.
func SaveBoard(db *sql.DB, id int64, name, fen string) (Board, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Board{}, errors.New("ponle un nombre al tablero")
	}
	if len([]rune(name)) > 80 {
		name = string([]rune(name)[:80])
	}
	if id > 0 {
		res, err := db.Exec(`UPDATE boards SET name = ?, fen = ? WHERE id = ?`, name, fen, id)
		if err != nil {
			return Board{}, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return Board{}, errors.New("el tablero ya no existe")
		}
	} else {
		res, err := db.Exec(`INSERT INTO boards (name, fen) VALUES (?, ?)`, name, fen)
		if err != nil {
			return Board{}, err
		}
		id, _ = res.LastInsertId()
	}
	var b Board
	err := db.QueryRow(`SELECT id, name, fen, created_at FROM boards WHERE id = ?`, id).Scan(&b.ID, &b.Name, &b.FEN, &b.CreatedAt)
	return b, err
}

// ListBoards devuelve los tableros, el más reciente primero.
func ListBoards(db *sql.DB) ([]Board, error) {
	rows, err := db.Query(`SELECT id, name, fen, created_at FROM boards ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Board{}
	for rows.Next() {
		var b Board
		if err := rows.Scan(&b.ID, &b.Name, &b.FEN, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// DeleteBoard borra un tablero.
func DeleteBoard(db *sql.DB, id int64) error {
	_, err := db.Exec(`DELETE FROM boards WHERE id = ?`, id)
	return err
}
