package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"teachess/functions/gameplay"
	"teachess/functions/storage"

	"github.com/notnil/chess"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// --- Editor de posiciones y tableros guardados ---------------------------

// PositionCheck es el resultado de validar una posición del editor.
type PositionCheck struct {
	FEN   string `json:"fen"`   // normalizada ("" si no es válida)
	Error string `json:"error"` // por qué no se puede jugar ("" si es válida)
}

// CheckPosition valida una posición del editor sin lanzar error: el editor
// la llama en cada cambio para mostrar el aviso al momento.
func (a *App) CheckPosition(fen string) PositionCheck {
	norm, err := gameplay.ValidateFEN(fen)
	if err != nil {
		return PositionCheck{Error: err.Error()}
	}
	return PositionCheck{FEN: norm}
}

// ListBoards devuelve los tableros guardados.
func (a *App) ListBoards() ([]storage.Board, error) {
	if a.db == nil {
		return nil, errors.New("no hay base de datos")
	}
	return storage.ListBoards(a.db)
}

// SaveBoard guarda un tablero (id 0 = nuevo). La posición se valida antes.
func (a *App) SaveBoard(id int64, name, fen string) (storage.Board, error) {
	if a.db == nil {
		return storage.Board{}, errors.New("no hay base de datos")
	}
	norm, err := gameplay.ValidateFEN(fen)
	if err != nil {
		return storage.Board{}, err
	}
	return storage.SaveBoard(a.db, id, name, norm)
}

// DeleteBoard borra un tablero guardado.
func (a *App) DeleteBoard(id int64) error {
	if a.db == nil {
		return errors.New("no hay base de datos")
	}
	return storage.DeleteBoard(a.db, id)
}

// --- Importar y exportar partidas (PGN) ----------------------------------

// ImportResult resume una importación de PGN.
type ImportResult struct {
	Imported int      `json:"imported"`
	FirstID  int64    `json:"firstId"` // id de la primera partida importada (0 si ninguna)
	Errors   []string `json:"errors"`  // partidas que no se pudieron leer
	Canceled bool     `json:"canceled"`
}

const maxImport = 500

var eventTag = regexp.MustCompile(`(?m)^\s*\[Event\s`)

// ImportPGN guarda en Mis partidas todas las partidas de un texto PGN.
func (a *App) ImportPGN(text string) (ImportResult, error) {
	if a.db == nil {
		return ImportResult{}, errors.New("no hay base de datos")
	}
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if text == "" {
		return ImportResult{}, errors.New("no hay ninguna partida que importar")
	}
	res := ImportResult{Errors: []string{}}
	for i, chunk := range splitPGN(text) {
		if res.Imported >= maxImport {
			res.Errors = append(res.Errors, fmt.Sprintf("solo se importan %d partidas de una vez", maxImport))
			break
		}
		id, err := a.importOne(chunk)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("partida %d: %v", i+1, err))
			continue
		}
		if res.FirstID == 0 {
			res.FirstID = id
		}
		res.Imported++
	}
	if res.Imported == 0 && len(res.Errors) > 0 {
		return res, errors.New("no se pudo leer ninguna partida: " + res.Errors[0])
	}
	return res, nil
}

// splitPGN separa un archivo con varias partidas por su etiqueta [Event].
func splitPGN(text string) []string {
	idx := eventTag.FindAllStringIndex(text, -1)
	if len(idx) <= 1 {
		return []string{text}
	}
	out := []string{}
	if pre := strings.TrimSpace(text[:idx[0][0]]); pre != "" {
		out = append(out, pre)
	}
	for i, m := range idx {
		end := len(text)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		out = append(out, strings.TrimSpace(text[m[0]:end]))
	}
	return out
}

func (a *App) importOne(pgn string) (int64, error) {
	opt, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return 0, fmt.Errorf("PGN no válido (%v)", err)
	}
	g := chess.NewGame(opt)
	if len(g.Moves()) == 0 {
		return 0, errors.New("no tiene jugadas")
	}
	tag := func(k string) string {
		if t := g.GetTagPair(k); t != nil && t.Value != "?" {
			return strings.TrimSpace(t.Value)
		}
		return ""
	}
	name := "Partida importada"
	if w, b := tag("White"), tag("Black"); w != "" || b != "" {
		name = fmt.Sprintf("%s – %s", orDefault(w, "Blancas"), orDefault(b, "Negras"))
	}
	if ev := tag("Event"); ev != "" {
		name += " · " + ev
	}
	result := g.Outcome().String()
	if r := tag("Result"); r == "1-0" || r == "0-1" || r == "1/2-1/2" {
		result = r
	}
	reason := ""
	if g.Method() == chess.Checkmate {
		reason = "Jaque mate"
	}
	return storage.SaveGame(a.db, storage.NewGame{
		Name:          name,
		PlayerName:    tag("White"),
		PlayerColor:   "w",
		Kind:          "import",
		Result:        result,
		Reason:        reason,
		PlyCount:      len(g.Moves()),
		FinalPosition: g.Position().String(),
		PGN:           g.String(),
	})
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// ImportPGNFile abre el diálogo para elegir un archivo .pgn y lo importa.
func (a *App) ImportPGNFile() (ImportResult, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Importar partidas (PGN)",
		Filters: []runtime.FileFilter{{DisplayName: "Partidas PGN (*.pgn)", Pattern: "*.pgn"}, {DisplayName: "Texto (*.txt)", Pattern: "*.txt"}},
	})
	if err != nil {
		return ImportResult{}, err
	}
	if path == "" {
		return ImportResult{Canceled: true, Errors: []string{}}, nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return ImportResult{}, err
	}
	if info.Size() > 20<<20 {
		return ImportResult{}, errors.New("el archivo es demasiado grande (máximo 20 MB)")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ImportResult{}, err
	}
	return a.ImportPGN(string(data))
}

// GetGamePGN devuelve el PGN de una partida guardada (para copiarlo).
func (a *App) GetGamePGN(id int64) (string, error) {
	if a.db == nil {
		return "", errors.New("no hay base de datos")
	}
	g, err := storage.GetGame(a.db, id)
	if err != nil {
		return "", err
	}
	return g.PGN, nil
}

var unsafeName = regexp.MustCompile(`[^\p{L}\p{N} _.-]+`)

// ExportGamePGN guarda el PGN de una partida en un archivo elegido por el
// usuario. Devuelve la ruta, o "" si se canceló.
func (a *App) ExportGamePGN(id int64) (string, error) {
	if a.db == nil {
		return "", errors.New("no hay base de datos")
	}
	g, err := storage.GetGame(a.db, id)
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(unsafeName.ReplaceAllString(g.Name, " "))
	if name == "" {
		name = "partida"
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Exportar partida (PGN)",
		DefaultFilename: fmt.Sprintf("Teachess %d - %s.pgn", g.ID, name),
		Filters:         []runtime.FileFilter{{DisplayName: "Partidas PGN (*.pgn)", Pattern: "*.pgn"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(path), ".pgn") {
		path += ".pgn"
	}
	return path, os.WriteFile(path, []byte(strings.TrimSpace(g.PGN)+"\n"), 0o644)
}
