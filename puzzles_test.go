package main

import (
	"database/sql"
	"path/filepath"
	"testing"

	"teachess/functions/storage"
)

func testApp(t *testing.T) *App {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := storage.Migrate(db); err != nil {
		t.Fatal(err)
	}
	return NewApp(db)
}

func TestGalleryAndReplay(t *testing.T) {
	a := testApp(t)
	page, err := a.ListPuzzles(PuzzleFilter{Sort: "rating-asc", PageSize: 24})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total < 5000 || len(page.Items) != 24 || page.Counts["new"] != page.Total {
		t.Fatalf("página: total %d items %d counts %v", page.Total, len(page.Items), page.Counts)
	}
	for i := 1; i < len(page.Items); i++ {
		if page.Items[i].Rating < page.Items[i-1].Rating {
			t.Fatal("no está ordenado por dificultad")
		}
	}
	first := page.Items[0]
	if first.FEN == "" || first.Status != "" {
		t.Fatalf("miniatura: %+v", first)
	}

	// Primer intento: fallar viendo la solución (cuenta para el rating).
	v, err := a.StartPuzzle(first.ID)
	if err != nil || v.Replay || v.FEN != first.FEN {
		t.Fatalf("abrir: %+v %v", v.State, err)
	}
	v, err = a.PuzzleSolution()
	if err != nil || !v.Done || !v.Rated || v.RatingDelta >= 0 {
		t.Fatalf("solución: %+v %v", v, err)
	}
	rating := v.User.Rating

	// Repetición: no cambia el rating.
	v, err = a.StartPuzzle(first.ID)
	if err != nil || !v.Replay {
		t.Fatalf("repetir: %+v %v", v.State, err)
	}
	if _, err = a.PuzzleSolution(); err != nil {
		t.Fatal(err)
	}
	stats, _ := a.GetPuzzleStats()
	if stats.Rating != rating {
		t.Fatalf("la repetición cambió el rating: %d -> %d", rating, stats.Rating)
	}

	failed, err := a.ListPuzzles(PuzzleFilter{Status: "failed"})
	if err != nil || failed.Total != 1 || failed.Items[0].ID != first.ID || failed.Items[0].Attempts != 2 {
		t.Fatalf("fallados: %+v %v", failed, err)
	}
	hard, _ := a.ListPuzzles(PuzzleFilter{Sort: "rating-desc", MinRating: 2200, Theme: "fork"})
	if hard.Total == 0 || hard.Items[0].Rating < 2200 {
		t.Fatalf("filtro difícil: %+v", hard.Total)
	}
	for _, it := range hard.Items {
		ok := false
		for _, th := range it.Themes {
			ok = ok || th.Key == "fork"
		}
		if !ok {
			t.Fatalf("tema: %+v", it.Themes)
		}
	}
}
