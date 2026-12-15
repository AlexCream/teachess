package coach

import (
	"strings"
	"testing"

	"github.com/notnil/chess"
)

func pos(t *testing.T, fen string) *chess.Position {
	t.Helper()
	opt, err := chess.FEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return chess.NewGame(opt).Position()
}

func TestReasons(t *testing.T) {
	start := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	cases := []struct {
		name, fen, uci string
		want           []string
	}{
		{"caballo", start, "b1c3", []string{"desarrolla el caballo", "d5 y e4"}},
		{"peón centro", start, "e2e4", []string{"ocupa el centro", "abre paso a tu alfil y tu dama"}},
		{"enroque", "r1bqk2r/pppp1ppp/2n2n2/2b1p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4", "e1g1", []string{"pone tu rey a salvo"}},
		{"preparar enroque", "rnbqkbnr/pppp1ppp/8/4p3/4P3/5N2/PPPP1PPP/RNBQKB1R w KQkq - 0 2", "f1c4", []string{"desarrolla el alfil", "enrocar"}},
		{"atacar pieza", "rnbqkb1r/pppp1ppp/8/4p3/2B1n3/5N2/PPPP1PPP/RNBQK2R w KQkq - 0 4", "c4d5", []string{"amenaza el caballo en e4"}},
		{"salvar pieza", "rnbqkbnr/ppp2ppp/8/3pp3/2B1P3/8/PPPP1PPP/RNBQK1NR w KQkq - 0 3", "c4b3", []string{"pone a salvo tu alfil atacado"}},
		{"recaptura", "rnbqk1nr/pppp1ppp/4p3/8/2PP4/P1b5/1P2PPPP/R1BQKBNR w KQkq - 0 5", "b2c3", []string{"recupera el material capturando el alfil de c3"}},
		{"actividad", "4k3/8/8/8/8/8/1B6/4K3 w - - 0 30", "b2d4", nil},
		{"amenaza", "rnbqkbnr/pppp1ppp/8/4p3/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 2", "d1h5", []string{"amenaza el peón en e5"}},
		{"torre columna abierta", "4k3/pp4pp/8/8/8/8/PP4PP/R3K3 w - - 0 30", "a1d1", []string{"columna abierta"}},
		{"peón pasado", "4k3/8/8/3P4/8/8/8/4K3 w - - 0 40", "d5d6", []string{"peón pasado"}},
	}
	for _, c := range cases {
		p := pos(t, c.fen)
		m := findMove(p, c.uci)
		if m == nil {
			t.Fatalf("%s: jugada ilegal %s", c.name, c.uci)
		}
		got := strings.Join(reasons(p, m, 3), " | ")
		t.Logf("%-22s %s", c.name, got)
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: falta %q en %q", c.name, w, got)
			}
		}
	}
}

func TestExplainGoodPositional(t *testing.T) {
	p := pos(t, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	m := findMove(p, "g1f3")
	out := Explain(Input{Before: p, After: p.Update(m), Played: m, ReplyPV: []string{"d7d5", "d2d4"}, Class: "best"})
	if len(out) != 2 || !strings.HasPrefix(out[0], "{{Nf3}} desarrolla el caballo") || !strings.Contains(out[1], "{{d5}}") {
		t.Fatalf("explicación: %q", out)
	}
}
