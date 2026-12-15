package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"sync"
	"time"

	"teachess/functions/bot"
	"teachess/functions/gameplay"
	"teachess/functions/openings"
	"teachess/functions/puzzles"
	"teachess/functions/storage"
)

// App expone al frontend las funciones del backend (bindings de Wails).
type App struct {
	ctx context.Context
	db  *sql.DB

	engineMu       sync.Mutex
	engine         *bot.Engine // el rival, con el nivel de la partida
	analysisEngine *bot.Engine // análisis a máxima fuerza
	engineErr      error

	analysisMu     sync.Mutex
	analysisCancel context.CancelFunc

	insights insightCache // evaluaciones del maestro en vivo, por FEN

	mu      sync.Mutex
	session *gameplay.Session
	savedID int64 // id en la BD de la partida actual, 0 si no se ha guardado

	puzzleMu    sync.Mutex
	puzzle      *puzzles.Session
	puzzleWrong *wrongMove // último intento fallido, para que el maestro lo explique
}

func NewApp(db *sql.DB) *App {
	return &App{db: db}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Arrancar Stockfish en segundo plano para no retrasar la ventana.
	go func() { _, _ = a.getEngine() }()
	// Cargar la tabla de aperturas antes de que haga falta.
	go func() {
		if err := openings.Err(); err != nil {
			log.Println("aperturas:", err)
		}
	}()
}

func (a *App) shutdown(ctx context.Context) {
	a.CancelAnalysis()
	a.engineMu.Lock()
	defer a.engineMu.Unlock()
	for _, e := range []**bot.Engine{&a.engine, &a.analysisEngine} {
		if *e != nil {
			(*e).Close()
			*e = nil
		}
	}
	if a.db != nil {
		a.db.Close()
	}
}

// getEngine devuelve el motor, arrancándolo si hace falta.
func (a *App) getEngine() (*bot.Engine, error) {
	a.engineMu.Lock()
	defer a.engineMu.Unlock()
	if a.engine != nil {
		return a.engine, nil
	}
	path, err := bot.Locate()
	if err == nil {
		a.engine, err = bot.Start(path)
	}
	if err != nil {
		a.engineErr = err
		log.Println("Stockfish:", err)
		return nil, err
	}
	a.engineErr = nil
	return a.engine, nil
}

// resetEngine descarta un motor que dejó de responder.
func (a *App) resetEngine() {
	a.engineMu.Lock()
	defer a.engineMu.Unlock()
	if a.engine != nil {
		a.engine.Close()
		a.engine = nil
	}
}

// EngineStatus indica si Stockfish está listo ("" = todo bien).
func (a *App) EngineStatus() string {
	if _, err := a.getEngine(); err != nil {
		return err.Error()
	}
	return ""
}

// GetLevels devuelve los niveles de dificultad para el selector.
func (a *App) GetLevels() []bot.Level {
	return bot.Levels
}

// NewGame empieza una partida contra el bot desde la posición inicial.
// color: "w", "b" o "random"; level: 1–10.
func (a *App) NewGame(color string, level int) (gameplay.State, error) {
	return a.NewGameWith(gameplay.Options{Mode: gameplay.ModeBot, Color: color, Level: level})
}

// NewGameWith empieza una partida contra el bot o entre dos personas,
// opcionalmente desde una posición personalizada. Si le toca al bot, el
// frontend debe llamar a BotMove después.
func (a *App) NewGameWith(o gameplay.Options) (gameplay.State, error) {
	s, err := gameplay.NewSessionWith(o)
	if err != nil {
		return gameplay.State{}, err
	}
	if s.Human() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.session = s
		a.savedID = 0
		return a.state(), nil
	}
	eng, err := a.getEngine()
	if err != nil {
		return gameplay.State{}, err
	}
	lv := s.Level()
	if err := eng.NewGame(); err != nil {
		a.resetEngine()
		return gameplay.State{}, err
	}
	if err := eng.SetOption("Skill Level", strconv.Itoa(lv.Skill)); err != nil {
		a.resetEngine()
		return gameplay.State{}, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.session = s
	a.savedID = 0
	return a.state(), nil
}

// GetState devuelve el estado de la partida actual.
func (a *App) GetState() (gameplay.State, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == nil {
		return gameplay.State{}, errors.New("no hay partida en curso")
	}
	return a.state(), nil
}

// PlayerMove aplica la jugada del jugador (UCI, p. ej. "e2e4" o "e7e8q").
func (a *App) PlayerMove(uci string) (gameplay.State, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == nil {
		return gameplay.State{}, errors.New("no hay partida en curso")
	}
	if !a.session.IsPlayerTurn() {
		return a.state(), errors.New("no es tu turno")
	}
	if err := a.session.Play(uci); err != nil {
		return a.state(), err
	}
	a.saveIfOver()
	return a.state(), nil
}

// BotMove hace que Stockfish juegue su jugada.
func (a *App) BotMove() (gameplay.State, error) {
	a.mu.Lock()
	s := a.session
	if s == nil {
		a.mu.Unlock()
		return gameplay.State{}, errors.New("no hay partida en curso")
	}
	if s.Over() || s.IsPlayerTurn() {
		st := a.state()
		a.mu.Unlock()
		return st, nil
	}
	fen, ply, lv := s.FEN(), s.Ply(), s.Level()
	random := ""
	if lv.RandomPct > 0 && rand.Intn(100) < lv.RandomPct {
		random = s.RandomMove()
	}
	a.mu.Unlock()

	move := random
	if move == "" {
		eng, err := a.getEngine()
		if err != nil {
			return gameplay.State{}, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		move, err = eng.BestMove(ctx, fen, bot.SearchLimits{Depth: lv.Depth, MoveTime: lv.MoveTime})
		if err != nil {
			a.resetEngine()
			return gameplay.State{}, fmt.Errorf("error del motor: %w", err)
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	// La partida pudo cambiar mientras el motor pensaba (nueva partida, deshacer…).
	if a.session != s || s.Ply() != ply {
		if a.session == nil {
			return gameplay.State{}, errors.New("no hay partida en curso")
		}
		return a.state(), nil
	}
	if err := s.Play(move); err != nil {
		return a.state(), fmt.Errorf("el motor propuso una jugada inválida (%s): %w", move, err)
	}
	a.saveIfOver()
	return a.state(), nil
}

// Undo deshace la última jugada del jugador (y la respuesta del bot).
func (a *App) Undo() (gameplay.State, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == nil {
		return gameplay.State{}, errors.New("no hay partida en curso")
	}
	if err := a.session.Undo(); err != nil {
		return a.state(), err
	}
	return a.state(), nil
}

// Resign hace que el jugador abandone.
func (a *App) Resign() (gameplay.State, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == nil {
		return gameplay.State{}, errors.New("no hay partida en curso")
	}
	a.session.Resign()
	a.saveIfOver()
	return a.state(), nil
}

// state devuelve el estado de la partida actual con su id guardado.
// Llamar con a.mu tomado.
func (a *App) state() gameplay.State {
	st := a.session.State()
	st.SavedID = a.savedID
	return st
}

// saveIfOver guarda la partida terminada una sola vez. Llamar con a.mu tomado.
func (a *App) saveIfOver() {
	if a.savedID != 0 || a.db == nil || a.session == nil || !a.session.Over() {
		return
	}
	st := a.session.State()
	name, kind, level := fmt.Sprintf("Contra Stockfish nivel %d", st.Level), "bot", st.Level
	if st.Mode == gameplay.ModeHuman {
		name, kind, level = "Dos jugadores", "human", 0
	}
	if st.StartFEN != "" {
		name += " · posición personalizada"
	}
	id, err := storage.SaveGame(a.db, storage.NewGame{
		Name:          name,
		PlayerName:    a.session.PlayerName(),
		PlayerColor:   st.PlayerColor,
		Kind:          kind,
		Level:         level,
		Result:        st.Result,
		Reason:        st.Reason,
		PlyCount:      len(st.History),
		FinalPosition: st.FEN,
		PGN:           st.PGN,
	})
	if err != nil {
		log.Println("no se pudo guardar la partida:", err)
		return
	}
	a.savedID = id
}
