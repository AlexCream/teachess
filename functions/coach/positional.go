package coach

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/notnil/chess"
)

// Razones posicionales: qué hace una jugada aunque no gane material.
// Cada razón es una frase en tercera persona con la jugada como sujeto
// ("{{Nc3}} desarrolla el caballo y controla d5 y e4"), así sirve tanto
// para elogiar la jugada hecha como para explicar la que era mejor.

var centerSquares = []chess.Square{chess.D4, chess.E4, chess.D5, chess.E5}

// reasons devuelve hasta max razones, de la más a la menos importante.
func reasons(before *chess.Position, m *chess.Move, max int) []string {
	after := before.Update(m)
	b, a := before.Board(), after.Board()
	mover := before.Turn()
	p := b.Piece(m.S1())
	if p == chess.NoPiece {
		return nil
	}
	early := fullMove(before) <= 15
	var out []string
	add := func(s string) {
		if s != "" && len(out) < max {
			out = append(out, s)
		}
	}

	// Enroque.
	if m.HasTag(chess.KingSideCastle) || m.HasTag(chess.QueenSideCastle) {
		add("pone tu rey a salvo y saca la torre")
	}

	// Pone a salvo o defiende una pieza que estaba en peligro.
	add(savesPiece(b, a, m, mover))

	// Captura (cambios y recapturas: la táctica ya se explica aparte).
	if pt, ok := captured(before, m); ok {
		if isRecapture(before, after) {
			add(fmt.Sprintf("recupera el material capturando %s de %s", withArticle(pt), m.S2()))
		} else {
			add(fmt.Sprintf("captura %s de %s", withArticle(pt), m.S2()))
		}
	}

	// Amenaza algo del rival.
	if t := newThreats(b, a, m.S2(), mover); len(t) > 0 {
		add("amenaza " + listTargets(a, t, false))
	}

	// Peón pasado que avanza.
	if p.Type() == chess.Pawn && isPassed(a, m.S2(), mover) && relRank(m.S2(), mover) >= 4 {
		add("empuja tu peón pasado hacia la coronación")
	}

	// Desarrollo y control del centro (apertura y comienzo del medio juego).
	if early {
		if (p.Type() == chess.Knight || p.Type() == chess.Bishop) && relRank(m.S1(), mover) == 0 {
			add("desarrolla " + withArticle(p.Type()))
			if c := newCenterControl(b, a, m); len(c) > 0 {
				add("controla " + squaresText(c))
			}
		} else if p.Type() == chess.Pawn {
			if isCenter(m.S2()) {
				add("ocupa el centro con un peón")
			} else if c := newCenterControl(b, a, m); len(c) > 0 {
				add("controla " + squaresText(c))
			}
			if freed := freedPieces(b, a, mover); freed != "" {
				add("abre paso a " + freed)
			}
		}
		if prepCastle(b, a, mover) {
			add("deja libre el camino para enrocar")
		}
	}

	if len(out) == max {
		return out
	}

	// Torre a columna abierta o semiabierta.
	if p.Type() == chess.Rook && m.S1().File() != m.S2().File() {
		switch fileState(a, m.S2().File(), mover) {
		case "open":
			add("lleva la torre a una columna abierta")
		case "half":
			add("lleva la torre a una columna semiabierta")
		}
	}

	// La pieza gana actividad (solo si no hay nada más concreto que decir).
	if len(out) == 0 && p.Type() != chess.Pawn && p.Type() != chess.King {
		from, to := mobility(b, m.S1()), mobility(a, m.S2())
		if to-from >= 4 {
			add(fmt.Sprintf("activa %s: pasa de controlar %d a %d casillas", yours(p.Type()), from, to))
		}
	}

	if m.HasTag(chess.Check) {
		add("da jaque")
	}
	return out
}

// sentence: "{{Nc3}} desarrolla el caballo y controla d5."
func sentence(san string, rs []string) string {
	return wrap(san) + " " + joinSpanish(rs) + "."
}

// savesPiece: la jugada salva una pieza propia que estaba en peligro.
func savesPiece(b, a *chess.Board, m *chess.Move, mover chess.Color) string {
	p := b.Piece(m.S1())
	if p.Type() != chess.King && isHanging(b, m.S1()) && !isHanging(a, m.S2()) {
		return fmt.Sprintf("pone a salvo %s %s", yours(p.Type()), attackedWord(p.Type()))
	}
	for i := 0; i < 64; i++ {
		s := chess.Square(i)
		q := b.Piece(s)
		if q == chess.NoPiece || q.Color() != mover || s == m.S1() || q.Type() == chess.King {
			continue
		}
		if isHanging(b, s) && !isHanging(a, s) && a.Piece(s) == q {
			return fmt.Sprintf("defiende %s %s en %s", yours(q.Type()), attackedWord(q.Type()), s)
		}
	}
	return ""
}

func attackedWord(pt chess.PieceType) string {
	if pt == chess.Queen || pt == chess.Rook {
		return "atacada"
	}
	return "atacado"
}

// newThreats: piezas rivales que la pieza movida amenaza ganar y que antes
// no estaban amenazadas.
func newThreats(b, a *chess.Board, to chess.Square, mover chess.Color) []chess.Square {
	var out []chess.Square
	for _, s := range threatened(a, to, other(mover)) {
		if a.Piece(s).Type() == chess.King {
			continue
		}
		if !isHanging(b, s) || b.Piece(s) != a.Piece(s) {
			out = append(out, s)
		}
	}
	return out
}

// newCenterControl: casillas centrales que la pieza movida pasa a controlar.
func newCenterControl(b, a *chess.Board, m *chess.Move) []chess.Square {
	before := map[chess.Square]bool{}
	for _, s := range attacks(b, m.S1()) {
		before[s] = true
	}
	var out []chess.Square
	for _, s := range attacks(a, m.S2()) {
		if isCenter(s) && !before[s] {
			out = append(out, s)
		}
	}
	return out
}

func isCenter(s chess.Square) bool {
	for _, c := range centerSquares {
		if s == c {
			return true
		}
	}
	return false
}

func squaresText(sq []chess.Square) string {
	names := make([]string, len(sq))
	for i, s := range sq {
		names[i] = s.String()
	}
	if len(sq) == 1 {
		return "la casilla central " + names[0]
	}
	return "las casillas centrales " + joinSpanish(names)
}

// freedPieces: alfiles o dama propios que estaban encerrados y ahora pueden salir.
func freedPieces(b, a *chess.Board, mover chess.Color) string {
	var parts []string
	seen := map[chess.PieceType]bool{}
	for _, want := range []chess.PieceType{chess.Bishop, chess.Queen} {
		for i := 0; i < 64; i++ {
			s := chess.Square(i)
			q := a.Piece(s)
			if q.Type() != want || q.Color() != mover || b.Piece(s) != q {
				continue
			}
			if mobility(b, s) == 0 && mobility(a, s) > 0 && !seen[q.Type()] {
				seen[q.Type()] = true
				parts = append(parts, yours(q.Type()))
			}
		}
	}
	return joinSpanish(parts)
}

// prepCastle: tras la jugada quedan libres las casillas entre rey y torre
// de algún enroque que todavía está permitido y antes no lo estaban.
func prepCastle(b, a *chess.Board, mover chess.Color) bool {
	rank := 0
	if mover == chess.Black {
		rank = 7
	}
	king := sq(4, rank)
	if a.Piece(king).Type() != chess.King || a.Piece(king).Color() != mover {
		return false
	}
	sides := []struct {
		rookFile int
		between  []int
	}{{7, []int{5, 6}}, {0, []int{1, 2, 3}}}
	for _, sd := range sides {
		r := a.Piece(sq(sd.rookFile, rank))
		if r.Type() != chess.Rook || r.Color() != mover {
			continue
		}
		if emptySquares(a, sd.between, rank) && !emptySquares(b, sd.between, rank) {
			return true
		}
	}
	return false
}

func emptySquares(b *chess.Board, files []int, rank int) bool {
	for _, f := range files {
		if b.Piece(sq(f, rank)) != chess.NoPiece {
			return false
		}
	}
	return true
}

// fileState: "open" sin peones, "half" sin peones propios, "" otra cosa.
func fileState(b *chess.Board, file chess.File, mover chess.Color) string {
	mine, theirs := false, false
	for r := 0; r < 8; r++ {
		p := b.Piece(sq(int(file), r))
		if p.Type() == chess.Pawn {
			if p.Color() == mover {
				mine = true
			} else {
				theirs = true
			}
		}
	}
	switch {
	case !mine && !theirs:
		return "open"
	case !mine:
		return "half"
	}
	return ""
}

// isPassed: ningún peón rival delante en su columna ni en las de al lado.
func isPassed(b *chess.Board, s chess.Square, c chess.Color) bool {
	f, r := int(s.File()), int(s.Rank())
	dir := 1
	if c == chess.Black {
		dir = -1
	}
	for df := -1; df <= 1; df++ {
		for nr := r + dir; nr >= 0 && nr < 8; nr += dir {
			if !onBoard(f+df, nr) {
				continue
			}
			p := b.Piece(sq(f+df, nr))
			if p.Type() == chess.Pawn && p.Color() != c {
				return false
			}
		}
	}
	return true
}

// relRank: fila desde el punto de vista de c (0 = su primera fila).
func relRank(s chess.Square, c chess.Color) int {
	if c == chess.Black {
		return 7 - int(s.Rank())
	}
	return int(s.Rank())
}

// mobility: casillas que ataca la pieza en s y no ocupa una pieza propia.
func mobility(b *chess.Board, s chess.Square) int {
	p := b.Piece(s)
	n := 0
	for _, t := range attacks(b, s) {
		if q := b.Piece(t); q == chess.NoPiece || q.Color() != p.Color() {
			n++
		}
	}
	return n
}

func fullMove(pos *chess.Position) int {
	f := strings.Fields(pos.String())
	if len(f) < 6 {
		return 1
	}
	n, err := strconv.Atoi(f[5])
	if err != nil {
		return 1
	}
	return n
}

// isRecapture: ibas perdiendo material y la captura lo iguala (o casi):
// es la segunda mitad de un cambio, no una pieza regalada.
func isRecapture(before, after *chess.Position) bool {
	mover := before.Turn()
	return balance(before.Board(), mover) < 0 && balance(after.Board(), mover) >= -1
}
