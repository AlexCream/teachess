package puzzles

import (
	"errors"
	"fmt"

	"teachess/functions/gameplay"

	"github.com/notnil/chess"
)

// Result de una jugada del jugador.
const (
	Correct = "correct" // buena, el rival responde después
	Wrong   = "wrong"   // no es la solución; se puede volver a intentar
	Solved  = "solved"  // puzzle terminado
)

// Session es un puzzle en curso.
type Session struct {
	P           Puzzle
	game        *chess.Game
	step        int // índice en P.Moves de la siguiente jugada
	playerColor chess.Color
	history     []string // SAN desde la posición del puzzle
	lastMove    string

	Mistakes     int
	Hints        int
	Replay       bool // ya se había intentado: no cuenta para el rating
	ShownAnswer  bool
	Done         bool
	finishedOnce bool
}

// NewSession prepara el puzzle y juega la jugada inicial del rival.
func NewSession(p Puzzle) (*Session, error) {
	opt, err := chess.FEN(p.FEN)
	if err != nil {
		return nil, fmt.Errorf("puzzle %s: %w", p.ID, err)
	}
	s := &Session{P: p, game: chess.NewGame(opt)}
	if err := s.apply(p.Moves[0]); err != nil {
		return nil, err
	}
	s.step = 1
	s.playerColor = s.game.Position().Turn()
	return s, nil
}

func (s *Session) apply(uci string) error {
	pos := s.game.Position()
	m := gameplay.FindMove(pos, uci)
	if m == nil {
		return fmt.Errorf("puzzle %s: jugada ilegal %s", s.P.ID, uci)
	}
	san := chess.AlgebraicNotation{}.Encode(pos, m)
	if err := s.game.Move(m); err != nil {
		return err
	}
	s.history = append(s.history, san)
	s.lastMove = uci
	return nil
}

// StartPosition devuelve la posición que ve el jugador (tras la jugada del
// rival) y su color, sin crear una sesión.
func (p Puzzle) StartPosition() (fen, color string, err error) {
	opt, err := chess.FEN(p.FEN)
	if err != nil {
		return "", "", err
	}
	pos := chess.NewGame(opt).Position()
	m := gameplay.FindMove(pos, p.Moves[0])
	if m == nil {
		return "", "", fmt.Errorf("puzzle %s: jugada ilegal %s", p.ID, p.Moves[0])
	}
	after := pos.Update(m)
	return after.String(), colorCode(after.Turn()), nil
}

// Position devuelve la posición actual.
func (s *Session) Position() *chess.Position { return s.game.Position() }

// PlayerColor es el bando que resuelve.
func (s *Session) PlayerColor() chess.Color { return s.playerColor }

// Failed indica que el puzzle no se resolvió limpio (error o solución vista).
func (s *Session) Failed() bool { return s.Mistakes > 0 || s.ShownAnswer }

// Expected es la siguiente jugada de la solución ("" si no toca al jugador).
func (s *Session) Expected() string {
	if s.Done || s.step >= len(s.P.Moves) || s.game.Position().Turn() != s.playerColor {
		return ""
	}
	return s.P.Moves[s.step]
}

// Play intenta una jugada del jugador. Si no es la solución, no se juega.
// Como en Lichess, cualquier jugada que da mate también vale.
func (s *Session) Play(uci string) (string, error) {
	exp := s.Expected()
	if exp == "" {
		return "", errors.New("ahora no te toca mover")
	}
	pos := s.game.Position()
	m := gameplay.FindMove(pos, uci)
	if m == nil {
		return "", fmt.Errorf("jugada ilegal: %s", uci)
	}
	mates := pos.Update(m).Status() == chess.Checkmate
	if uci != exp && !mates {
		s.Mistakes++
		return Wrong, nil
	}
	if err := s.apply(uci); err != nil {
		return "", err
	}
	s.step++
	if mates || s.step >= len(s.P.Moves) {
		s.Done = true
		return Solved, nil
	}
	return Correct, nil
}

// Reply juega la respuesta del rival, si le toca.
func (s *Session) Reply() (bool, error) {
	if s.Done || s.step >= len(s.P.Moves) || s.game.Position().Turn() == s.playerColor {
		return false, nil
	}
	if err := s.apply(s.P.Moves[s.step]); err != nil {
		return false, err
	}
	s.step++
	return true, nil
}

// ShowSolution juega lo que queda de la solución y termina el puzzle.
// Devuelve las jugadas jugadas en SAN.
func (s *Session) ShowSolution() ([]string, error) {
	s.ShownAnswer = true
	from := len(s.history)
	for !s.Done && s.step < len(s.P.Moves) {
		if err := s.apply(s.P.Moves[s.step]); err != nil {
			return nil, err
		}
		s.step++
	}
	s.Done = true
	return s.history[from:], nil
}

// Finish marca el puzzle como contado; devuelve false si ya se contó.
func (s *Session) Finish() bool {
	if !s.Done || s.finishedOnce {
		return false
	}
	s.finishedOnce = true
	return true
}

// MovesSAN devuelve la solución completa (sin la jugada inicial del rival)
// en SAN, con la jugada inicial aparte.
func (s *Session) MovesSAN() (setup string, solution []string) {
	opt, err := chess.FEN(s.P.FEN)
	if err != nil {
		return "", nil
	}
	g := chess.NewGame(opt)
	for i, uci := range s.P.Moves {
		pos := g.Position()
		m := gameplay.FindMove(pos, uci)
		if m == nil {
			break
		}
		san := chess.AlgebraicNotation{}.Encode(pos, m)
		if i == 0 {
			setup = san
		} else {
			solution = append(solution, san)
		}
		if g.Move(m) != nil {
			break
		}
	}
	return setup, solution
}

// State es lo que ve el frontend.
type State struct {
	ID          string   `json:"id"`
	Rating      int      `json:"rating"`
	SetupFEN    string   `json:"setupFen"`  // antes de la jugada del rival
	SetupMove   string   `json:"setupMove"` // la jugada del rival (UCI)
	FEN         string   `json:"fen"`
	Turn        string   `json:"turn"`
	PlayerColor string   `json:"playerColor"`
	LegalMoves  []string `json:"legalMoves"`
	LastMove    string   `json:"lastMove"`
	InCheck     bool     `json:"inCheck"`
	History     []string `json:"history"`
	Done        bool     `json:"done"`
	Failed      bool     `json:"failed"`
	Mistakes    int      `json:"mistakes"`
	Hints       int      `json:"hints"`
	Replay      bool     `json:"replay"`
	Themes      []Theme  `json:"themes"`   // solo al terminar
	Solution    []string `json:"solution"` // solo al terminar, en SAN
}

// State devuelve el estado para el frontend.
func (s *Session) State() State {
	pos := s.game.Position()
	st := State{
		ID: s.P.ID, Rating: s.P.Rating, SetupFEN: s.P.FEN, SetupMove: s.P.Moves[0],
		FEN: pos.String(), Turn: colorCode(pos.Turn()), PlayerColor: colorCode(s.playerColor),
		LastMove: s.lastMove, History: append([]string(nil), s.history...),
		Done: s.Done, Failed: s.Failed(), Mistakes: s.Mistakes, Hints: s.Hints, Replay: s.Replay,
		LegalMoves: []string{},
	}
	if len(s.game.Moves()) > 0 {
		st.InCheck = s.game.Moves()[len(s.game.Moves())-1].HasTag(chess.Check)
	}
	if !s.Done && pos.Turn() == s.playerColor {
		for _, m := range pos.ValidMoves() {
			st.LegalMoves = append(st.LegalMoves, m.String())
		}
	}
	if s.Done {
		st.Themes = Describe(s.P.Themes)
		_, st.Solution = s.MovesSAN()
	}
	return st
}

func colorCode(c chess.Color) string {
	if c == chess.Black {
		return "b"
	}
	return "w"
}
