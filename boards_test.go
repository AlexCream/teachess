package main

import (
	"strings"
	"testing"

	"teachess/functions/gameplay"
)

func TestBoardsAndImport(t *testing.T) {
	a := testApp(t)

	if c := a.CheckPosition("8/8/8/8/8/8/8/8 w"); c.Error == "" {
		t.Fatal("posición sin reyes aceptada")
	}
	b, err := a.SaveBoard(0, "  Final de torres ", "4k3/8/8/8/8/8/8/R3K3")
	if err != nil || b.ID == 0 || b.Name != "Final de torres" || b.FEN != "4k3/8/8/8/8/8/8/R3K3 w - - 0 1" {
		t.Fatalf("guardar: %+v %v", b, err)
	}
	if _, err := a.SaveBoard(b.ID, "Renombrado", b.FEN); err != nil {
		t.Fatal(err)
	}
	list, _ := a.ListBoards()
	if len(list) != 1 || list[0].Name != "Renombrado" {
		t.Fatalf("lista: %+v", list)
	}
	if err := a.DeleteBoard(b.ID); err != nil {
		t.Fatal(err)
	}

	pgn := `[Event "Club"]
[White "Ana"]
[Black "Luis"]
[Result "1-0"]

1. e4 e5 2. Qh5 Nc6 3. Bc4 Nf6 4. Qxf7# 1-0

[Event "Rota"]
[Result "*"]

1. e4 e5 2. Ke3 *

[Event "Desde posición"]
[SetUp "1"]
[FEN "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1"]
[Result "*"]

1. e4 Kd7 *
`
	res, err := a.ImportPGN(pgn)
	if err != nil || res.Imported != 2 || len(res.Errors) != 1 || res.FirstID == 0 {
		t.Fatalf("importar: %+v %v", res, err)
	}
	games, _ := a.ListGames()
	if len(games) != 2 {
		t.Fatalf("partidas: %+v", games)
	}
	var club int64
	for _, g := range games {
		if g.Kind != "import" {
			t.Errorf("tipo: %+v", g)
		}
		if strings.HasPrefix(g.Name, "Ana – Luis") {
			club = g.ID
			if g.Result != "1-0" || g.Reason != "Jaque mate" || g.PlyCount != 7 {
				t.Errorf("club: %+v", g)
			}
		}
	}
	if club == 0 {
		t.Fatal("no se importó la partida del club")
	}
	view, err := a.GetGame(res.FirstID + 1)
	if err != nil || len(view.Moves) != 2 || view.StartFEN != "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1" {
		t.Fatalf("partida desde FEN: %+v %v", view, err)
	}

	// Partida entre dos personas: se guarda como "human" al terminar.
	if _, err := a.NewGameWith(gameplay.Options{Mode: gameplay.ModeHuman}); err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"f2f3", "e7e5", "g2g4", "d8h4"} {
		if _, err := a.PlayerMove(m); err != nil {
			t.Fatalf("%s: %v", m, err)
		}
	}
	st, _ := a.GetState()
	if !st.Over || st.Winner != "black" || st.SavedID == 0 {
		t.Fatalf("mate del loco: %+v", st)
	}
	g, _ := a.GetGamePGN(st.SavedID)
	if !strings.Contains(g, "Qh4#") {
		t.Fatalf("pgn: %s", g)
	}
}
