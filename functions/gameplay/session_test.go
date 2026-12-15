package gameplay

import (
	"context"
	"testing"

	"teachess/functions/bot"
)

func TestFoolsMate(t *testing.T) {
	s := NewSession("b", 1)
	for _, m := range []string{"f2f3", "e7e5", "g2g4", "d8h4"} {
		if err := s.Play(m); err != nil {
			t.Fatalf("%s: %v", m, err)
		}
	}
	st := s.State()
	if !st.InCheck || st.History[3] != "Qh4#" {
		t.Fatalf("el mate debería marcarse como jaque: %v", st.History)
	}
	if !st.Over || st.Winner != "player" || st.Reason != "Jaque mate" || st.Result != "0-1" {
		t.Fatalf("estado inesperado: %+v", st)
	}
	if err := s.Play("a2a3"); err != ErrGameOver {
		t.Fatalf("debería rechazar jugadas tras el final, got %v", err)
	}
}

func TestIllegalMove(t *testing.T) {
	s := NewSession("w", 1)
	if err := s.Play("e2e5"); err == nil {
		t.Fatal("e2e5 debería ser ilegal")
	}
	if got := s.State().History; len(got) != 0 {
		t.Fatalf("historial debería estar vacío: %v", got)
	}
}

func TestUndo(t *testing.T) {
	s := NewSession("w", 1)
	for _, m := range []string{"e2e4", "e7e5", "g1f3"} {
		_ = s.Play(m)
	}
	// Jugador blanco: deshacer quita Nf3 (no había respuesta del bot aún).
	if err := s.Undo(); err != nil {
		t.Fatal(err)
	}
	if h := s.State().History; len(h) != 2 {
		t.Fatalf("esperaba 2 jugadas, hay %v", h)
	}
	// Ahora quita e5 (bot) y e4 (jugador).
	if err := s.Undo(); err != nil {
		t.Fatal(err)
	}
	if h := s.State().History; len(h) != 0 {
		t.Fatalf("esperaba 0 jugadas, hay %v", h)
	}
	if err := s.Undo(); err == nil {
		t.Fatal("no debería poder deshacer más")
	}
}

// TestAgainstStockfish juega una partida corta contra el motor real.
// Se salta si Stockfish no está instalado.
func TestAgainstStockfish(t *testing.T) {
	path, err := bot.Locate()
	if err != nil {
		t.Skip(err)
	}
	eng, err := bot.Start(path)
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()

	s := NewSession("w", 5)
	lv := s.Level()
	for i := 0; i < 60 && !s.Over(); i++ {
		var mv string
		if s.IsPlayerTurn() {
			mv = s.RandomMove()
		} else {
			mv, err = eng.BestMove(context.Background(), s.FEN(), bot.SearchLimits{Depth: lv.Depth, MoveTime: lv.MoveTime})
			if err != nil {
				t.Fatal(err)
			}
		}
		if err := s.Play(mv); err != nil {
			t.Fatalf("ply %d %s: %v", i, mv, err)
		}
	}
	st := s.State()
	t.Logf("jugadas: %v | resultado %s %s", st.History, st.Result, st.Reason)
}
