package gameplay

import (
	"strings"
	"testing"
)

func TestValidateFEN(t *testing.T) {
	ok := map[string]string{
		// Solo la colocación: se completan los campos.
		"4k3/8/8/8/8/8/8/4K2R":   "4k3/8/8/8/8/8/8/4K2R w - - 0 1",
		"4k3/8/8/8/8/8/8/4K2R b": "4k3/8/8/8/8/8/8/4K2R b - - 0 1",
		// Enroques imposibles fuera; el posible se queda.
		"4k3/8/8/8/8/8/8/4K2R w KQkq - 0 1": "4k3/8/8/8/8/8/8/4K2R w K - 0 1",
		// Al paso válido se conserva.
		"4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 2": "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 2",
		// Al paso sin peón que acabe de avanzar se quita.
		"4k3/8/8/4P3/8/8/8/4K3 w - d6 0 2": "4k3/8/8/4P3/8/8/8/4K3 w - - 0 2",
	}
	for in, want := range ok {
		got, err := ValidateFEN(in)
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", in, got, err, want)
		}
	}

	bad := map[string]string{
		"":                            "vacía",
		"8/8/8/8/8/8/8/4K3 w - - 0 1": "un rey",
		"4k3/8/8/8/8/8/8/4KK2 w":      "un rey",
		"4k3/4K3/8/8/8/8/8/8 w":       "pegados",
		"P3k3/8/8/8/8/8/8/4K3 w":      "peones",
		"4k3/8/8/8/8/8/8/4R1K1 w":     "rey negro está en jaque", // le toca a las blancas con el rey negro en jaque
		"4k3/8/8/8/8/8/8/4r1K1 b":     "rey blanco está en jaque",
		"4k3/8/8/8/8/8/8/4K3 x":       "turno",
		"4k3/8/8/8/8/8/8/4K2 w":       "8 casillas",
		"k7/8/1Q6/8/8/8/8/7K b":       "ahogado",
	}
	for in, want := range bad {
		_, err := ValidateFEN(in)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: error %v, quería que dijera %q", in, err, want)
		}
	}
	if _, err := ValidateFEN("R5k1/5ppp/8/8/8/8/8/6K1 b"); err == nil || !strings.Contains(err.Error(), "mate") {
		t.Errorf("mate no detectado: %v", err)
	}
}

func TestHumanModeAndCustomStart(t *testing.T) {
	s, err := NewSessionWith(Options{Mode: ModeHuman, FEN: "4k3/8/8/8/8/8/4P3/4K3 b - - 0 1"})
	if err != nil {
		t.Fatal(err)
	}
	if !s.IsPlayerTurn() {
		t.Fatal("en dos jugadores siempre se puede mover")
	}
	for _, m := range []string{"e8d7", "e2e4", "d7e6"} {
		if err := s.Play(m); err != nil {
			t.Fatalf("%s: %v", m, err)
		}
	}
	if err := s.Undo(); err != nil || len(s.State().History) != 2 {
		t.Fatalf("deshacer una jugada: %v %v", err, s.State().History)
	}
	st := s.State()
	if st.Mode != ModeHuman || st.StartFEN == "" || !strings.Contains(st.PGN, `[FEN "4k3/8/8/8/8/8/4P3/4K3 b - - 0 1"]`) {
		t.Fatalf("estado: %+v", st)
	}
	// El PGN se vuelve a leer desde la posición personalizada.
	start, moves, err := Replay(st.PGN)
	if err != nil || start != "4k3/8/8/8/8/8/4P3/4K3 b - - 0 1" || len(moves) != 2 || moves[0].Color != "b" {
		t.Fatalf("replay: %q %+v %v", start, moves, err)
	}
	// Abandona el bando al que le toca: negras → ganan blancas.
	s.Resign()
	if st := s.State(); st.Winner != "white" || st.Result != "1-0" {
		t.Fatalf("abandono: %+v", st)
	}

	// Contra el bot desde una posición en la que mueven negras.
	b, err := NewSessionWith(Options{Mode: ModeBot, Color: "b", Level: 3, FEN: "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1"})
	if err != nil {
		t.Fatal(err)
	}
	_ = b.Play("e2e4") // bot
	_ = b.Play("e8d7") // jugador
	_ = b.Play("e4e5") // bot
	if err := b.Undo(); err != nil || len(b.State().History) != 1 {
		t.Fatalf("deshacer contra el bot desde FEN: %v %v", err, b.State().History)
	}

	if _, err := NewSessionWith(Options{FEN: "8/8/8/8/8/8/8/8 w"}); err == nil {
		t.Fatal("posición sin reyes aceptada")
	}
}

func TestPlayerNameInPGN(t *testing.T) {
	s, err := NewSessionWith(Options{Mode: ModeBot, Color: "b", Level: 4, Name: "  Ana  "})
	if err != nil {
		t.Fatal(err)
	}
	pgn := s.State().PGN
	if s.PlayerName() != "Ana" || !strings.Contains(pgn, `[White "Stockfish nivel 4"]`) || !strings.Contains(pgn, `[Black "Ana"]`) {
		t.Fatalf("nombre: %q\n%s", s.PlayerName(), pgn)
	}
	if h, _ := NewSessionWith(Options{Mode: ModeHuman}); h.PlayerName() != "Jugador" {
		t.Fatalf("sin nombre: %q", h.PlayerName())
	}
	// Al deshacer se rehace la partida: los nombres se mantienen.
	_ = s.Play("e2e4")
	_ = s.Play("e7e5")
	_ = s.Undo()
	if !strings.Contains(s.State().PGN, `[Black "Ana"]`) {
		t.Fatal("nombre perdido al deshacer")
	}
}
