// puzzlepick elige un subconjunto de puzzles de la base de datos de Lichess
// (https://database.lichess.org/, licencia CC0) para incluirlo en la app.
//
// Uso:
//
//	go run . -in lichess_db_puzzle.csv.zst -out ../../functions/puzzles/data/puzzles.csv
//
// Es una herramienta de desarrollo: no forma parte de la app.
package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/klauspost/compress/zstd"
)

const (
	minRating, maxRating = 400, 2800
	bandWidth            = 100 // tramos generales de 100 puntos
	perBand              = 150 // puzzles por tramo general
	themeBandWidth       = 300 // tramos por tema
	perThemeBand         = 15  // puzzles por tema y tramo
)

// Temas que se pueden elegir en la app: queremos suficientes de cada uno.
var curated = []string{
	"mateIn1", "mateIn2", "mateIn3", "fork", "pin", "skewer", "discoveredAttack",
	"hangingPiece", "backRankMate", "sacrifice", "deflection", "attraction",
	"trappedPiece", "promotion", "endgame", "opening", "doubleCheck",
	"capturingDefender", "smotheredMate", "zugzwang", "quietMove", "intermezzo",
}

type row struct {
	id, fen, moves, themes string
	rating                 int
}

// reservoir guarda una muestra uniforme de tamaño fijo (algoritmo R).
type reservoir struct {
	size  int
	seen  int
	items []row
}

func (r *reservoir) add(x row, rng *rand.Rand) {
	r.seen++
	if len(r.items) < r.size {
		r.items = append(r.items, x)
		return
	}
	if j := rng.Intn(r.seen); j < r.size {
		r.items[j] = x
	}
}

func main() {
	in := flag.String("in", "lichess_db_puzzle.csv.zst", "CSV de Lichess (.zst o .csv)")
	out := flag.String("out", "puzzles.csv", "archivo de salida")
	flag.Parse()

	f, err := os.Open(*in)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	var src io.Reader = bufio.NewReaderSize(f, 1<<20)
	if strings.HasSuffix(*in, ".zst") {
		dec, err := zstd.NewReader(src)
		if err != nil {
			log.Fatal(err)
		}
		defer dec.Close()
		src = dec
	}

	r := csv.NewReader(src)
	r.ReuseRecord = true
	header, err := r.Read()
	if err != nil {
		log.Fatal(err)
	}
	col := map[string]int{}
	for i, h := range header {
		col[h] = i
	}
	for _, h := range []string{"PuzzleId", "FEN", "Moves", "Rating", "RatingDeviation", "Popularity", "NbPlays", "Themes"} {
		if _, ok := col[h]; !ok {
			log.Fatalf("falta la columna %s", h)
		}
	}

	rng := rand.New(rand.NewSource(42)) // determinista: misma selección cada vez
	bands := map[int]*reservoir{}
	themeBands := map[string]*reservoir{}
	isCurated := map[string]bool{}
	for _, t := range curated {
		isCurated[t] = true
	}

	total, eligible := 0, 0
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		total++
		rating, _ := strconv.Atoi(rec[col["Rating"]])
		dev, _ := strconv.Atoi(rec[col["RatingDeviation"]])
		pop, _ := strconv.Atoi(rec[col["Popularity"]])
		plays, _ := strconv.Atoi(rec[col["NbPlays"]])
		if rating < minRating || rating >= maxRating || dev > 80 || pop < 85 || plays < 500 {
			continue
		}
		eligible++
		x := row{
			id: rec[col["PuzzleId"]], fen: rec[col["FEN"]], moves: rec[col["Moves"]],
			themes: rec[col["Themes"]], rating: rating,
		}
		b := rating / bandWidth
		if bands[b] == nil {
			bands[b] = &reservoir{size: perBand}
		}
		bands[b].add(x, rng)
		for _, t := range strings.Fields(x.themes) {
			if !isCurated[t] {
				continue
			}
			key := fmt.Sprintf("%s/%d", t, rating/themeBandWidth)
			if themeBands[key] == nil {
				themeBands[key] = &reservoir{size: perThemeBand}
			}
			themeBands[key].add(x, rng)
		}
		if total%1_000_000 == 0 {
			log.Printf("%d leídos, %d válidos", total, eligible)
		}
	}

	picked := map[string]row{}
	for _, res := range bands {
		for _, x := range res.items {
			picked[x.id] = x
		}
	}
	for _, res := range themeBands {
		for _, x := range res.items {
			picked[x.id] = x
		}
	}
	list := make([]row, 0, len(picked))
	for _, x := range picked {
		list = append(list, x)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].rating != list[j].rating {
			return list[i].rating < list[j].rating
		}
		return list[i].id < list[j].id
	})

	of, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	w := csv.NewWriter(of)
	w.Write([]string{"id", "fen", "moves", "rating", "themes"})
	for _, x := range list {
		w.Write([]string{x.id, x.fen, x.moves, strconv.Itoa(x.rating), x.themes})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		log.Fatal(err)
	}
	if err := of.Close(); err != nil {
		log.Fatal(err)
	}

	counts := map[string]int{}
	for _, x := range list {
		for _, t := range strings.Fields(x.themes) {
			counts[t]++
		}
	}
	log.Printf("total %d, válidos %d, elegidos %d", total, eligible, len(list))
	for _, t := range curated {
		log.Printf("  %-18s %d", t, counts[t])
	}
}
