package storage

import "database/sql"

// GameStats resume las partidas guardadas para el perfil.
type GameStats struct {
	BotGames  int `json:"botGames"` // contra Stockfish
	Wins      int `json:"wins"`
	Draws     int `json:"draws"`
	Losses    int `json:"losses"`
	BestLevel int `json:"bestLevel"` // nivel más alto al que se ha ganado (0 = ninguno)
	Human     int `json:"human"`     // partidas a dos jugadores
	Imported  int `json:"imported"`
}

// GetGameStats cuenta victorias, tablas y derrotas contra el bot.
func GetGameStats(db *sql.DB) (GameStats, error) {
	var st GameStats
	err := db.QueryRow(`
		SELECT
			COALESCE(SUM(kind = 'bot'), 0),
			COALESCE(SUM(kind = 'bot' AND ((result = '1-0' AND player_color = 'w') OR (result = '0-1' AND player_color = 'b'))), 0),
			COALESCE(SUM(kind = 'bot' AND result = '1/2-1/2'), 0),
			COALESCE(SUM(kind = 'bot' AND ((result = '0-1' AND player_color = 'w') OR (result = '1-0' AND player_color = 'b'))), 0),
			COALESCE(MAX(CASE WHEN kind = 'bot' AND ((result = '1-0' AND player_color = 'w') OR (result = '0-1' AND player_color = 'b')) THEN level END), 0),
			COALESCE(SUM(kind = 'human'), 0),
			COALESCE(SUM(kind = 'import'), 0)
		FROM games`).Scan(&st.BotGames, &st.Wins, &st.Draws, &st.Losses, &st.BestLevel, &st.Human, &st.Imported)
	return st, err
}

// ActiveDays devuelve los días (AAAA-MM-DD, hora local) en que se jugó una
// partida o un puzzle, del más reciente al más antiguo.
func ActiveDays(db *sql.DB, limit int) ([]string, error) {
	rows, err := db.Query(`
		SELECT day FROM (
			SELECT date(created_at, 'localtime') AS day FROM games WHERE kind != 'import'
			UNION
			SELECT date(created_at, 'localtime') FROM puzzle_attempts
		) WHERE day IS NOT NULL ORDER BY day DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	days := []string{}
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		days = append(days, d)
	}
	return days, rows.Err()
}
