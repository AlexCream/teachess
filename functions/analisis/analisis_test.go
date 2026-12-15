package analisis

import (
	"context"
	"strings"
	"testing"

	"teachess/functions/bot"
)

func startEngine(t *testing.T) *bot.Engine {
	t.Helper()
	path, err := bot.Locate()
	if err != nil {
		t.Skip(err)
	}
	eng, err := bot.Start(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(eng.Close)
	return eng
}

func TestFoolsMateAnalysis(t *testing.T) {
	eng := startEngine(t)
	pgn := "1. f3 e5 2. g4 Qh4# 0-1"
	steps := 0
	g, err := AnalyzePGN(context.Background(), eng, pgn, func(done, total int) { steps = done })
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Moves) != 4 || len(g.Evals) != 5 || steps != 5 {
		t.Fatalf("tamaños inesperados: moves=%d evals=%d steps=%d", len(g.Moves), len(g.Evals), steps)
	}
	g4 := g.Moves[2]
	if g4.Class != ClassBlunder {
		t.Errorf("2. g4 debería ser error grave, es %s (pérdida %.1f)", g4.Class, g4.WinLoss)
	}
	mate := g.Moves[3]
	if mate.SAN != "Qh4#" || mate.Class != ClassBest || g.Evals[4].Text != "0-1" {
		t.Errorf("Dh4# mal analizada: %+v / eval final %+v", mate, g.Evals[4])
	}
	for _, m := range g.Moves {
		t.Logf("%s %-5s %-10s antes %6s después %6s mejor %-5s pérdida %4.1f",
			m.Color, m.SAN, m.Class, m.EvalBefore.Text, m.EvalAfter.Text, m.BestSAN, m.WinLoss)
	}
	if len(g4.Explanation) == 0 || !strings.Contains(g4.Explanation[0], "permite mate en 1") {
		t.Errorf("2. g4 debería explicar el mate: %v", g4.Explanation)
	}
	t.Logf("precisión blancas %.1f negras %.1f", g.White.Accuracy, g.Black.Accuracy)
}

func TestHangingQueen(t *testing.T) {
	eng := startEngine(t)
	// 3. Qxf7+?? regala la dama (en vez de un ataque real).
	pgn := "1. e4 e5 2. Qh5 Nc6 3. Qxf7+ Kxf7 *"
	g, err := AnalyzePGN(context.Background(), eng, pgn, nil)
	if err != nil {
		t.Fatal(err)
	}
	q := g.Moves[4]
	if q.SAN != "Qxf7+" || q.Class != ClassBlunder {
		t.Errorf("3. Qxf7+ debería ser error grave: %+v", q)
	}
	if len(q.Explanation) == 0 || !strings.Contains(q.Explanation[0], "dama") {
		t.Errorf("3. Qxf7+ debería explicar que se pierde la dama: %v", q.Explanation)
	}
	t.Logf("explicación: %v", q.Explanation)
	if g.Moves[5].BestSAN == "" {
		t.Error("falta la mejor jugada")
	}
}

// TestExplanations analiza una partida con errores típicos y muestra lo que
// diría el maestro (para revisar a ojo con go test -v).
func TestExplanations(t *testing.T) {
	eng := startEngine(t)
	// 3... Nd4?? deja e5 / 4. Nxe5 permite ... ; 5. Nc3?? permite horquilla, etc.
	for _, pgn := range []string{
		"1. e4 e5 2. Nf3 Nc6 3. Bc4 Nd4 4. Nxe5 Qg5 5. Nxf7 Qxg2 6. Rf1 Qxe4+ 7. Be2 Nf3# 0-1",
		"1. d4 Nf6 2. c4 e6 3. Nc3 Bb4 4. a3 Bxc3+ 5. bxc3 O-O 6. f3 d5 7. e3 c5 8. cxd5 Nxd5 9. Bd2 Nc6 10. Bd3 *",
		"1. e4 e6 2. h4 d5 3. Nc3 Nf6 4. a4 Bb4 5. Rh3 O-O 6. Nf3 c5 *",
	} {
		g, err := AnalyzePGN(context.Background(), eng, pgn, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range g.Moves {
			t.Logf("%s %-6s %-10s %v", m.Color, m.SAN, m.Class, m.Explanation)
		}
	}
}
