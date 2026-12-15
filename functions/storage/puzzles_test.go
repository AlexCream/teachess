package storage

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestPuzzleStats(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrate(db); err != nil {
		t.Fatal(err)
	}

	st, err := GetPuzzleStats(db, 1200)
	if err != nil || st.Rating != 1200 || st.Played != 0 {
		t.Fatalf("inicial: %+v %v", st, err)
	}
	attempts := []PuzzleAttempt{
		{PuzzleID: "a", PuzzleRating: 1200, Solved: false, Rated: true, RatingBefore: 1200, RatingAfter: 1168},
		{PuzzleID: "b", PuzzleRating: 1100, Solved: true, Rated: true, RatingBefore: 1168, RatingAfter: 1190},
		{PuzzleID: "c", PuzzleRating: 1100, Solved: true, Hints: 1, Rated: false, RatingBefore: 1190, RatingAfter: 1190},
		{PuzzleID: "a", PuzzleRating: 1200, Solved: true, Rated: true, RatingBefore: 1190, RatingAfter: 1220},
	}
	for _, a := range attempts {
		if err := SavePuzzleAttempt(db, a); err != nil {
			t.Fatal(err)
		}
	}
	st, err = GetPuzzleStats(db, 1200)
	if err != nil {
		t.Fatal(err)
	}
	if st.Rating != 1220 || st.Played != 3 || st.Solved != 2 || st.Streak != 3 {
		t.Fatalf("stats: %+v", st)
	}
	ids, err := RecentPuzzleIDs(db, 10)
	if err != nil || len(ids) != 3 || !ids["a"] {
		t.Fatalf("ids: %v %v", ids, err)
	}
	h, err := PuzzleHistory(db)
	if err != nil {
		t.Fatal(err)
	}
	if h["a"].Attempts != 2 || h["a"].Status != "solved" || h["a"].Best != "solved" {
		t.Fatalf("a: %+v", h["a"])
	}
	if h["b"].Status != "solved" || h["c"].Status != "hinted" || h["c"].Best != "hinted" || len(h) != 3 {
		t.Fatalf("historial: %+v", h)
	}
	if h["a"].LastID <= h["c"].LastID {
		t.Fatalf("orden: %+v", h)
	}
}
