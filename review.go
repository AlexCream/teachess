package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"runtime"
	"strconv"

	"teachess/functions/analisis"
	"teachess/functions/bot"
	"teachess/functions/gameplay"
	"teachess/functions/openings"
	"teachess/functions/storage"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// GameView es una partida guardada lista para revisarla.
type GameView struct {
	storage.GameSummary
	PGN      string                `json:"pgn"`
	StartFEN string                `json:"startFen"`
	Moves    []gameplay.ReplayMove `json:"moves"`
	Analysis *analisis.Game        `json:"analysis"` // nil si no se ha analizado
	Opening  *openings.Opening     `json:"opening"`  // apertura reconocida
}

// AnalysisProgress se emite como evento "analysis:progress".
type AnalysisProgress struct {
	GameID int64 `json:"gameId"`
	Done   int   `json:"done"`
	Total  int   `json:"total"`
}

// ListGames devuelve las partidas guardadas, de la más reciente a la más antigua.
func (a *App) ListGames() ([]storage.GameSummary, error) {
	return storage.ListGames(a.db, "")
}

// GetGame devuelve una partida guardada con sus jugadas y, si existe, su análisis.
func (a *App) GetGame(id int64) (GameView, error) {
	rec, err := storage.GetGame(a.db, id)
	if err != nil {
		return GameView{}, err
	}
	start, moves, err := gameplay.Replay(rec.PGN)
	if err != nil {
		return GameView{}, err
	}
	v := GameView{GameSummary: rec.GameSummary, PGN: rec.PGN, StartFEN: start, Moves: moves}
	fens := make([]string, len(moves))
	for i, m := range moves {
		fens[i] = m.FEN
	}
	v.Opening = openings.ForGame(fens)
	if rec.Analysis != "" {
		var g analisis.Game
		if json.Unmarshal([]byte(rec.Analysis), &g) == nil && g.Version == analisis.Version {
			v.Analysis = &g
		}
	}
	v.Analyzed = v.Analysis != nil
	return v, nil
}

// DeleteGame borra una partida guardada.
func (a *App) DeleteGame(id int64) error {
	return storage.DeleteGame(a.db, id)
}

// AnalyzeGame analiza una partida con Stockfish a máxima fuerza y guarda el
// resultado. Mientras tanto emite eventos "analysis:progress".
func (a *App) AnalyzeGame(id int64) (*analisis.Game, error) {
	rec, err := storage.GetGame(a.db, id)
	if err != nil {
		return nil, err
	}

	// Un solo análisis a la vez: cancelar el anterior si lo hay.
	a.analysisMu.Lock()
	if a.analysisCancel != nil {
		a.analysisCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.analysisCancel = cancel
	a.analysisMu.Unlock()
	defer cancel()

	eng, err := a.getAnalysisEngine()
	if err != nil {
		return nil, err
	}

	g, err := analisis.AnalyzePGN(ctx, eng, rec.PGN, func(done, total int) {
		if a.ctx != nil {
			wruntime.EventsEmit(a.ctx, "analysis:progress", AnalysisProgress{GameID: id, Done: done, Total: total})
		}
	})
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, errors.New("análisis cancelado")
		}
		a.resetAnalysisEngine()
		return nil, err
	}

	if data, err := json.Marshal(g); err == nil {
		if err := storage.SaveAnalysis(a.db, id, string(data)); err != nil {
			log.Println("no se pudo guardar el análisis:", err)
		}
	}
	return &g, nil
}

// CancelAnalysis detiene el análisis en curso, si lo hay.
func (a *App) CancelAnalysis() {
	a.analysisMu.Lock()
	defer a.analysisMu.Unlock()
	if a.analysisCancel != nil {
		a.analysisCancel()
		a.analysisCancel = nil
	}
}

// getAnalysisEngine usa una instancia aparte de Stockfish, a máxima fuerza,
// para no interferir con el nivel del bot de la partida.
func (a *App) getAnalysisEngine() (*bot.Engine, error) {
	a.engineMu.Lock()
	defer a.engineMu.Unlock()
	if a.analysisEngine != nil {
		return a.analysisEngine, nil
	}
	path, err := bot.Locate()
	if err != nil {
		return nil, err
	}
	eng, err := bot.Start(path)
	if err != nil {
		return nil, err
	}
	threads := runtime.NumCPU() - 1
	if threads < 1 {
		threads = 1
	}
	if threads > 4 {
		threads = 4
	}
	_ = eng.SetOption("Threads", strconv.Itoa(threads))
	_ = eng.SetOption("Hash", "64")
	a.analysisEngine = eng
	return eng, nil
}

func (a *App) resetAnalysisEngine() {
	a.engineMu.Lock()
	defer a.engineMu.Unlock()
	if a.analysisEngine != nil {
		a.analysisEngine.Close()
		a.analysisEngine = nil
	}
}
