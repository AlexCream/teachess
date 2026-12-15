package gameplay

import (
	"fmt"
	"strings"

	"github.com/notnil/chess"
)

// ReplayMove es una jugada de una partida guardada, lista para recorrerla.
type ReplayMove struct {
	SAN   string `json:"san"`
	UCI   string `json:"uci"`
	Color string `json:"color"`
	FEN   string `json:"fen"` // posición después de la jugada
	Check bool   `json:"check"`
}

// Replay lee un PGN y devuelve la posición inicial y cada jugada con su FEN.
func Replay(pgn string) (string, []ReplayMove, error) {
	opt, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return "", nil, fmt.Errorf("PGN inválido: %w", err)
	}
	g := chess.NewGame(opt)
	positions := g.Positions()
	moves := g.Moves()
	out := make([]ReplayMove, len(moves))
	for i, m := range moves {
		before := positions[i]
		out[i] = ReplayMove{
			SAN:   chess.AlgebraicNotation{}.Encode(before, m),
			UCI:   m.String(),
			Color: colorCode(before.Turn()),
			FEN:   positions[i+1].String(),
			Check: m.HasTag(chess.Check),
		}
	}
	return positions[0].String(), out, nil
}
