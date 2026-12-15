// Package puzzles gestiona los ejercicios tácticos. Los puzzles vienen de la
// base de datos de Lichess (CC0) y se eligen con tools/puzzlepick.
package puzzles

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"sync"
)

//go:embed data/puzzles.csv
var rawCSV []byte

// Puzzle es un ejercicio. FEN es la posición ANTES de la jugada del rival;
// Moves[0] es esa jugada y el resto la solución (alternando bandos).
type Puzzle struct {
	ID     string
	FEN    string
	Moves  []string
	Rating int
	Themes []string
}

var (
	loadOnce sync.Once
	all      []Puzzle
	byID     map[string]int
	loadErr  error
)

func load() {
	all, loadErr = parse(rawCSV)
	byID = make(map[string]int, len(all))
	for i, p := range all {
		byID[p.ID] = i
	}
}

// All devuelve todos los puzzles incluidos en la app.
func All() ([]Puzzle, error) {
	loadOnce.Do(load)
	return all, loadErr
}

// ByID busca un puzzle por su id de Lichess.
func ByID(id string) (Puzzle, bool) {
	loadOnce.Do(load)
	i, ok := byID[id]
	if !ok {
		return Puzzle{}, false
	}
	return all[i], true
}

func parse(data []byte) ([]Puzzle, error) {
	r := csv.NewReader(bytes.NewReader(data))
	recs, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) < 2 {
		return nil, fmt.Errorf("no hay puzzles")
	}
	out := make([]Puzzle, 0, len(recs)-1)
	for _, rec := range recs[1:] {
		rating, err := strconv.Atoi(rec[3])
		if err != nil {
			return nil, fmt.Errorf("puzzle %s: rating %q", rec[0], rec[3])
		}
		moves := strings.Fields(rec[2])
		if len(moves) < 2 {
			continue
		}
		out = append(out, Puzzle{ID: rec[0], FEN: rec[1], Moves: moves, Rating: rating, Themes: strings.Fields(rec[4])})
	}
	return out, nil
}

// HasTheme indica si el puzzle tiene el tema ("" = cualquiera).
func (p Puzzle) HasTheme(theme string) bool {
	if theme == "" {
		return true
	}
	for _, t := range p.Themes {
		if t == theme {
			return true
		}
	}
	return false
}

// Pick elige un puzzle cerca del rating del jugador, del tema pedido y que
// no esté en exclude. Si no hay ninguno cerca, amplía el margen.
func Pick(list []Puzzle, rating int, theme string, exclude map[string]bool, rng *rand.Rand) (Puzzle, bool) {
	for _, margin := range []int{100, 200, 400, 800, 3000} {
		var cands []int
		for i, p := range list {
			if abs(p.Rating-rating) <= margin && p.HasTheme(theme) && !exclude[p.ID] {
				cands = append(cands, i)
			}
		}
		if len(cands) > 0 {
			return list[cands[rng.Intn(len(cands))]], true
		}
	}
	// Todos vistos: repetir antes que no dar nada.
	if len(exclude) > 0 {
		return Pick(list, rating, theme, nil, rng)
	}
	return Puzzle{}, false
}

// Rating inicial del jugador y ajuste tipo Elo.
const StartRating = 1200

// NewRating calcula el nuevo rating tras un puzzle. played es el número de
// puzzles que ya llevaba: al principio se ajusta más rápido para encontrar
// el nivel real.
func NewRating(user, puzzle int, solved bool, played int) int {
	k := 24.0
	switch {
	case played < 10:
		k = 64
	case played < 30:
		k = 40
	}
	expected := 1 / (1 + math.Pow(10, float64(puzzle-user)/400))
	score := 0.0
	if solved {
		score = 1
	}
	r := user + int(math.Round(k*(score-expected)))
	if r < 100 {
		r = 100
	}
	return r
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
