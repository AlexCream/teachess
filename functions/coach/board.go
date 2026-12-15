// Package coach convierte el análisis de Stockfish en explicaciones para
// humanos: detecta piezas colgadas, horquillas, material perdido o ganado
// y mates, y los describe en español.
package coach

import (
	"github.com/notnil/chess"
)

// Valor de las piezas en peones (el rey no cuenta para el material).
var pieceValue = map[chess.PieceType]int{
	chess.Pawn: 1, chess.Knight: 3, chess.Bishop: 3, chess.Rook: 5, chess.Queen: 9, chess.King: 0,
}

var pieceName = map[chess.PieceType]string{
	chess.Pawn: "peón", chess.Knight: "caballo", chess.Bishop: "alfil",
	chess.Rook: "torre", chess.Queen: "dama", chess.King: "rey",
}

// Artículo + nombre: "el caballo", "la dama", "la torre".
func withArticle(pt chess.PieceType) string {
	switch pt {
	case chess.Queen, chess.Rook:
		return "la " + pieceName[pt]
	}
	return "el " + pieceName[pt]
}

// Posesivo: "tu caballo", "tu dama".
func yours(pt chess.PieceType) string { return "tu " + pieceName[pt] }

func onBoard(f, r int) bool { return f >= 0 && f < 8 && r >= 0 && r < 8 }

func sq(f, r int) chess.Square { return chess.Square(r*8 + f) }

// attacks devuelve las casillas que ataca la pieza situada en from.
func attacks(b *chess.Board, from chess.Square) []chess.Square {
	p := b.Piece(from)
	if p == chess.NoPiece {
		return nil
	}
	f, r := int(from.File()), int(from.Rank())
	var out []chess.Square
	add := func(df, dr int) {
		if onBoard(f+df, r+dr) {
			out = append(out, sq(f+df, r+dr))
		}
	}
	slide := func(dirs [][2]int) {
		for _, d := range dirs {
			for nf, nr := f+d[0], r+d[1]; onBoard(nf, nr); nf, nr = nf+d[0], nr+d[1] {
				s := sq(nf, nr)
				out = append(out, s)
				if b.Piece(s) != chess.NoPiece {
					break
				}
			}
		}
	}
	diag := [][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
	ortho := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	switch p.Type() {
	case chess.Pawn:
		dir := 1
		if p.Color() == chess.Black {
			dir = -1
		}
		add(-1, dir)
		add(1, dir)
	case chess.Knight:
		for _, d := range [][2]int{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}} {
			add(d[0], d[1])
		}
	case chess.Bishop:
		slide(diag)
	case chess.Rook:
		slide(ortho)
	case chess.Queen:
		slide(diag)
		slide(ortho)
	case chess.King:
		for _, d := range append(diag, ortho...) {
			add(d[0], d[1])
		}
	}
	return out
}

// attackers devuelve las casillas con piezas de color c que atacan target.
func attackers(b *chess.Board, target chess.Square, c chess.Color) []chess.Square {
	var out []chess.Square
	for s, p := range b.SquareMap() {
		if p.Color() != c {
			continue
		}
		for _, a := range attacks(b, s) {
			if a == target {
				out = append(out, s)
				break
			}
		}
	}
	return out
}

func minValue(b *chess.Board, squares []chess.Square) int {
	m := 100
	for _, s := range squares {
		v := pieceValue[b.Piece(s).Type()]
		if b.Piece(s).Type() == chess.King {
			v = 100
		}
		if v < m {
			m = v
		}
	}
	return m
}

// isHanging: la pieza en s puede ser capturada con ganancia (no tiene
// defensa, o la ataca una pieza de menor valor).
func isHanging(b *chess.Board, s chess.Square) bool {
	p := b.Piece(s)
	if p == chess.NoPiece || p.Type() == chess.King {
		return false
	}
	att := attackers(b, s, other(p.Color()))
	if len(att) == 0 {
		return false
	}
	def := attackers(b, s, p.Color())
	return len(def) == 0 || minValue(b, att) < pieceValue[p.Type()]
}

// forkTargets: si la pieza en s ataca dos o más piezas enemigas que valen
// la pena (el rey, una pieza de más valor o una sin defensa), las devuelve.
func forkTargets(b *chess.Board, s chess.Square) []chess.Square {
	p := b.Piece(s)
	if p == chess.NoPiece {
		return nil
	}
	myVal := pieceValue[p.Type()]
	var targets []chess.Square
	for _, a := range attacks(b, s) {
		t := b.Piece(a)
		if t == chess.NoPiece || t.Color() == p.Color() {
			continue
		}
		if t.Type() == chess.King || pieceValue[t.Type()] > myVal ||
			(t.Type() != chess.Pawn && len(attackers(b, a, t.Color())) == 0) {
			targets = append(targets, a)
		}
	}
	if len(targets) < 2 {
		return nil
	}
	// Si la pieza que hace la horquilla se puede capturar gratis, no cuenta.
	if len(attackers(b, s, other(p.Color()))) > 0 && len(attackers(b, s, p.Color())) == 0 {
		return nil
	}
	return targets
}

// material cuenta el material de cada bando (en peones).
func material(b *chess.Board) (white, black int) {
	for _, p := range b.SquareMap() {
		if p.Color() == chess.White {
			white += pieceValue[p.Type()]
		} else {
			black += pieceValue[p.Type()]
		}
	}
	return
}

// balance: material de c menos el del rival.
func balance(b *chess.Board, c chess.Color) int {
	w, bl := material(b)
	if c == chess.White {
		return w - bl
	}
	return bl - w
}

// pieceCounts cuenta las piezas de color c por tipo.
func pieceCounts(b *chess.Board, c chess.Color) map[chess.PieceType]int {
	m := map[chess.PieceType]int{}
	for _, p := range b.SquareMap() {
		if p.Color() == c {
			m[p.Type()]++
		}
	}
	return m
}

func other(c chess.Color) chess.Color {
	if c == chess.White {
		return chess.Black
	}
	return chess.White
}
