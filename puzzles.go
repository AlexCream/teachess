package main

import (
	"errors"
	"math/rand"
	"sort"
	"strings"
	"time"

	"teachess/functions/analisis"
	"teachess/functions/puzzles"
	"teachess/functions/storage"

	"github.com/notnil/chess"
)

// wrongMove es un intento fallido en un puzzle.
type wrongMove struct {
	puzzleID string
	before   *chess.Position
	move     *chess.Move
}

// PuzzleView es lo que recibe el frontend tras cada acción.
type PuzzleView struct {
	puzzles.State
	Result      string              `json:"result"` // "", correct, wrong, solved
	WrongSAN    string              `json:"wrongSan"`
	WrongFEN    string              `json:"wrongFen"` // posición tras el intento fallido
	User        storage.PuzzleStats `json:"user"`
	RatingDelta int                 `json:"ratingDelta"`
	Rated       bool                `json:"rated"`
}

var puzzleRng = rand.New(rand.NewSource(time.Now().UnixNano()))

// GetPuzzleThemes devuelve los temas que se pueden practicar.
func (a *App) GetPuzzleThemes() []puzzles.Theme { return puzzles.SelectableThemes() }

// GetPuzzleStats devuelve el rating y el progreso en puzzles.
func (a *App) GetPuzzleStats() (storage.PuzzleStats, error) {
	return storage.GetPuzzleStats(a.db, puzzles.StartRating)
}

// NextPuzzle elige un puzzle adecuado al rating del jugador.
// theme vacío = cualquier tema.
func (a *App) NextPuzzle(theme string) (PuzzleView, error) {
	list, err := puzzles.All()
	if err != nil {
		return PuzzleView{}, err
	}
	stats, err := a.GetPuzzleStats()
	if err != nil {
		return PuzzleView{}, err
	}
	seen, err := storage.RecentPuzzleIDs(a.db, 2000)
	if err != nil {
		return PuzzleView{}, err
	}

	a.puzzleMu.Lock()
	defer a.puzzleMu.Unlock()
	if a.puzzle != nil {
		seen[a.puzzle.P.ID] = true
	}
	p, ok := puzzles.Pick(list, stats.Rating, theme, seen, puzzleRng)
	if !ok {
		return PuzzleView{}, errors.New("no hay puzzles de ese tema")
	}
	s, err := puzzles.NewSession(p)
	if err != nil {
		return PuzzleView{}, err
	}
	a.puzzle = s
	a.puzzleWrong = nil
	return PuzzleView{State: s.State(), User: stats}, nil
}

// StartPuzzle abre un puzzle concreto (desde la galería o para repetirlo).
// Si ya se había intentado, es una repetición y no cuenta para el rating.
func (a *App) StartPuzzle(id string) (PuzzleView, error) {
	p, ok := puzzles.ByID(id)
	if !ok {
		return PuzzleView{}, errors.New("no existe ese puzzle")
	}
	stats, err := a.GetPuzzleStats()
	if err != nil {
		return PuzzleView{}, err
	}
	hist, err := storage.PuzzleHistory(a.db)
	if err != nil {
		return PuzzleView{}, err
	}
	s, err := puzzles.NewSession(p)
	if err != nil {
		return PuzzleView{}, err
	}
	_, s.Replay = hist[id]
	a.puzzleMu.Lock()
	defer a.puzzleMu.Unlock()
	a.puzzle = s
	a.puzzleWrong = nil
	return PuzzleView{State: s.State(), User: stats}, nil
}

// PuzzleFilter son los filtros de la galería.
type PuzzleFilter struct {
	Theme     string `json:"theme"`     // "" = todos
	Status    string `json:"status"`    // "", new, tried, solved, hinted, failed
	Sort      string `json:"sort"`      // rating-asc, rating-desc, recent
	MinRating int    `json:"minRating"` // 0 = sin límite
	MaxRating int    `json:"maxRating"`
	Page      int    `json:"page"` // desde 0
	PageSize  int    `json:"pageSize"`
}

// PuzzleCard es un puzzle en la galería.
type PuzzleCard struct {
	ID          string          `json:"id"`
	Rating      int             `json:"rating"`
	FEN         string          `json:"fen"` // lo que ve el jugador
	PlayerColor string          `json:"playerColor"`
	Themes      []puzzles.Theme `json:"themes"`
	Status      string          `json:"status"` // "" si no se ha intentado
	Best        string          `json:"best"`
	Attempts    int             `json:"attempts"`
	LastAt      string          `json:"lastAt"`
}

// PuzzlePage es una página de la galería.
type PuzzlePage struct {
	Items []PuzzleCard `json:"items"`
	Total int          `json:"total"`
	Page  int          `json:"page"`
	Pages int          `json:"pages"`
	// Recuento por estado con los demás filtros aplicados, para las pestañas.
	Counts map[string]int `json:"counts"`
}

// ListPuzzles devuelve una página de la galería de puzzles.
func (a *App) ListPuzzles(f PuzzleFilter) (PuzzlePage, error) {
	list, err := puzzles.All()
	if err != nil {
		return PuzzlePage{}, err
	}
	hist, err := storage.PuzzleHistory(a.db)
	if err != nil {
		return PuzzlePage{}, err
	}
	if f.PageSize <= 0 || f.PageSize > 100 {
		f.PageSize = 24
	}

	counts := map[string]int{"": 0, "new": 0, "tried": 0, "solved": 0, "hinted": 0, "failed": 0}
	var sel []puzzles.Puzzle
	for _, p := range list {
		if !p.HasTheme(f.Theme) || (f.MinRating > 0 && p.Rating < f.MinRating) || (f.MaxRating > 0 && p.Rating > f.MaxRating) {
			continue
		}
		r, tried := hist[p.ID]
		counts[""]++
		if tried {
			counts["tried"]++
			counts[r.Best]++
		} else {
			counts["new"]++
		}
		if matchStatus(f.Status, r, tried) {
			sel = append(sel, p)
		}
	}

	switch f.Sort {
	case "rating-desc":
		sort.SliceStable(sel, func(i, j int) bool { return sel[i].Rating > sel[j].Rating })
	case "recent":
		sort.SliceStable(sel, func(i, j int) bool { return hist[sel[i].ID].LastID > hist[sel[j].ID].LastID })
	default:
		sort.SliceStable(sel, func(i, j int) bool { return sel[i].Rating < sel[j].Rating })
	}

	page := PuzzlePage{Total: len(sel), Counts: counts, Items: []PuzzleCard{}}
	page.Pages = (len(sel) + f.PageSize - 1) / f.PageSize
	page.Page = min(max(f.Page, 0), max(page.Pages-1, 0))
	start := page.Page * f.PageSize
	for _, p := range sel[start:min(start+f.PageSize, len(sel))] {
		fen, color, err := p.StartPosition()
		if err != nil {
			return PuzzlePage{}, err
		}
		r := hist[p.ID]
		page.Items = append(page.Items, PuzzleCard{
			ID: p.ID, Rating: p.Rating, FEN: fen, PlayerColor: color,
			Themes: puzzles.Describe(p.Themes), Status: r.Status, Best: r.Best,
			Attempts: r.Attempts, LastAt: r.LastAt,
		})
	}
	return page, nil
}

func matchStatus(status string, r storage.PuzzleRecord, tried bool) bool {
	switch status {
	case "":
		return true
	case "new":
		return !tried
	case "tried":
		return tried
	}
	return tried && r.Best == status
}

// PuzzleMove intenta una jugada. Si es correcta, el frontend debe llamar a
// PuzzleReply para que el rival responda.
func (a *App) PuzzleMove(uci string) (PuzzleView, error) {
	a.puzzleMu.Lock()
	defer a.puzzleMu.Unlock()
	s := a.puzzle
	if s == nil {
		return PuzzleView{}, errors.New("no hay ningún puzzle")
	}
	before := s.Position()
	res, err := s.Play(uci)
	if err != nil {
		return PuzzleView{}, err
	}
	v := PuzzleView{Result: res}
	if res == puzzles.Wrong {
		m := findMoveIn(before, uci)
		a.puzzleWrong = &wrongMove{puzzleID: s.P.ID, before: before, move: m}
		if m != nil {
			v.WrongSAN = chess.AlgebraicNotation{}.Encode(before, m)
			v.WrongFEN = before.Update(m).String()
		}
	}
	return a.finishPuzzle(v)
}

// PuzzleReply juega la respuesta del rival.
func (a *App) PuzzleReply() (PuzzleView, error) {
	a.puzzleMu.Lock()
	defer a.puzzleMu.Unlock()
	if a.puzzle == nil {
		return PuzzleView{}, errors.New("no hay ningún puzzle")
	}
	if _, err := a.puzzle.Reply(); err != nil {
		return PuzzleView{}, err
	}
	return a.finishPuzzle(PuzzleView{})
}

// PuzzleHint devuelve la siguiente jugada de la solución (UCI y SAN).
func (a *App) PuzzleHint() (Insight, error) {
	a.puzzleMu.Lock()
	defer a.puzzleMu.Unlock()
	s := a.puzzle
	if s == nil {
		return Insight{}, errors.New("no hay ningún puzzle")
	}
	exp := s.Expected()
	if exp == "" {
		return Insight{}, errors.New("ahora no te toca mover")
	}
	s.Hints++
	pos := s.Position()
	ins := Insight{FEN: pos.String(), BestUCI: exp}
	if m := findMoveIn(pos, exp); m != nil {
		ins.BestSAN = chess.AlgebraicNotation{}.Encode(pos, m)
	}
	return ins, nil
}

// PuzzleSolution muestra la solución completa y da el puzzle por fallado.
func (a *App) PuzzleSolution() (PuzzleView, error) {
	a.puzzleMu.Lock()
	defer a.puzzleMu.Unlock()
	if a.puzzle == nil {
		return PuzzleView{}, errors.New("no hay ningún puzzle")
	}
	if _, err := a.puzzle.ShowSolution(); err != nil {
		return PuzzleView{}, err
	}
	return a.finishPuzzle(PuzzleView{})
}

// finishPuzzle completa la vista y, si el puzzle acaba de terminar, guarda
// el intento y actualiza el rating. Llamar con puzzleMu bloqueado.
func (a *App) finishPuzzle(v PuzzleView) (PuzzleView, error) {
	s := a.puzzle
	v.State = s.State()
	stats, err := storage.GetPuzzleStats(a.db, puzzles.StartRating)
	if err != nil {
		return v, err
	}
	if s.Finish() {
		solved := !s.Failed()
		// Resolverlo con pistas no cuenta (ni suma ni resta), ni repetir
		// uno ya intentado (se podría memorizar).
		rated := !(solved && s.Hints > 0) && !s.Replay
		after := stats.Rating
		if rated {
			after = puzzles.NewRating(stats.Rating, s.P.Rating, solved, stats.Played)
		}
		err := storage.SavePuzzleAttempt(a.db, storage.PuzzleAttempt{
			PuzzleID: s.P.ID, PuzzleRating: s.P.Rating, Themes: s.P.Themes,
			Solved: solved, Hints: s.Hints, Rated: rated,
			RatingBefore: stats.Rating, RatingAfter: after,
		})
		if err != nil {
			return v, err
		}
		v.RatingDelta = after - stats.Rating
		v.Rated = rated
		if stats, err = storage.GetPuzzleStats(a.db, puzzles.StartRating); err != nil {
			return v, err
		}
	}
	v.User = stats
	return v, nil
}

// ExplainPuzzleMistake explica por qué el último intento fallido no funciona.
func (a *App) ExplainPuzzleMistake() ([]string, error) {
	a.puzzleMu.Lock()
	w := a.puzzleWrong
	a.puzzleMu.Unlock()
	if w == nil || w.move == nil {
		return nil, nil
	}
	after := w.before.Update(w.move)
	ib, err := a.evalLive(w.before)
	if err != nil {
		return nil, err
	}
	ia, err := a.evalLive(after)
	if err != nil {
		return nil, err
	}
	mv := analisis.BuildMove(0, w.before, w.move, after, ib, ia)
	// No destripar el puzzle: fuera las frases que nombran la solución.
	var lines []string
	for _, t := range mv.Explanation {
		if mv.BestSAN == "" || !strings.Contains(t, "{{"+mv.BestSAN+"}}") {
			lines = append(lines, t)
		}
	}
	if len(lines) > 0 && mv.Class != analisis.ClassBest {
		return lines, nil
	}
	switch mv.Class {
	case analisis.ClassBest, analisis.ClassExcellent, analisis.ClassGood:
		return []string{"Tu jugada no es mala, pero hay algo más contundente. Busca jaques, capturas y amenazas."}, nil
	}
	reply := toInsight(after, ia).BestSAN
	if reply != "" {
		return []string{"Esa jugada no funciona: el rival responde {{" + reply + "}}."}, nil
	}
	return []string{"Esa jugada no funciona. Busca jaques, capturas y amenazas."}, nil
}

func findMoveIn(pos *chess.Position, uci string) *chess.Move {
	for _, m := range pos.ValidMoves() {
		if m.String() == uci {
			return m
		}
	}
	return nil
}
