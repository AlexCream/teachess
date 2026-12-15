// Package openings reconoce aperturas por la posición. Los datos vienen de
// https://github.com/lichess-org/chess-openings (dominio público / CC0).
package openings

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/notnil/chess"
)

//go:embed data/openings.tsv
var rawData string

// Opening es una apertura de la lista.
type Opening struct {
	ECO    string `json:"eco"`
	Name   string `json:"name"`   // en español
	NameEN string `json:"nameEn"` // original de Lichess
	Ply    int    `json:"ply"`    // jugadas (medias) de la línea
}

var (
	once    sync.Once
	byPos   map[string]Opening
	loadErr error
)

// key identifica una posición sin contar las jugadas ni la casilla al paso,
// para que las transposiciones coincidan.
func key(fen string) string {
	f := strings.Fields(fen)
	if len(f) < 3 {
		return fen
	}
	return f[0] + " " + f[1] + " " + f[2]
}

// load lee la tabla generada por tools/openingsgen. No usa la librería de
// ajedrez: solo parte texto, así que es rápido.
func load() {
	byPos = map[string]Opening{}
	lines := strings.Split(strings.TrimSpace(rawData), "\n")
	for _, line := range lines[1:] {
		cols := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(cols) < 4 {
			loadErr = fmt.Errorf("línea mal formada: %q", line)
			return
		}
		ply, _ := strconv.Atoi(cols[3])
		byPos[cols[0]] = Opening{ECO: cols[1], NameEN: cols[2], Name: Translate(cols[2]), Ply: ply}
	}
}

// Lookup devuelve la apertura de una posición exacta, si está en la lista.
func Lookup(pos *chess.Position) (Opening, bool) { return LookupFEN(pos.String()) }

// LookupFEN es Lookup a partir de un FEN.
func LookupFEN(fen string) (Opening, bool) {
	once.Do(load)
	if loadErr != nil {
		return Opening{}, false
	}
	o, ok := byPos[key(fen)]
	return o, ok
}

// Err indica si los datos no se pudieron cargar.
func Err() error {
	once.Do(load)
	return loadErr
}

// ForGame devuelve la última apertura reconocida en la secuencia de
// posiciones en FEN (la más concreta a la que llegó la partida).
func ForGame(fens []string) *Opening {
	var best *Opening
	for _, f := range fens {
		if o, ok := LookupFEN(f); ok {
			best = &o
		}
	}
	return best
}
