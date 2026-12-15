package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// GameSummary es una fila de la lista de partidas guardadas.
type GameSummary struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	PlayerName  string `json:"playerName"`
	PlayerColor string `json:"playerColor"`
	Kind        string `json:"kind"` // "bot", "human" (dos jugadores) o "import"
	Level       int    `json:"level"`
	Result      string `json:"result"`
	Reason      string `json:"reason"`
	PlyCount    int    `json:"plyCount"`
	Analyzed    bool   `json:"analyzed"`
	CreatedAt   string `json:"createdAt"`
	FinalFEN    string `json:"finalFen"` // posición final, para la miniatura
}

// GameRecord es una partida completa.
type GameRecord struct {
	GameSummary
	FinalPosition string `json:"finalPosition"`
	PGN           string `json:"pgn"`
	Analysis      string `json:"-"` // JSON del análisis, "" si no se ha analizado
}

// NewGame son los datos para guardar una partida terminada.
type NewGame struct {
	Name, PlayerName, PlayerColor string
	Kind                          string // "" = "bot"
	Level                         int
	Result, Reason                string
	PlyCount                      int
	FinalPosition, PGN            string
}

// ErrNotFound se devuelve si la partida no existe.
var ErrNotFound = errors.New("partida no encontrada")

// SaveGame guarda una partida y devuelve su id.
func SaveGame(db *sql.DB, g NewGame) (int64, error) {
	if g.Kind == "" {
		g.Kind = "bot"
	}
	res, err := db.Exec(
		`INSERT INTO games (name, player_name, player_color, kind, level, result, reason, ply_count, final_position, pgn)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.Name, g.PlayerName, g.PlayerColor, g.Kind, g.Level, g.Result, g.Reason, g.PlyCount, g.FinalPosition, g.PGN,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

const summaryCols = `id, name, COALESCE(player_name, ''), player_color, kind, level, COALESCE(result, ''),
	reason, ply_count, analysis IS NOT NULL, created_at, COALESCE(final_position, '')`

func scanSummary(sc interface{ Scan(...any) error }, g *GameSummary) error {
	return sc.Scan(&g.ID, &g.Name, &g.PlayerName, &g.PlayerColor, &g.Kind, &g.Level, &g.Result,
		&g.Reason, &g.PlyCount, &g.Analyzed, &g.CreatedAt, &g.FinalFEN)
}

// ListGames devuelve las partidas, de la más reciente a la más antigua.
func ListGames(db *sql.DB, playerFilter string) ([]GameSummary, error) {
	query := `SELECT ` + summaryCols + ` FROM games WHERE 1=1`
	args := []any{}
	if playerFilter != "" {
		query += ` AND player_name LIKE ?`
		args = append(args, "%"+playerFilter+"%")
	}
	query += ` ORDER BY created_at DESC, id DESC`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	games := []GameSummary{}
	for rows.Next() {
		var g GameSummary
		if err := scanSummary(rows, &g); err != nil {
			return nil, err
		}
		games = append(games, g)
	}
	return games, rows.Err()
}

// GetGame devuelve una partida completa.
func GetGame(db *sql.DB, id int64) (GameRecord, error) {
	var g GameRecord
	var analysis sql.NullString
	row := db.QueryRow(`SELECT `+summaryCols+`, COALESCE(final_position, ''), pgn, analysis FROM games WHERE id = ?`, id)
	err := row.Scan(&g.ID, &g.Name, &g.PlayerName, &g.PlayerColor, &g.Kind, &g.Level, &g.Result,
		&g.Reason, &g.PlyCount, &g.Analyzed, &g.CreatedAt, &g.FinalFEN, &g.FinalPosition, &g.PGN, &analysis)
	if errors.Is(err, sql.ErrNoRows) {
		return g, ErrNotFound
	}
	g.Analysis = analysis.String
	return g, err
}

// SaveAnalysis guarda el análisis (JSON) de una partida.
func SaveAnalysis(db *sql.DB, id int64, analysisJSON string) error {
	_, err := db.Exec(`UPDATE games SET analysis = ? WHERE id = ?`, analysisJSON, id)
	return err
}

// DeleteGame borra una partida.
func DeleteGame(db *sql.DB, id int64) error {
	_, err := db.Exec(`DELETE FROM games WHERE id = ?`, id)
	return err
}

// Backfill completa datos de partidas guardadas antes de la migración 2
// (nº de jugadas y nivel). plies cuenta las medias jugadas de un PGN.
func Backfill(db *sql.DB, plies func(pgn string) int) error {
	rows, err := db.Query(`SELECT id, name, pgn FROM games WHERE ply_count = 0 AND pgn != ''`)
	if err != nil {
		return err
	}
	type fix struct {
		id    int64
		plies int
		level int
	}
	var fixes []fix
	for rows.Next() {
		var id int64
		var name, pgn string
		if err := rows.Scan(&id, &name, &pgn); err != nil {
			rows.Close()
			return err
		}
		f := fix{id: id, plies: plies(pgn)}
		if i := strings.Index(name, "nivel"); i >= 0 {
			fmt.Sscanf(name[i+len("nivel"):], "%d", &f.level)
		}
		fixes = append(fixes, f)
	}
	rows.Close()
	for _, f := range fixes {
		if f.plies == 0 {
			continue
		}
		if _, err := db.Exec(`UPDATE games SET ply_count = ?, level = CASE WHEN level = 0 THEN ? ELSE level END WHERE id = ?`,
			f.plies, f.level, f.id); err != nil {
			return err
		}
	}
	return nil
}
