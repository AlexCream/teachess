package main

import (
	"testing"

	"teachess/functions/storage"
)

func TestProfileStats(t *testing.T) {
	a := testApp(t)
	for _, g := range []storage.NewGame{
		{Name: "a", PlayerColor: "w", Level: 3, Result: "1-0", PGN: "*"},
		{Name: "b", PlayerColor: "b", Level: 5, Result: "0-1", PGN: "*"},
		{Name: "c", PlayerColor: "w", Level: 7, Result: "0-1", PGN: "*"},
		{Name: "d", PlayerColor: "b", Level: 2, Result: "1/2-1/2", PGN: "*"},
		{Name: "e", Kind: "human", Result: "1-0", PGN: "*"},
		{Name: "f", Kind: "import", Result: "1-0", PGN: "*"},
	} {
		if _, err := storage.SaveGame(a.db, g); err != nil {
			t.Fatal(err)
		}
	}
	p, err := a.GetProfileStats()
	if err != nil {
		t.Fatal(err)
	}
	want := storage.GameStats{BotGames: 4, Wins: 2, Draws: 1, Losses: 1, BestLevel: 5, Human: 1, Imported: 1}
	if p.Games != want {
		t.Fatalf("partidas: %+v, quería %+v", p.Games, want)
	}
	if len(p.ActiveDays) != 1 {
		t.Fatalf("días activos: %v", p.ActiveDays)
	}
}
