package lessons

import (
	"encoding/json"
	"strings"
	"testing"
)

// Cada ejercicio tiene que poder resolverse tal y como está escrito.
func TestLessonsPlayable(t *testing.T) {
	list, err := All()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) < 20 {
		t.Fatalf("solo %d lecciones", len(list))
	}
	ids := map[string]bool{}
	for _, l := range list {
		if ids[l.ID] {
			t.Errorf("id repetido: %s", l.ID)
		}
		ids[l.ID] = true
		checkStandard(t, l)
		for i, st := range l.Steps {
			where := l.ID + "/" + st.Title
			b, err := Describe(st.FEN)
			if err != nil {
				t.Errorf("%s: FEN: %v", where, err)
				continue
			}
			if st.Task == nil || st.Task.Kind != "" {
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

// Formato común de todas las lecciones: explicación, al menos dos
// ejercicios y un resumen final.
var groups = map[string]bool{"Fundamentos": true, "Táctica": true, "Aperturas": true, "Finales": true}

func checkStandard(t *testing.T, l Lesson) {
	t.Helper()
	if l.Title == "" || l.Summary == "" || !groups[l.Group] {
		t.Errorf("%s: falta título, resumen o grupo válido (%q)", l.ID, l.Group)
	}
	if len(l.Steps) < 3 {
		t.Errorf("%s: %d pasos, mínimo 3", l.ID, len(l.Steps))
	}
	if n := len(l.KeyPoints); n < 2 || n > 4 {
		t.Errorf("%s: %d ideas clave, deben ser 2–4", l.ID, n)
	}
	for _, st := range l.Steps {
		if len(st.Text) == 0 || st.Title == "" {
			t.Errorf("%s/%s: paso sin título o explicación", l.ID, st.Title)
		}
		// Cada paso tiene su ejercicio: así el alumno siempre hace algo y el
		// progreso del paso se puede marcar.
		task := st.Task
		if task == nil {
			t.Errorf("%s/%s: paso sin ejercicio", l.ID, st.Title)
			continue
		}
		if task.Prompt == "" || task.Hint == "" || task.Success == "" {
			t.Errorf("%s/%s: ejercicio sin enunciado, pista o mensaje de acierto", l.ID, st.Title)
		}
		switch task.Kind {
		case "":
		case "squares":
			if len(task.Squares) == 0 {
				t.Errorf("%s/%s: no hay casillas que tocar", l.ID, st.Title)
			}
			for _, sq := range task.Squares {
				if len(sq) != 2 || sq[0] < 'a' || sq[0] > 'h' || sq[1] < '1' || sq[1] > '8' {
					t.Errorf("%s/%s: casilla no válida %q", l.ID, st.Title, sq)
				}
			}
		case "choice":
			if len(task.Options) < 2 || task.Answer < 0 || task.Answer >= len(task.Options) {
				t.Errorf("%s/%s: pregunta con opciones o respuesta no válidas", l.ID, st.Title)
			}
		default:
			t.Errorf("%s/%s: tipo de ejercicio desconocido %q", l.ID, st.Title, task.Kind)
		}
	}
	// La lección empieza explicando: el primer paso no puede ser solo un ejercicio sin texto.
	if len(l.Steps) > 0 && len(l.Steps[0].Text) == 0 {
		t.Errorf("%s: el primer paso debe explicar", l.ID)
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

// La respuesta 0 (la primera opción) tiene que llegar al frontend: con
// omitempty desaparecía y ninguna respuesta se daba por buena.
func TestChoiceAnswerZeroIsSent(t *testing.T) {
	list, err := All()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range list {
		for _, st := range l.Steps {
			if st.Task == nil || st.Task.Kind != "choice" {
				continue
			}
			b, err := json.Marshal(st.Task)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(b), `"answer":`) {
				t.Errorf("%s/%s: la respuesta no se envía: %s", l.ID, st.Title, b)
			}
		}
	}
}
