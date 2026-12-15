// Package analisis revisa una partida con Stockfish: evalúa cada posición,
// califica cada jugada y calcula la precisión de cada jugador.
package analisis

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"teachess/functions/bot"
	"teachess/functions/coach"
	"teachess/functions/gameplay"
	"teachess/functions/openings"

	"github.com/notnil/chess"
)

// Version cambia cuando cambia el formato o el método del análisis, para
// poder recalcular análisis guardados con una versión anterior.
const Version = 4

// Límites de búsqueda por posición: suficiente para un análisis útil sin
// hacer esperar demasiado (una partida de 40 jugadas ≈ 20–40 s).
var Limits = bot.SearchLimits{Depth: 16, MoveTime: 500 * time.Millisecond}

// Calificaciones de jugada.
const (
	ClassBest       = "best"       // la jugada del motor
	ClassExcellent  = "excellent"  // casi igual de buena
	ClassGood       = "good"       // correcta
	ClassInaccuracy = "inaccuracy" // imprecisión
	ClassMistake    = "mistake"    // error
	ClassBlunder    = "blunder"    // error grave
)

// Eval es una evaluación desde el punto de vista de las blancas.
type Eval struct {
	CP     int    `json:"cp"`     // centipeones; en mates, ±10000 aprox.
	Mate   int    `json:"mate"`   // >0 mate de blancas, <0 de negras (si IsMate)
	IsMate bool   `json:"isMate"` //
	Text   string `json:"text"`   // "+1.25", "-0.40", "M3", "-M2", "1-0"
}

// Move es el análisis de una jugada.
type Move struct {
	Ply        int      `json:"ply"`   // 0 = primera jugada de blancas
	Color      string   `json:"color"` // "w" o "b"
	SAN        string   `json:"san"`
	UCI        string   `json:"uci"`
	FENBefore  string   `json:"fenBefore"`
	FENAfter   string   `json:"fenAfter"`
	EvalBefore Eval     `json:"evalBefore"`
	EvalAfter  Eval     `json:"evalAfter"`
	BestUCI    string   `json:"bestUci"`
	BestSAN    string   `json:"bestSan"`
	BestLine   []string `json:"bestLine"` // en SAN, empezando por la mejor jugada
	WinLoss    float64  `json:"winLoss"`  // % de probabilidad de ganar perdido con la jugada
	Accuracy   float64  `json:"accuracy"` // 0–100
	Class      string   `json:"class"`
	// Explanation son frases del maestro; las jugadas van entre {{ }} en SAN.
	Explanation []string `json:"explanation"`
}

// Summary resume las jugadas de un bando.
type Summary struct {
	Accuracy float64        `json:"accuracy"`
	Counts   map[string]int `json:"counts"`
}

// Game es el análisis completo de una partida.
type Game struct {
	Version int     `json:"version"`
	Moves   []Move  `json:"moves"`
	Evals   []Eval  `json:"evals"` // una por posición (jugadas + 1), para la gráfica
	White   Summary `json:"white"`
	Black   Summary `json:"black"`
}

// Progress informa del avance: done posiciones analizadas de total.
type Progress func(done, total int)

// AnalyzePGN analiza una partida en PGN con el motor dado.
func AnalyzePGN(ctx context.Context, eng *bot.Engine, pgn string, progress Progress) (Game, error) {
	opt, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return Game{}, fmt.Errorf("PGN inválido: %w", err)
	}
	g := chess.NewGame(opt)
	positions := g.Positions()
	moves := g.Moves()

	// 1. Evaluar todas las posiciones.
	infos := make([]PosInfo, len(positions))
	for i, pos := range positions {
		info, err := EvalPosition(ctx, eng, pos, Limits)
		if err != nil {
			return Game{}, err
		}
		infos[i] = info
		if progress != nil {
			progress(i+1, len(positions))
		}
	}

	// 2. Calificar cada jugada comparando la posición antes y después.
	res := Game{
		Version: Version,
		Moves:   make([]Move, 0, len(moves)),
		Evals:   make([]Eval, len(positions)),
		White:   Summary{Counts: map[string]int{}},
		Black:   Summary{Counts: map[string]int{}},
	}
	for i := range infos {
		res.Evals[i] = infos[i].Eval
	}
	var accW, accB []float64
	for i, m := range moves {
		mv := BuildMove(i, positions[i], m, positions[i+1], infos[i], infos[i+1])
		res.Moves = append(res.Moves, mv)
		if mv.Color == "w" {
			accW = append(accW, mv.Accuracy)
			res.White.Counts[mv.Class]++
		} else {
			accB = append(accB, mv.Accuracy)
			res.Black.Counts[mv.Class]++
		}
	}
	res.White.Accuracy = round1(mean(accW))
	res.Black.Accuracy = round1(mean(accB))
	return res, nil
}

// PosInfo es la evaluación de una posición.
type PosInfo struct {
	Eval Eval
	Best string   // mejor jugada en UCI
	PV   []string // mejor línea en UCI
}

// EvalPosition evalúa una posición (sin llamar al motor si ya terminó).
func EvalPosition(ctx context.Context, eng *bot.Engine, pos *chess.Position, lim bot.SearchLimits) (PosInfo, error) {
	if err := ctx.Err(); err != nil {
		return PosInfo{}, err
	}
	switch pos.Status() {
	case chess.Checkmate:
		return PosInfo{Eval: matedEval(pos.Turn())}, nil
	case chess.Stalemate:
		return PosInfo{Eval: toWhite(bot.Score{CP: 0}, pos.Turn())}, nil
	}
	a, err := eng.Analyze(ctx, pos.String(), lim)
	if err != nil {
		return PosInfo{}, err
	}
	return PosInfo{Eval: toWhite(a.Score, pos.Turn()), Best: a.BestMove, PV: a.PV}, nil
}

// BuildMove califica y explica la jugada m (de before a after).
func BuildMove(ply int, before *chess.Position, m *chess.Move, after *chess.Position, ib, ia PosInfo) Move {
	mover := before.Turn()
	uci := m.String()
	wpBefore := winPct(ib.Eval.CP, mover)
	wpAfter := winPct(ia.Eval.CP, mover)
	loss := math.Max(0, wpBefore-wpAfter)

	mv := Move{
		Ply:        ply,
		Color:      colorCode(mover),
		SAN:        chess.AlgebraicNotation{}.Encode(before, m),
		UCI:        uci,
		FENBefore:  before.String(),
		FENAfter:   after.String(),
		EvalBefore: ib.Eval,
		EvalAfter:  ia.Eval,
		BestUCI:    ib.Best,
		WinLoss:    round1(loss),
		Accuracy:   round1(moveAccuracy(loss)),
		Class:      classify(uci, ib.Best, loss),
	}
	mv.BestSAN, mv.BestLine = sanLine(before, ib.PV, 6)
	if mv.BestSAN == "" && ib.Best != "" {
		mv.BestSAN, _ = sanLine(before, []string{ib.Best}, 1)
	}
	mv.Explanation = coach.Explain(coach.Input{
		Before:     before,
		After:      after,
		Played:     m,
		BestPV:     ib.PV,
		ReplyPV:    ia.PV,
		Class:      mv.Class,
		MateBefore: moverMate(ib.Eval, mover),
		MateAfter:  moverMate(ia.Eval, mover),
	})
	if o, ok := openings.Lookup(after); ok && (mv.Class == ClassBest || mv.Class == ClassExcellent || mv.Class == ClassGood) {
		theory := fmt.Sprintf("Jugada de teoría: %s (%s).", o.Name, o.ECO)
		mv.Explanation = append([]string{theory}, mv.Explanation...)
	}
	if mv.Explanation == nil {
		mv.Explanation = []string{}
	}
	return mv
}

// moverMate pasa un mate (punto de vista blanco) al del bando c.
// Un jaque mate ya dado cuenta como 0 (no hay "mate en N" pendiente).
func moverMate(e Eval, c chess.Color) int {
	if !e.IsMate || e.Mate == 0 {
		return 0
	}
	if c == chess.Black {
		return -e.Mate
	}
	return e.Mate
}

// classify asigna la calificación según el % de victoria perdido.
// Umbrales similares a los de Lichess.
func classify(played, best string, loss float64) string {
	switch {
	case played == best:
		return ClassBest
	case loss >= 20:
		return ClassBlunder
	case loss >= 10:
		return ClassMistake
	case loss >= 5:
		return ClassInaccuracy
	case loss < 2:
		return ClassExcellent
	}
	return ClassGood
}

// winPct convierte centipeones (punto de vista blanco) en % de ganar para color.
// Fórmula de Lichess, ajustada con partidas reales.
func winPct(cpWhite int, color chess.Color) float64 {
	cp := float64(cpWhite)
	if cp > 1000 {
		cp = 1000
	} else if cp < -1000 {
		cp = -1000
	}
	w := 50 + 50*(2/(1+math.Exp(-0.00368208*cp))-1)
	if color == chess.Black {
		return 100 - w
	}
	return w
}

// moveAccuracy: 100 si no se pierde nada, baja rápido con errores grandes.
func moveAccuracy(loss float64) float64 {
	a := 103.1668*math.Exp(-0.04354*loss) - 3.1669
	return math.Max(0, math.Min(100, a))
}

// toWhite pasa una puntuación (punto de vista del que mueve) al de las blancas.
func toWhite(s bot.Score, turn chess.Color) Eval {
	sign := 1
	if turn == chess.Black {
		sign = -1
	}
	if s.IsMate {
		if s.Mate == 0 { // el que mueve está mateado
			return matedEval(turn)
		}
		mate := s.Mate * sign
		cp := 10000 - min(abs(mate), 100)*10
		if mate < 0 {
			cp = -cp
		}
		text := fmt.Sprintf("M%d", abs(mate))
		if mate < 0 {
			text = "-" + text
		}
		return Eval{CP: cp, Mate: mate, IsMate: true, Text: text}
	}
	cp := s.CP * sign
	return Eval{CP: cp, Text: fmt.Sprintf("%+.2f", float64(cp)/100)}
}

// matedEval: el bando turn está en jaque mate.
func matedEval(turn chess.Color) Eval {
	if turn == chess.White {
		return Eval{CP: -10000, IsMate: true, Text: "0-1"}
	}
	return Eval{CP: 10000, IsMate: true, Text: "1-0"}
}

// sanLine convierte una línea UCI en SAN, hasta max jugadas.
func sanLine(pos *chess.Position, pv []string, max int) (string, []string) {
	var line []string
	p := pos
	for i, u := range pv {
		if i >= max {
			break
		}
		m := gameplay.FindMove(p, u)
		if m == nil {
			break
		}
		line = append(line, chess.AlgebraicNotation{}.Encode(p, m))
		p = p.Update(m)
	}
	if len(line) == 0 {
		return "", nil
	}
	return line[0], line
}

func colorCode(c chess.Color) string {
	if c == chess.Black {
		return "b"
	}
	return "w"
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
