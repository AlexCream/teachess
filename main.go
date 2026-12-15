package main

import (
	"embed"
	"log"
	"os"

	"teachess/functions/gameplay"
	"teachess/functions/storage"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	db, err := storage.InitDB()
	if err != nil {
		panic("Error al abrir la base de datos: " + err.Error())
	}

	// Completar datos de partidas guardadas con versiones anteriores.
	if err := storage.Backfill(db, func(pgn string) int {
		_, moves, err := gameplay.Replay(pgn)
		if err != nil {
			return 0
		}
		return len(moves)
	}); err != nil {
		log.Println("backfill:", err)
	}

	app := NewApp(db)

	err = wails.Run(&options.App{
		Title:     "Teachess",
		Width:     1100,
		Height:    800,
		MinWidth:  800,
		MinHeight: 600,
		// Solo desarrollo: probar desde el navegador sin que se abra la ventana.
		StartHidden: os.Getenv("TEACHESS_HIDDEN") == "1",
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		panic("Error: " + err.Error())
	}
}
