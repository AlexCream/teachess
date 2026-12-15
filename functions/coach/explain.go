package coach

import (
	"fmt"
	"strings"

	"github.com/notnil/chess"
)

// Input es lo que el maestro necesita saber de una jugada.
// Las líneas (PV) vienen de Stockfish en notación UCI.
type Input struct {
	Before  *chess.Position // posición antes de la jugada
	After   *chess.Position // posición después
	Played  *chess.Move     // jugada hecha (de ValidMoves, con sus marcas)
	BestPV  []string        // mejor línea desde Before
	ReplyPV []string        // mejor línea del rival desde After
	Class   string          // calificación (best, excellent, good, inaccuracy, mistake, blunder)

	// Mates desde el punto de vista del que movió: >0 da mate en N,
	// <0 recibe mate en N, 0 no hay mate a la vista.
	MateBefore int
	MateAfter  int
}

// Explain devuelve frases cortas que explican la jugada. Las jugadas van
// entre {{ }} en SAN (p. ej. "{{Nf3}}") para que el frontend las muestre
// con figuras.
func Explain(in Input) []string {
	if in.Before == nil || in.After == nil || in.Played == nil {
		return nil
	}
	switch in.Class {
	case "best", "excellent", "good":
		return explainGood(in)
	}
	return explainBad(in)
}

func explainGood(in Input) []string {
	var out []string
	mover := in.Before.Turn()
	if in.After.Status() == chess.Checkmate {
		return []string{"¡Jaque mate!"}
	}
	// Captura de una pieza (no peón) que el rival dejó sin defensa.
	if pt, ok := captured(in.Before, in.Played); ok && pt != chess.Pawn && (in.Class == "best" || in.Class == "excellent") && !isRecapture(in.Before, in.After) {
		if isHanging(in.Before.Board(), in.Played.S2()) {
			out = append(out, fmt.Sprintf("Bien visto: capturas %s, que estaba sin defensa.", withArticle(pt)))
		}
	}
	if t := forkTargets(in.After.Board(), in.Played.S2()); t != nil && hasEnemy(in.After.Board(), t, mover) {
		out = append(out, fmt.Sprintf("¡Horquilla! Atacas %s a la vez.", listTargets(in.After.Board(), t, false)))
	}
	// Avisar solo cuando aparece un mate corto que antes no había.
	if in.MateAfter > 0 && in.MateAfter <= 5 && in.MateBefore <= 0 {
		out = append(out, fmt.Sprintf("Ahora tienes mate en %d.", in.MateAfter))
	}
	if len(out) > 0 {
		return out
	}
	// Sin táctica: explicar qué hace la jugada en la posición.
	san := chess.AlgebraicNotation{}.Encode(in.Before, in.Played)
	if rs := reasons(in.Before, in.Played, 3); len(rs) > 0 {
		out = append(out, sentence(san, rs))
	}
	// Y, si es la del motor, cuál es la idea que sigue.
	if in.Class == "best" || in.Class == "excellent" {
		if line := sanLine(in.After, in.ReplyPV, 2); len(line) == 2 {
			out = append(out, fmt.Sprintf("La idea: si el rival responde %s, sigues con %s.", wrap(line[0]), wrap(line[1])))
		}
	}
	return out
}

func explainBad(in Input) []string {
	mover := in.Before.Turn()
	var out []string

	// 1. Permite mate.
	if in.MateAfter < 0 {
		n := -in.MateAfter
		line := sanLine(in.After, in.ReplyPV, 2*n-1)
		s := fmt.Sprintf("Esta jugada permite mate en %d", n)
		if len(line) > 0 {
			s += ": " + joinMoves(line)
		}
		out = append(out, s+".")
		if in.MateBefore > 0 {
			out = append(out, fmt.Sprintf("Además, tú tenías mate en %d con %s.", in.MateBefore, firstMove(in.Before, in.BestPV)))
		}
		return out
	}

	// 2. Mate desaprovechado.
	if in.MateBefore > 0 && in.MateAfter <= 0 {
		out = append(out, fmt.Sprintf("Tenías mate en %d empezando con %s.", in.MateBefore, firstMove(in.Before, in.BestPV)))
	}

	// 3. Material perdido: comparar cómo acaba la mejor línea con cómo
	// acaba la partida tras tu jugada y la mejor respuesta del rival.
	endBest := playLine(in.Before, in.BestPV, 6)
	endReply := playLine(in.After, in.ReplyPV, 5)
	lost := balance(endBest.Board(), mover) - balance(endReply.Board(), mover)

	reply := moveOf(in.After, in.ReplyPV)
	if lost >= 2 && reply != nil {
		replySAN := wrap(chess.AlgebraicNotation{}.Encode(in.After, reply))
		victim := in.After.Board().Piece(reply.S2())
		afterReply := in.After.Update(reply)
		switch {
		case victim != chess.NoPiece && victim.Color() == mover && isHanging(in.After.Board(), reply.S2()):
			out = append(out, fmt.Sprintf("Dejas %s en %s sin defensa: %s %s captura.",
				yours(victim.Type()), reply.S2(), replySAN, pronoun(victim.Type())))
			if lost > pieceValue[victim.Type()]+1 {
				if txt := lostPieces(endBest.Board(), endReply.Board(), mover); txt != "" {
					out = append(out, fmt.Sprintf("Y no acaba ahí: en total pierdes %s.", txt))
				}
			}
		case forkTargets(afterReply.Board(), reply.S2()) != nil:
			t := forkTargets(afterReply.Board(), reply.S2())
			out = append(out, fmt.Sprintf("Permites una horquilla: %s ataca %s a la vez.",
				replySAN, listTargets(afterReply.Board(), t, true)))
		default:
			if lostTxt := lostPieces(endBest.Board(), endReply.Board(), mover); lostTxt != "" {
				out = append(out, fmt.Sprintf("Tras %s acabas perdiendo %s.", replySAN, lostTxt))
			} else {
				out = append(out, fmt.Sprintf("Tras %s pierdes material.", replySAN))
			}
		}
	}

	// 4. Oportunidad desaprovechada.
	if best := moveOf(in.Before, in.BestPV); best != nil && len(out) == 0 {
		bestSAN := wrap(chess.AlgebraicNotation{}.Encode(in.Before, best))
		afterBest := in.Before.Update(best)
		if pt, ok := captured(in.Before, best); ok && isHanging(in.Before.Board(), best.S2()) {
			out = append(out, fmt.Sprintf("Podías capturar %s en %s, que estaba sin defensa, con %s.",
				withArticle(pt), best.S2(), bestSAN))
		} else if t := forkTargets(afterBest.Board(), best.S2()); t != nil {
			out = append(out, fmt.Sprintf("Había una horquilla: %s atacaba %s a la vez.",
				bestSAN, listTargets(afterBest.Board(), t, false)))
		}
	}

	// 5. Si no encontramos nada concreto: la amenaza que permites...
	if len(out) == 0 && reply != nil && (in.Class == "mistake" || in.Class == "blunder") {
		replySAN := wrap(chess.AlgebraicNotation{}.Encode(in.After, reply))
		if t := threatened(in.After.Update(reply).Board(), reply.S2(), mover); len(t) > 0 {
			out = append(out, fmt.Sprintf("Tras %s el rival amenaza %s.",
				replySAN, listTargets(in.After.Update(reply).Board(), t, true)))
		}
	}
	// 6. ...o qué hacía mejor la jugada recomendada.
	if best := moveOf(in.Before, in.BestPV); len(out) == 0 && best != nil {
		if rs := reasons(in.Before, best, 2); len(rs) > 0 {
			bestSAN := chess.AlgebraicNotation{}.Encode(in.Before, best)
			out = append(out, fmt.Sprintf("Era mejor %s, que %s.", wrap(bestSAN), joinSpanish(rs)))
		}
	}
	if len(out) == 0 && reply != nil && (in.Class == "mistake" || in.Class == "blunder") {
		out = append(out, fmt.Sprintf("Fíjate en la respuesta del rival: %s.", wrap(chess.AlgebraicNotation{}.Encode(in.After, reply))))
	}
	return out
}

// threatened: piezas de c que ataca la pieza en from y que se pueden
// capturar con ganancia.
func threatened(b *chess.Board, from chess.Square, c chess.Color) []chess.Square {
	var out []chess.Square
	for _, a := range attacks(b, from) {
		p := b.Piece(a)
		if p != chess.NoPiece && p.Color() == c && isHanging(b, a) {
			out = append(out, a)
		}
	}
	return out
}

// captured indica qué pieza captura m en pos (si captura algo).
func captured(pos *chess.Position, m *chess.Move) (chess.PieceType, bool) {
	if m.HasTag(chess.EnPassant) {
		return chess.Pawn, true
	}
	p := pos.Board().Piece(m.S2())
	if p == chess.NoPiece {
		return chess.NoPieceType, false
	}
	return p.Type(), true
}

func hasEnemy(b *chess.Board, squares []chess.Square, mover chess.Color) bool {
	for _, s := range squares {
		if b.Piece(s).Color() != mover {
			return true
		}
	}
	return false
}

// listTargets: "el rey en e8 y la torre en a8" o "tu dama en d1 y tu torre en a1".
func listTargets(b *chess.Board, squares []chess.Square, yoursForm bool) string {
	var parts []string
	for _, s := range squares {
		pt := b.Piece(s).Type()
		name := withArticle(pt)
		if yoursForm {
			name = yours(pt)
		}
		parts = append(parts, fmt.Sprintf("%s en %s", name, s))
	}
	return joinSpanish(parts)
}

// lostPieces describe qué piezas de c faltan en got respecto a want.
func lostPieces(want, got *chess.Board, c chess.Color) string {
	w, g := pieceCounts(want, c), pieceCounts(got, c)
	var parts []string
	for _, pt := range []chess.PieceType{chess.Queen, chess.Rook, chess.Bishop, chess.Knight, chess.Pawn} {
		if d := w[pt] - g[pt]; d > 0 {
			if d == 1 {
				parts = append(parts, "un "+pieceName[pt])
				if pt == chess.Queen || pt == chess.Rook {
					parts[len(parts)-1] = "una " + pieceName[pt]
				}
			} else {
				parts = append(parts, fmt.Sprintf("%d %s", d, plural(pt)))
			}
		}
	}
	return joinSpanish(parts)
}

func plural(pt chess.PieceType) string {
	switch pt {
	case chess.Pawn:
		return "peones"
	case chess.Rook:
		return "torres"
	case chess.Queen:
		return "damas"
	}
	return pieceName[pt] + "s"
}

func pronoun(pt chess.PieceType) string {
	if pt == chess.Queen || pt == chess.Rook {
		return "la"
	}
	return "lo"
}

func joinSpanish(parts []string) string {
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " y " + parts[len(parts)-1]
}

// findMove busca la jugada legal uci en pos (con todas sus marcas).
func findMove(pos *chess.Position, uci string) *chess.Move {
	for _, m := range pos.ValidMoves() {
		if m.String() == uci {
			return m
		}
	}
	return nil
}

func moveOf(pos *chess.Position, pv []string) *chess.Move {
	if len(pv) == 0 {
		return nil
	}
	return findMove(pos, pv[0])
}

// playLine juega hasta n jugadas de pv desde pos y devuelve la posición final.
func playLine(pos *chess.Position, pv []string, n int) *chess.Position {
	p := pos
	for i, u := range pv {
		if i >= n {
			break
		}
		m := findMove(p, u)
		if m == nil {
			break
		}
		p = p.Update(m)
	}
	return p
}

// sanLine convierte hasta n jugadas de pv a SAN.
func sanLine(pos *chess.Position, pv []string, n int) []string {
	var out []string
	p := pos
	for i, u := range pv {
		if i >= n {
			break
		}
		m := findMove(p, u)
		if m == nil {
			break
		}
		out = append(out, chess.AlgebraicNotation{}.Encode(p, m))
		p = p.Update(m)
	}
	return out
}

func firstMove(pos *chess.Position, pv []string) string {
	l := sanLine(pos, pv, 1)
	if len(l) == 0 {
		return "la jugada correcta"
	}
	return wrap(l[0])
}

func wrap(san string) string { return "{{" + san + "}}" }

func joinMoves(sans []string) string {
	out := make([]string, len(sans))
	for i, s := range sans {
		out[i] = wrap(s)
	}
	return strings.Join(out, " ")
}
