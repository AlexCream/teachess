package puzzles

import (
	"math/rand"
	"testing"
)

func TestAllPuzzlesPlayable(t *testing.T) {
	list, err := All()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) < 3000 {
		t.Fatalf("pocos puzzles: %d", len(list))
	}
	// Cada puzzle debe poder resolverse entero con su solución.
	for _, p := range list {
		s, err := NewSession(p)
		if err != nil {
			t.Fatalf("%s: %v", p.ID, err)
		}
		for !s.Done {
			res, err := s.Play(s.Expected())
			if err != nil || res == Wrong {
				t.Fatalf("%s: %v %v", p.ID, res, err)
			}
			if res == Correct {
				if ok, err := s.Reply(); !ok || err != nil {
					t.Fatalf("%s: respuesta %v %v", p.ID, ok, err)
				}
			}
		}
		if s.Failed() {
			t.Fatalf("%s: marcado como fallado", p.ID)
		}
	}
}

func TestWrongThenSolution(t *testing.T) {
	list, _ := All()
	s, err := NewSession(list[len(list)/2])
	if err != nil {
		t.Fatal(err)
	}
	exp := s.Expected()
	var wrong string
	for _, m := range s.State().LegalMoves {
		if m != exp {
			wrong = m
			break
		}
	}
	fen := s.Position().String()
	if res, _ := s.Play(wrong); res != Wrong && res != Solved {
		t.Fatalf("esperaba fallo con %s, fue %s", wrong, res)
	}
	if s.Done {
		t.Skip("la jugada alternativa daba mate")
	}
	if s.Position().String() != fen {
		t.Fatal("la jugada fallida no debe jugarse")
	}
	sol, err := s.ShowSolution()
	if err != nil || !s.Done || !s.Failed() || len(sol) == 0 {
		t.Fatalf("solución: %v %v done=%v", sol, err, s.Done)
	}
	if !s.Finish() || s.Finish() {
		t.Fatal("Finish debe contar una sola vez")
	}
}

func TestPickAndRating(t *testing.T) {
	list, _ := All()
	rng := rand.New(rand.NewSource(1))
	for _, th := range Selectable {
		p, ok := Pick(list, 1500, th, nil, rng)
		if !ok || !p.HasTheme(th) {
			t.Errorf("sin puzzle de %s", th)
		}
		if _, ok := Info(th); !ok {
			t.Errorf("tema sin traducir: %s", th)
		}
	}
	if r := NewRating(1200, 1200, true, 0); r != 1232 {
		t.Errorf("rating tras ganar: %d", r)
	}
	if r := NewRating(1200, 1200, false, 100); r != 1188 {
		t.Errorf("rating tras perder: %d", r)
	}
}

func TestDescribeNeverNil(t *testing.T) {
	if got := Describe(nil); got == nil {
		t.Fatal("Describe(nil) debe devolver una lista vacía, no nil")
	}
}
