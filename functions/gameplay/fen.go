package gameplay

import (
	"errors"
	"fmt"
	"strings"

	"github.com/notnil/chess"
)

// ValidateFEN comprueba que una posición se puede jugar y la devuelve
// normalizada: quita derechos de enroque y casillas al paso imposibles y
// completa los contadores que falten. Los errores están en español para
// mostrárselos tal cual al usuario del editor.
func ValidateFEN(fen string) (string, error) {
	fields := strings.Fields(strings.TrimSpace(fen))
	if len(fields) == 0 {
		return "", errors.New("la posición está vacía")
	}
	if len(fields) < 2 {
		fields = append(fields, "w")
	}
	for len(fields) < 6 {
		fields = append(fields, map[int]string{2: "-", 3: "-", 4: "0", 5: "1"}[len(fields)])
	}
	fields = fields[:6]

	board, err := parsePlacement(fields[0])
	if err != nil {
		return "", err
	}
	turn := fields[1]
	if turn != "w" && turn != "b" {
		return "", errors.New("el turno tiene que ser «w» (blancas) o «b» (negras)")
	}

	// Reyes: exactamente uno por bando.
	var kings [2]int
	for sq, p := range board {
		switch p {
		case 'K':
			kings[0]++
		case 'k':
			kings[1]++
		case 'P', 'p':
			if r := sq / 8; r == 0 || r == 7 {
				return "", errors.New("no puede haber peones en la primera ni en la última fila")
			}
		}
	}
	if kings[0] != 1 || kings[1] != 1 {
		return "", errors.New("cada bando tiene que tener exactamente un rey")
	}
	wk, bk := indexOf(board, 'K'), indexOf(board, 'k')
	if abs(wk%8-bk%8) <= 1 && abs(wk/8-bk/8) <= 1 {
		return "", errors.New("los reyes no pueden estar pegados")
	}
	// El bando que NO mueve no puede estar en jaque.
	if turn == "w" && attacked(board, bk, true) {
		return "", errors.New("el rey negro está en jaque y le toca a las blancas: cambia el turno o la posición")
	}
	if turn == "b" && attacked(board, wk, false) {
		return "", errors.New("el rey blanco está en jaque y le toca a las negras: cambia el turno o la posición")
	}

	fields[2] = fixCastling(board, fields[2])
	fields[3] = fixEnPassant(board, turn, fields[3])
	if !isNumber(fields[4]) {
		fields[4] = "0"
	}
	if !isNumber(fields[5]) || fields[5] == "0" {
		fields[5] = "1"
	}

	out := strings.Join(fields, " ")
	opt, err := chess.FEN(out)
	if err != nil {
		return "", fmt.Errorf("posición no válida: %w", err)
	}
	g := chess.NewGame(opt)
	switch g.Position().Status() {
	case chess.Checkmate:
		return "", errors.New("la posición ya es jaque mate: no queda nada que jugar")
	case chess.Stalemate:
		return "", errors.New("la posición ya es ahogado: no queda nada que jugar")
	}
	return out, nil
}

// parsePlacement lee la parte de piezas del FEN. Índice 0 = a1, 63 = h8.
func parsePlacement(s string) ([64]byte, error) {
	var b [64]byte
	rows := strings.Split(s, "/")
	if len(rows) != 8 {
		return b, errors.New("el tablero tiene que tener 8 filas")
	}
	for i, row := range rows {
		rank := 7 - i
		file := 0
		for _, c := range row {
			switch {
			case c >= '1' && c <= '8':
				file += int(c - '0')
			case strings.ContainsRune("KQRBNPkqrbnp", c):
				if file < 8 {
					b[rank*8+file] = byte(c)
				}
				file++
			default:
				return b, fmt.Errorf("carácter no válido en el tablero: %q", c)
			}
		}
		if file != 8 {
			return b, fmt.Errorf("la fila %d no tiene 8 casillas", rank+1)
		}
	}
	return b, nil
}

func indexOf(b [64]byte, p byte) int {
	for i, x := range b {
		if x == p {
			return i
		}
	}
	return -1
}

// attacked indica si la casilla sq está atacada por las blancas (byWhite) o
// por las negras.
func attacked(b [64]byte, sq int, byWhite bool) bool {
	f, r := sq%8, sq/8
	own := func(p byte) byte { // pieza del atacante
		if byWhite {
			return p - 'a' + 'A'
		}
		return p
	}
	at := func(ff, rr int) byte {
		if ff < 0 || ff > 7 || rr < 0 || rr > 7 {
			return 0
		}
		return b[rr*8+ff]
	}
	// Peones: atacan en diagonal hacia delante.
	dir := -1 // un peón blanco que ataca sq está una fila por debajo
	if !byWhite {
		dir = 1
	}
	if at(f-1, r+dir) == own('p') || at(f+1, r+dir) == own('p') {
		return true
	}
	for _, d := range [][2]int{{1, 2}, {2, 1}, {-1, 2}, {-2, 1}, {1, -2}, {2, -1}, {-1, -2}, {-2, -1}} {
		if at(f+d[0], r+d[1]) == own('n') {
			return true
		}
	}
	for df := -1; df <= 1; df++ {
		for dr := -1; dr <= 1; dr++ {
			if (df != 0 || dr != 0) && at(f+df, r+dr) == own('k') {
				return true
			}
		}
	}
	slide := func(dirs [][2]int, pieces ...byte) bool {
		for _, d := range dirs {
			for ff, rr := f+d[0], r+d[1]; ff >= 0 && ff < 8 && rr >= 0 && rr < 8; ff, rr = ff+d[0], rr+d[1] {
				p := b[rr*8+ff]
				if p == 0 {
					continue
				}
				for _, x := range pieces {
					if p == own(x) {
						return true
					}
				}
				break
			}
		}
		return false
	}
	return slide([][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}, 'r', 'q') ||
		slide([][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}, 'b', 'q')
}

// fixCastling deja solo los derechos de enroque posibles con las piezas
// en su casilla original.
func fixCastling(b [64]byte, c string) string {
	ok := map[rune]bool{
		'K': b[4] == 'K' && b[7] == 'R',
		'Q': b[4] == 'K' && b[0] == 'R',
		'k': b[60] == 'k' && b[63] == 'r',
		'q': b[60] == 'k' && b[56] == 'r',
	}
	out := ""
	for _, r := range "KQkq" {
		if strings.ContainsRune(c, r) && ok[r] {
			out += string(r)
		}
	}
	if out == "" {
		return "-"
	}
	return out
}

// fixEnPassant conserva la casilla al paso solo si un peón acaba de avanzar
// dos casillas y puede capturarse.
func fixEnPassant(b [64]byte, turn, ep string) string {
	if len(ep) != 2 || ep[0] < 'a' || ep[0] > 'h' {
		return "-"
	}
	f := int(ep[0] - 'a')
	switch {
	case turn == "w" && ep[1] == '6' && b[4*8+f] == 'p' && b[5*8+f] == 0 && b[6*8+f] == 0:
		return ep
	case turn == "b" && ep[1] == '3' && b[3*8+f] == 'P' && b[2*8+f] == 0 && b[1*8+f] == 0:
		return ep
	}
	return "-"
}

func isNumber(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
