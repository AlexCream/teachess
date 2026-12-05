package main

import (
	"context"
	"fmt"

	"github.com/notnil/chess"

	"github.com/brighamskarda/chess/v2"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) QueShow(texto string) string {
	return "tu texto es: " + texto
}

type MoveResult struct {
	FEN   string `json:"fen"`
	Turn  string `json:"turn"`
	Valid bool   `json:"valid"`
}

func (a *App) MakeMove(gameID string, from string, to string) (MoveResult, error) {
	game, ok := a.activeGames[gameID] // donde sea que tengas guardado el *chess.Game en memoria
	if !ok {
		return MoveResult{}, fmt.Errorf("partida no encontrada: %s", gameID)
	}

	move, err := MovePlayer(game, from, to) // tu función que valida/convierte from-to a *chess.Move
	if err != nil {
		return MoveResult{}, err // esto es lo que el frontend atrapa en el catch
	}

	if err := game.Move(move); err != nil {
		return MoveResult{}, err // jugada ilegal según notnil/chess
	}

	turn := "w"
	if game.Position().Turn() == chess.Black {
		turn = "b"
	}

	return MoveResult{
		FEN:   game.Position().String(),
		Turn:  turn,
		Valid: true,
	}, nil
}

func MovePlayer(game *chess.Game, from, to string) error {
	var promotion string
	moveStr := from + to
	if NeedsPromotion(game, from, to) {
		for !AskPromotion(&promotion) {
			fmt.Println("Pieza inválida, intenta de nuevo (q/r/n/b)")
		}
		moveStr += promotion // "q", "r", "b", o "n"
	}
	return game.MoveStr(moveStr)
}
