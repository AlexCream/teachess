package openings

import (
	"strings"
	"testing"

	"github.com/notnil/chess"
)

func playPGN(pgn string) (*chess.Position, int, error) {
	g := chess.NewGame()
	for _, tok := range strings.Fields(pgn) {
		if strings.HasSuffix(tok, ".") {
			continue
		}
		if err := g.MoveStr(tok); err != nil {
			return nil, 0, err
		}
	}
	return g.Position(), len(g.Moves()), nil
}

func TestLoadAndLookup(t *testing.T) {
	if err := Err(); err != nil {
		t.Fatal(err)
	}
	if len(byPos) < 3000 {
		t.Fatalf("pocas aperturas: %d", len(byPos))
	}
	pos, _, err := playPGN("1. e4 c5 2. Nf3 d6 3. d4 cxd4 4. Nxd4 Nf6 5. Nc3 a6")
	if err != nil {
		t.Fatal(err)
	}
	o, ok := Lookup(pos)
	if !ok || o.ECO != "B90" {
		t.Fatalf("Najdorf: %+v %v", o, ok)
	}
	t.Logf("%s %s (%s)", o.ECO, o.Name, o.NameEN)

	// Transposición: mismo resultado por otro orden de jugadas.
	p1, _, _ := playPGN("1. Nf3 d5 2. d4")
	p2, _, _ := playPGN("1. d4 d5 2. Nf3")
	o1, ok1 := Lookup(p1)
	o2, ok2 := Lookup(p2)
	if !ok1 || !ok2 || o1.Name != o2.Name {
		t.Errorf("transposición: %v %v / %v %v", o1, ok1, o2, ok2)
	}

	if _, ok := Lookup(chess.StartingPosition()); ok {
		t.Error("la posición inicial no es una apertura")
	}
}

func TestTranslate(t *testing.T) {
	cases := map[string]string{
		"Sicilian Defense: Najdorf Variation":                  "Defensa Siciliana: variante Najdorf",
		"Ruy Lopez: Exchange Variation":                        "Apertura Española: variante del cambio",
		"Queen's Gambit Declined: Orthodox Defense, Main Line": "Gambito de Dama Rehusado: defensa ortodoxa, línea principal",
		"Italian Game: Classical Variation":                    "Apertura Italiana: variante clásica",
		"King's Gambit Accepted":                               "Gambito de Rey Aceptado",
		"Semi-Slav Defense Accepted":                           "Defensa Semieslava Aceptada",
		"Amar Opening":                                         "Apertura Amar",
		"Queen's Indian Defense, with e3":                      "Defensa India de Dama, con e3",
		"Vienna Game: Frankenstein-Dracula Variation":          "Partida Vienesa: variante Frankenstein-Dracula",
		"French Defense: Advance Variation":                    "Defensa Francesa: variante del avance",
	}
	for en, want := range cases {
		if got := Translate(en); got != want {
			t.Errorf("%q\n  got  %q\n  want %q", en, got, want)
		}
	}
}
