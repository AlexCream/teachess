// Package gameplay mantiene el estado de una partida: contra el bot o entre
// dos personas en el mismo equipo, desde la posición inicial o desde una
// posición personalizada.
// El backend es la fuente de verdad: el frontend solo muestra lo que
// devuelve State().
package gameplay

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"teachess/functions/openings"

	"teachess/functions/bot"

	"github.com/notnil/chess"
)

// State es lo que el frontend necesita para dibujar la partida.
type State struct {
	FEN         string   `json:"fen"`
	Turn        string   `json:"turn"`        // "w" o "b"
	PlayerColor string   `json:"playerColor"` // "w" o "b" (en modo dos jugadores, siempre "w")
	Mode        string   `json:"mode"`        // "bot" o "human"
	StartFEN    string   `json:"startFen"`    // "" si se empezó desde la posición inicial
	LegalMoves  []string `json:"legalMoves"`  // en UCI: "e2e4", "e7e8q"
	LastMove    string   `json:"lastMove"`    // en UCI, "" si no hay
	History     []string `json:"history"`     // en SAN: "e4", "Nf3", "O-O"
	InCheck     bool     `json:"inCheck"`
	Over        bool     `json:"over"`
	Result      string   `json:"result"` // "1-0", "0-1", "1/2-1/2", "*"
	Winner      string   `json:"winner"` // "player", "bot", "draw" o "" (dos jugadores: "white", "black", "draw")
	Reason      string   `json:"reason"` // motivo del final, en español
	Level       int      `json:"level"`
	PGN         string   `json:"pgn"`
	SavedID     int64    `json:"savedId"` // id en la BD cuando la partida terminó y se guardó
	Hints       int      `json:"hints"`   // pistas usadas en la partida

	Opening *openings.Opening `json:"opening"` // apertura reconocida (nil si ninguna)
}

// Modos de juego.
const (
	ModeBot   = "bot"
	ModeHuman = "human"
)

// Options configura una partida nueva.
type Options struct {
	Mode  string `json:"mode"`  // "bot" (por defecto) o "human"
	Color string `json:"color"` // "w", "b" o "random" (solo contra el bot)
	Level int    `json:"level"` // 1–10 (solo contra el bot)
	FEN   string `json:"fen"`   // posición de partida; "" = posición inicial
	Name  string `json:"name"`  // nombre del jugador (perfil); "" = "Jugador"
}

// Session es una partida.
type Session struct {
	game        *chess.Game
	mode        string
	startFEN    string   // "" = posición inicial
	moves       []string // jugadas en UCI, para poder deshacer
	sans        []string
	playerColor chess.Color
	level       bot.Level
	resigned    bool
	hints       int    // pistas usadas
	name        string // nombre del jugador
}

// ErrGameOver se devuelve al intentar jugar en una partida terminada.
var ErrGameOver = errors.New("la partida ya terminó")

// NewSession crea una partida contra el bot desde la posición inicial.
// color es "w", "b" o "random".
func NewSession(color string, level int) *Session {
	s, _ := NewSessionWith(Options{Mode: ModeBot, Color: color, Level: level})
	return s
}

// NewSessionWith crea una partida con las opciones dadas. Devuelve error si
// la posición de partida no es válida.
func NewSessionWith(o Options) (*Session, error) {
	mode := ModeBot
	if o.Mode == ModeHuman {
		mode = ModeHuman
	}
	start := ""
	if strings.TrimSpace(o.FEN) != "" {
		fen, err := ValidateFEN(o.FEN)
		if err != nil {
			return nil, err
		}
		if fen != chess.StartingPosition().String() {
			start = fen
		}
	}
	pc := chess.White
	switch o.Color {
	case "b":
		pc = chess.Black
	case "random":
		if rand.Intn(2) == 1 {
			pc = chess.Black
		}
	}
	if mode == ModeHuman {
		pc = chess.White
	}
	name := strings.TrimSpace(o.Name)
	if r := []rune(name); len(r) > 40 {
		name = string(r[:40])
	}
	if name == "" {
		name = "Jugador"
	}
	s := &Session{mode: mode, startFEN: start, playerColor: pc, level: bot.LevelByNumber(o.Level), name: name}
	s.game = s.newGame()
	return s, nil
}

// newGame crea la partida de la librería desde la posición de partida.
func (s *Session) newGame() *chess.Game {
	g := chess.NewGame()
	if s.startFEN != "" {
		if opt, err := chess.FEN(s.startFEN); err == nil { // ya validada
			g = chess.NewGame(opt)
			// Etiquetas estándar del PGN para partidas que no empiezan desde el principio.
			g.AddTagPair("SetUp", "1")
			g.AddTagPair("FEN", s.startFEN)
		}
	}
	// Nombres de los bandos, para que el PGN exportado diga quién jugó.
	white, black := s.name, fmt.Sprintf("Stockfish nivel %d", s.level.Number)
	if s.mode == ModeHuman {
		white, black = "Blancas", "Negras"
	} else if s.playerColor == chess.Black {
		white, black = black, white
	}
	g.AddTagPair("White", white)
	g.AddTagPair("Black", black)
	return g
}

// PlayerName es el nombre del jugador de la partida.
func (s *Session) PlayerName() string { return s.name }

// Human indica si es una partida entre dos personas.
func (s *Session) Human() bool { return s.mode == ModeHuman }

func (s *Session) Level() bot.Level { return s.level }
func (s *Session) FEN() string      { return s.game.FEN() }

func (s *Session) Over() bool { return s.game.Outcome() != chess.NoOutcome }

// IsPlayerTurn indica si le toca mover al jugador.
func (s *Session) IsPlayerTurn() bool {
	if s.Human() {
		return !s.Over()
	}
	return !s.Over() && s.game.Position().Turn() == s.playerColor
}

// Ply devuelve el número de medias jugadas hechas (sirve para detectar
// si la partida cambió mientras el bot pensaba).
func (s *Session) Ply() int { return len(s.moves) }

// Play aplica una jugada en notación UCI.
func (s *Session) Play(uci string) error {
	if s.Over() {
		return ErrGameOver
	}
	uci = strings.ToLower(strings.TrimSpace(uci))
	pos := s.game.Position()
	// Usar la jugada de ValidMoves(): trae todas las marcas (jaque, captura…),
	// que la decodificación UCI de la librería no pone.
	m := FindMove(pos, uci)
	if m == nil {
		return errors.New("jugada ilegal: " + uci)
	}
	san := chess.AlgebraicNotation{}.Encode(pos, m)
	if err := s.game.Move(m); err != nil {
		return errors.New("jugada ilegal: " + uci)
	}
	s.moves = append(s.moves, uci)
	s.sans = append(s.sans, san)
	s.autoClaimDraws()
	return nil
}

// RandomMove devuelve una jugada legal al azar (para los niveles bajos).
func (s *Session) RandomMove() string {
	valid := s.game.ValidMoves()
	if len(valid) == 0 {
		return ""
	}
	return valid[rand.Intn(len(valid))].String()
}

// autoClaimDraws reclama tablas por triple repetición o regla de 50
// jugadas, como haría cualquier servidor de ajedrez.
func (s *Session) autoClaimDraws() {
	if s.Over() {
		return
	}
	for _, m := range s.game.EligibleDraws() {
		if m == chess.ThreefoldRepetition || m == chess.FiftyMoveRule {
			_ = s.game.Draw(m)
			return
		}
	}
}

// Undo deshace hasta que vuelva a ser el turno del jugador, quitando al
// menos una jugada suya. No se puede deshacer tras rendirse.
func (s *Session) Undo() error {
	if s.resigned {
		return errors.New("no se puede deshacer después de rendirse")
	}
	n := len(s.moves)
	if s.Human() {
		// Entre dos personas se deshace solo la última jugada.
		if n == 0 {
			return errors.New("no hay jugadas que deshacer")
		}
		return s.replay(s.moves[:n-1])
	}
	// Quitar la última jugada del bot (si la hay) y la del jugador anterior.
	cut := n
	for cut > 0 {
		cut--
		if s.colorOfPly(cut) == s.playerColor {
			break
		}
	}
	if cut == n || s.colorOfPly(cut) != s.playerColor {
		return errors.New("no hay jugadas tuyas que deshacer")
	}
	return s.replay(s.moves[:cut])
}

// colorOfPly devuelve el color que hizo la media jugada i (0 = la primera).
func (s *Session) colorOfPly(i int) chess.Color {
	first := s.game.Positions()[0].Turn()
	if i%2 == 0 {
		return first
	}
	return first.Other()
}

func (s *Session) replay(moves []string) error {
	keep := append([]string(nil), moves...)
	s.game = s.newGame()
	s.moves = nil
	s.sans = nil
	for _, m := range keep {
		if err := s.Play(m); err != nil {
			return err
		}
	}
	return nil
}

// Resign hace que el jugador abandone.
func (s *Session) Resign() {
	if s.Over() {
		return
	}
	s.resigned = true
	if s.Human() {
		// Entre dos personas abandona el bando al que le toca mover.
		s.game.Resign(s.game.Position().Turn())
		return
	}
	s.game.Resign(s.playerColor)
}

// State devuelve una foto del estado actual para el frontend.
func (s *Session) State() State {
	pos := s.game.Position()
	st := State{
		FEN:         s.game.FEN(),
		Turn:        colorCode(pos.Turn()),
		PlayerColor: colorCode(s.playerColor),
		Mode:        s.mode,
		StartFEN:    s.startFEN,
		History:     append([]string{}, s.sans...),
		Result:      s.game.Outcome().String(),
		Level:       s.level.Number,
		PGN:         s.game.String(),
		LegalMoves:  []string{},
		Hints:       s.hints,
	}
	fens := make([]string, 0, len(s.game.Positions()))
	for _, p := range s.game.Positions() {
		fens = append(fens, p.String())
	}
	st.Opening = openings.ForGame(fens)
	if n := len(s.moves); n > 0 {
		st.LastMove = s.moves[n-1]
		last := s.game.Moves()[n-1]
		st.InCheck = last.HasTag(chess.Check)
	}

	if s.Over() {
		st.Over = true
		st.Reason = reasonText(s.game.Method())
		switch s.game.Outcome() {
		case chess.Draw:
			st.Winner = "draw"
		case chess.WhiteWon:
			st.Winner = s.winnerFor(chess.White)
		case chess.BlackWon:
			st.Winner = s.winnerFor(chess.Black)
		}
	} else {
		for _, m := range s.game.ValidMoves() {
			st.LegalMoves = append(st.LegalMoves, m.String())
		}
	}
	return st
}

// FindMove devuelve la jugada legal de pos que corresponde a uci, o nil.
func FindMove(pos *chess.Position, uci string) *chess.Move {
	uci = strings.ToLower(strings.TrimSpace(uci))
	for _, v := range pos.ValidMoves() {
		if v.String() == uci {
			return v
		}
	}
	return nil
}

func colorCode(c chess.Color) string {
	if c == chess.Black {
		return "b"
	}
	return "w"
}

func (s *Session) winnerFor(won chess.Color) string {
	if s.Human() {
		if won == chess.White {
			return "white"
		}
		return "black"
	}
	if won == s.playerColor {
		return "player"
	}
	return "bot"
}

func reasonText(m chess.Method) string {
	switch m {
	case chess.Checkmate:
		return "Jaque mate"
	case chess.Resignation:
		return "Abandono"
	case chess.Stalemate:
		return "Tablas por ahogado"
	case chess.ThreefoldRepetition, chess.FivefoldRepetition:
		return "Tablas por repetición"
	case chess.FiftyMoveRule, chess.SeventyFiveMoveRule:
		return "Tablas por la regla de 50 jugadas"
	case chess.InsufficientMaterial:
		return "Tablas por material insuficiente"
	case chess.DrawOffer:
		return "Tablas de mutuo acuerdo"
	}
	return ""
}

// Position devuelve la posición actual (inmutable: se puede usar fuera del lock).
func (s *Session) Position() *chess.Position { return s.game.Position() }

// LastPlayerMove devuelve la última jugada del jugador con la posición
// anterior y la posterior. ok es false si aún no ha jugado.
func (s *Session) LastPlayerMove() (ply int, before *chess.Position, m *chess.Move, after *chess.Position, ok bool) {
	positions := s.game.Positions()
	moves := s.game.Moves()
	for i := len(moves) - 1; i >= 0; i-- {
		// Entre dos personas, el maestro comenta la última jugada de cualquiera.
		if s.Human() || positions[i].Turn() == s.playerColor {
			return i, positions[i], moves[i], positions[i+1], true
		}
	}
	return 0, nil, nil, nil, false
}

// UseHint cuenta una pista usada y devuelve el total.
func (s *Session) UseHint() int {
	s.hints++
	return s.hints
}
