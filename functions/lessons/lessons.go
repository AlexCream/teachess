// Package lessons contiene las lecciones de teoría: texto, posiciones y
// ejercicios. El contenido está en data/lessons.json.
package lessons

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"

	"teachess/functions/gameplay"

	"github.com/notnil/chess"
)

//go:embed data/lessons.json
var rawJSON []byte

// Lesson es una lección.
type Lesson struct {
	ID      string `json:"id"`
	Group   string `json:"group"` // Fundamentos, Táctica, Aperturas, Finales
	Title   string `json:"title"`
	Summary string `json:"summary"`
	// KeyPoints: lo que hay que recordar (2–4 frases), se muestra al terminar.
	KeyPoints []string `json:"keyPoints"`
	Steps     []Step   `json:"steps"`
}

// Step es una pantalla de la lección: una posición con su explicación y,
// opcionalmente, un ejercicio.
type Step struct {
	Title      string     `json:"title"`
	Text       []string   `json:"text"` // párrafos; las jugadas van entre {{ }}
	FEN        string     `json:"fen"`
	Arrows     [][]string `json:"arrows,omitempty"`     // [[desde, hasta], ...]
	Highlights []string   `json:"highlights,omitempty"` // casillas a resaltar
	Task       *Task      `json:"task,omitempty"`
}

// Task es un ejercicio sobre la posición del paso. Hay tres tipos:
//   - "" (jugadas): el alumno mueve en el tablero (Moves o Goal "mate").
//   - "squares": el alumno toca en el tablero todas las casillas de Squares.
//   - "choice": pregunta con varias respuestas; Answer es la correcta.
type Task struct {
	Kind   string `json:"kind,omitempty"`
	Prompt string `json:"prompt"`
	// Moves alterna jugada del alumno y respuesta del rival, en UCI. Una
	// jugada del alumno puede tener alternativas separadas por "|".
	Moves []string `json:"moves,omitempty"`
	// Goal "mate": vale cualquier jugada que dé mate (Moves se ignora).
	Goal    string   `json:"goal,omitempty"`
	Hint    string   `json:"hint"`
	Success string   `json:"success"`
	Squares []string `json:"squares,omitempty"`
	Options []string `json:"options,omitempty"`
	Answer  int      `json:"answer"` // sin omitempty: 0 es una respuesta válida
}

var (
	once    sync.Once
	all     []Lesson
	loadErr error
)

// All devuelve las lecciones en orden.
func All() ([]Lesson, error) {
	once.Do(func() { loadErr = json.Unmarshal(rawJSON, &all) })
	return all, loadErr
}

// Board es una posición para el tablero de la lección.
type Board struct {
	FEN        string   `json:"fen"`
	Turn       string   `json:"turn"`
	LegalMoves []string `json:"legalMoves"`
	InCheck    bool     `json:"inCheck"` // solo se sabe tras una jugada (o si es mate)
	Checkmate  bool     `json:"checkmate"`
	Stalemate  bool     `json:"stalemate"`
	LastMove   string   `json:"lastMove"`
	SAN        string   `json:"san"`
}

// Describe calcula la información de una posición.
func Describe(fen string) (Board, error) {
	opt, err := chess.FEN(fen)
	if err != nil {
		return Board{}, err
	}
	return describe(chess.NewGame(opt).Position()), nil
}

// Play aplica una jugada UCI a la posición.
func Play(fen, uci string) (Board, error) {
	opt, err := chess.FEN(fen)
	if err != nil {
		return Board{}, err
	}
	pos := chess.NewGame(opt).Position()
	m := gameplay.FindMove(pos, uci)
	if m == nil {
		return Board{}, &IllegalMoveError{UCI: uci}
	}
	after := pos.Update(m)
	b := describe(after)
	b.LastMove = m.String()
	b.SAN = chess.AlgebraicNotation{}.Encode(pos, m)
	b.InCheck = strings.ContainsAny(b.SAN, "+#")
	return b, nil
}

// IllegalMoveError: la jugada no es legal en esa posición.
type IllegalMoveError struct{ UCI string }

func (e *IllegalMoveError) Error() string { return "jugada ilegal: " + e.UCI }

func describe(pos *chess.Position) Board {
	b := Board{FEN: pos.String(), Turn: "w", LegalMoves: []string{}}
	if pos.Turn() == chess.Black {
		b.Turn = "b"
	}
	for _, m := range pos.ValidMoves() {
		b.LegalMoves = append(b.LegalMoves, m.String())
	}
	switch pos.Status() {
	case chess.Checkmate:
		b.Checkmate = true
		b.InCheck = true
	case chess.Stalemate:
		b.Stalemate = true
	}
	return b
}
