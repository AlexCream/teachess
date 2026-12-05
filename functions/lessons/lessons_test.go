package lessons

import (
	"strings"
	"testing"
)

// Cada ejercicio tiene que poder resolverse tal y como está escrito.
func TestLessonsPlayable(t *testing.T) {
	list, err := All()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) < 10 {
		t.Fatalf("solo %d lecciones", len(list))
	}
	ids := map[string]bool{}
	for _, l := range list {
		if ids[l.ID] {
			t.Errorf("id repetido: %s", l.ID)
		}
		ids[l.ID] = true
		for i, st := range l.Steps {
			where := l.ID + "/" + st.Title
			b, err := Describe(st.FEN)
			if err != nil {
				t.Errorf("%s: FEN: %v", where, err)
				continue
			}
			if st.Task == nil {
				continue
			}
			if len(b.LegalMoves) == 0 {
				t.Errorf("%s (%d): no hay jugadas", where, i)
				continue
			}
			if st.Task.Goal == "mate" {
				found := false
				for _, m := range b.LegalMoves {
					if nb, _ := Play(st.FEN, m); nb.Checkmate {
						found = true
					}
				}
				if !found {
					t.Errorf("%s: no hay mate en una", where)
				}
				continue
			}
			if len(st.Task.Moves) == 0 {
				t.Errorf("%s: ejercicio sin jugadas", where)
			}
			fen := st.FEN
			for j, mv := range st.Task.Moves {
				alts := strings.Split(mv, "|")
				for _, a := range alts {
					if _, err := Play(fen, a); err != nil {
						t.Errorf("%s: jugada %d %q: %v", where, j, a, err)
					}
				}
				nb, err := Play(fen, alts[0])
				if err != nil {
					break
				}
				fen = nb.FEN
			}
		}
	}
}

func TestPlayDetails(t *testing.T) {
	b, err := Play("4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 2", "e5d6")
	if err != nil || b.SAN != "exd6" || strings.Contains(b.FEN, "3pP3") {
		t.Fatalf("al paso: %+v %v", b, err)
	}
	b, err = Play("6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1", "a1a8")
	if err != nil || !b.Checkmate || !b.InCheck || b.SAN != "Ra8#" {
		t.Fatalf("mate: %+v %v", b, err)
	}
	b, _ = Describe("k7/8/1Q6/8/8/8/8/7K b - - 0 1")
	if !b.Stalemate {
		t.Fatalf("ahogado: %+v", b)
	}
}
