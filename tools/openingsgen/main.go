// openingsgen convierte la lista de aperturas de Lichess
// (https://github.com/lichess-org/chess-openings, CC0) en una tabla
// posición -> apertura, para que la app no tenga que calcular nada al
// arrancar.
//
// Uso (desde la raíz del proyecto):
//
//	go run ./tools/openingsgen
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/notnil/chess"
)

const (
	inDir   = "tools/openingsgen/lichess"
	outFile = "functions/openings/data/openings.tsv"
)

func main() {
	seen := map[string]bool{}
	var rows []string
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		f, err := os.Open(filepath.Join(inDir, name+".tsv"))
		if err != nil {
			log.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		sc.Scan() // cabecera
		for sc.Scan() {
			cols := strings.Split(sc.Text(), "\t")
			if len(cols) < 3 {
				continue
			}
			pos, ply, err := playPGN(cols[2])
			if err != nil {
				log.Fatalf("%s %s: %v", cols[0], cols[1], err)
			}
			k := key(pos.String())
			if seen[k] {
				continue // la primera es la más general
			}
			seen[k] = true
			rows = append(rows, fmt.Sprintf("%s\t%s\t%s\t%d", k, cols[0], cols[1], ply))
		}
		if err := sc.Err(); err != nil {
			log.Fatal(err)
		}
		f.Close()
	}
	out := "key\teco\tname\tply\n" + strings.Join(rows, "\n") + "\n"
	if err := os.WriteFile(outFile, []byte(out), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("%d aperturas -> %s", len(rows), outFile)
}

// key debe coincidir con openings.key: tablero, turno y enroques.
func key(fen string) string {
	f := strings.Fields(fen)
	return f[0] + " " + f[1] + " " + f[2]
}

func playPGN(pgn string) (*chess.Position, int, error) {
	pos := chess.StartingPosition()
	ply := 0
	for _, tok := range strings.Fields(pgn) {
		if strings.HasSuffix(tok, ".") {
			continue
		}
		m, err := chess.AlgebraicNotation{}.Decode(pos, tok)
		if err != nil {
			return nil, 0, fmt.Errorf("jugada %q: %w", tok, err)
		}
		pos = pos.Update(m)
		ply++
	}
	return pos, ply, nil
}
