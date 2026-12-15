package bot

import "time"

// Level describe cómo juega el bot en cada nivel de dificultad.
type Level struct {
	Number    int           `json:"number"`
	Name      string        `json:"name"`
	ApproxElo string        `json:"approxElo"`
	Skill     int           `json:"-"` // "Skill Level" de Stockfish (0–20)
	Depth     int           `json:"-"`
	MoveTime  time.Duration `json:"-"`
	// RandomPct es la probabilidad (0–100) de jugar una jugada legal al azar.
	// Stockfish es demasiado fuerte incluso en Skill Level 0, así que los
	// niveles bajos necesitan errores "humanos".
	RandomPct int `json:"-"`
}

// Levels son los niveles disponibles, del más fácil al más difícil.
// Los Elo son aproximados y habrá que calibrarlos jugando.
var Levels = []Level{
	{Number: 1, Name: "Principiante", ApproxElo: "~400", Skill: 0, Depth: 1, RandomPct: 50},
	{Number: 2, Name: "Novato", ApproxElo: "~600", Skill: 0, Depth: 1, RandomPct: 30},
	{Number: 3, Name: "Iniciado", ApproxElo: "~800", Skill: 0, Depth: 2, RandomPct: 15},
	{Number: 4, Name: "Intermedio", ApproxElo: "~1000", Skill: 2, Depth: 3, RandomPct: 5},
	{Number: 5, Name: "Avanzado", ApproxElo: "~1200", Skill: 5, Depth: 5},
	{Number: 6, Name: "Fuerte", ApproxElo: "~1400", Skill: 8, Depth: 8},
	{Number: 7, Name: "Muy fuerte", ApproxElo: "~1700", Skill: 11, Depth: 10, MoveTime: 300 * time.Millisecond},
	{Number: 8, Name: "Candidato a maestro", ApproxElo: "~2000", Skill: 15, MoveTime: 500 * time.Millisecond},
	{Number: 9, Name: "Maestro", ApproxElo: "~2400", Skill: 18, MoveTime: 800 * time.Millisecond},
	{Number: 10, Name: "Stockfish", ApproxElo: "Máximo", Skill: 20, MoveTime: 1500 * time.Millisecond},
}

// LevelByNumber devuelve el nivel n (1–10), ajustándolo al rango válido.
func LevelByNumber(n int) Level {
	if n < 1 {
		n = 1
	}
	if n > len(Levels) {
		n = len(Levels)
	}
	return Levels[n-1]
}
