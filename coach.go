package main

import (
	"context"
	"errors"
	"sync"
	"time"

	"teachess/functions/analisis"
	"teachess/functions/bot"

	"github.com/notnil/chess"
)

// Búsqueda rápida para el maestro en vivo: debe responder en menos de 1 s.
var liveLimits = bot.SearchLimits{Depth: 14, MoveTime: 400 * time.Millisecond}

// Insight es lo que el maestro sabe de la posición actual.
type Insight struct {
	FEN     string        `json:"fen"`
	Eval    analisis.Eval `json:"eval"`
	BestUCI string        `json:"bestUci"`
	BestSAN string        `json:"bestSan"`
}

// insightCache guarda evaluaciones por FEN para no repetir búsquedas.
type insightCache struct {
	mu sync.Mutex
	m  map[string]analisis.PosInfo
}

func (c *insightCache) get(fen string) (analisis.PosInfo, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.m[fen]
	return v, ok
}

func (c *insightCache) put(fen string, v analisis.PosInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil || len(c.m) > 500 {
		c.m = map[string]analisis.PosInfo{}
	}
	c.m[fen] = v
}

func (a *App) evalLive(pos *chess.Position) (analisis.PosInfo, error) {
	fen := pos.String()
	if v, ok := a.insights.get(fen); ok {
		return v, nil
	}
	eng, err := a.getAnalysisEngine()
	if err != nil {
		return analisis.PosInfo{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	info, err := analisis.EvalPosition(ctx, eng, pos, liveLimits)
	if err != nil {
		a.resetAnalysisEngine()
		return analisis.PosInfo{}, err
	}
	a.insights.put(fen, info)
	return info, nil
}

func (a *App) currentPosition() (*chess.Position, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == nil {
		return nil, errors.New("no hay partida en curso")
	}
	return a.session.Position(), nil
}

// GetInsight evalúa la posición actual (para la barra de evaluación).
func (a *App) GetInsight() (Insight, error) {
	pos, err := a.currentPosition()
	if err != nil {
		return Insight{}, err
	}
	info, err := a.evalLive(pos)
	if err != nil {
		return Insight{}, err
	}
	return toInsight(pos, info), nil
}

// Hint devuelve la mejor jugada para el jugador y cuenta la pista.
func (a *App) Hint() (Insight, error) {
	a.mu.Lock()
	if a.session == nil || !a.session.IsPlayerTurn() {
		a.mu.Unlock()
		return Insight{}, errors.New("ahora no es tu turno")
	}
	pos := a.session.Position()
	a.session.UseHint()
	a.mu.Unlock()

	info, err := a.evalLive(pos)
	if err != nil {
		return Insight{}, err
	}
	return toInsight(pos, info), nil
}

// CoachLastMove califica y explica la última jugada del jugador.
func (a *App) CoachLastMove() (*analisis.Move, error) {
	a.mu.Lock()
	if a.session == nil {
		a.mu.Unlock()
		return nil, errors.New("no hay partida en curso")
	}
	ply, before, m, after, ok := a.session.LastPlayerMove()
	a.mu.Unlock()
	if !ok {
		return nil, nil
	}

	ib, err := a.evalLive(before)
	if err != nil {
		return nil, err
	}
	ia, err := a.evalLive(after)
	if err != nil {
		return nil, err
	}
	mv := analisis.BuildMove(ply, before, m, after, ib, ia)
	return &mv, nil
}

func toInsight(pos *chess.Position, info analisis.PosInfo) Insight {
	ins := Insight{FEN: pos.String(), Eval: info.Eval, BestUCI: info.Best}
	for _, m := range pos.ValidMoves() {
		if m.String() == info.Best {
			ins.BestSAN = chess.AlgebraicNotation{}.Encode(pos, m)
			break
		}
	}
	return ins
}
