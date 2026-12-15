// Package bot gestiona el proceso de Stockfish mediante el protocolo UCI.
package bot

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Engine es una instancia de Stockfish corriendo como proceso aparte.
// Es seguro usarlo desde varias goroutines: las órdenes se serializan.
type Engine struct {
	mu     sync.Mutex
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	lines  chan string
	closed chan struct{}
}

// Start lanza Stockfish y completa el saludo UCI.
func Start(path string) (*Engine, error) {
	cmd := exec.Command(path)
	hideWindow(cmd)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("no se pudo iniciar Stockfish (%s): %w", path, err)
	}

	e := &Engine{
		cmd:    cmd,
		stdin:  stdin,
		lines:  make(chan string, 256),
		closed: make(chan struct{}),
	}
	go e.readLoop(stdout)

	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.send("uci"); err != nil {
		e.Close()
		return nil, err
	}
	if _, err := e.waitFor("uciok", 10*time.Second); err != nil {
		e.Close()
		return nil, err
	}
	if err := e.syncReady(); err != nil {
		e.Close()
		return nil, err
	}
	return e, nil
}

func (e *Engine) readLoop(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		e.lines <- strings.TrimSpace(sc.Text())
	}
	close(e.closed)
}

func (e *Engine) send(cmd string) error {
	_, err := io.WriteString(e.stdin, cmd+"\n")
	return err
}

// waitFor lee líneas hasta encontrar una que empiece por prefix.
func (e *Engine) waitFor(prefix string, timeout time.Duration) (string, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case line := <-e.lines:
			if strings.HasPrefix(line, prefix) {
				return line, nil
			}
		case <-e.closed:
			return "", errors.New("Stockfish se cerró inesperadamente")
		case <-timer.C:
			return "", fmt.Errorf("Stockfish no respondió (%q)", prefix)
		}
	}
}

func (e *Engine) syncReady() error {
	if err := e.send("isready"); err != nil {
		return err
	}
	_, err := e.waitFor("readyok", 10*time.Second)
	return err
}

// SetOption envía "setoption name X value Y".
func (e *Engine) SetOption(name, value string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.send(fmt.Sprintf("setoption name %s value %s", name, value)); err != nil {
		return err
	}
	return e.syncReady()
}

// NewGame avisa al motor de que empieza una partida nueva.
func (e *Engine) NewGame() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.send("ucinewgame"); err != nil {
		return err
	}
	return e.syncReady()
}

// SearchLimits indica cuánto debe pensar el motor.
type SearchLimits struct {
	Depth    int // 0 = sin límite de profundidad
	MoveTime time.Duration
}

// BestMove pide la mejor jugada (en notación UCI, p. ej. "e2e4") para la
// posición fen. Devuelve "(none)" si no hay jugadas.
func (e *Engine) BestMove(ctx context.Context, fen string, lim SearchLimits) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if err := e.send("position fen " + fen); err != nil {
		return "", err
	}
	goCmd := "go"
	if lim.Depth > 0 {
		goCmd += fmt.Sprintf(" depth %d", lim.Depth)
	}
	if lim.MoveTime > 0 {
		goCmd += fmt.Sprintf(" movetime %d", lim.MoveTime.Milliseconds())
	}
	if goCmd == "go" {
		goCmd += " movetime 1000"
	}
	if err := e.send(goCmd); err != nil {
		return "", err
	}

	timeout := lim.MoveTime + 30*time.Second
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case line := <-e.lines:
			if strings.HasPrefix(line, "bestmove") {
				f := strings.Fields(line)
				if len(f) < 2 {
					return "", errors.New("respuesta de Stockfish inválida: " + line)
				}
				return f[1], nil
			}
		case <-ctx.Done():
			_ = e.send("stop")
			_, _ = e.waitFor("bestmove", 5*time.Second)
			return "", ctx.Err()
		case <-e.closed:
			return "", errors.New("Stockfish se cerró inesperadamente")
		case <-timer.C:
			_ = e.send("stop")
			return "", errors.New("Stockfish tardó demasiado")
		}
	}
}

// Score es una evaluación desde el punto de vista del bando que mueve.
type Score struct {
	CP     int  `json:"cp"`     // centipeones (100 = un peón de ventaja)
	Mate   int  `json:"mate"`   // jugadas hasta el mate; >0 gana el que mueve, <0 pierde
	IsMate bool `json:"isMate"` // true si Mate es válido (mate 0 = ya está mateado)
}

// Analysis es el resultado de analizar una posición.
type Analysis struct {
	Score    Score
	BestMove string   // UCI, "(none)" si no hay jugadas
	PV       []string // línea principal en UCI
	Depth    int
}

// Analyze evalúa la posición fen y devuelve evaluación, mejor jugada y línea.
func (e *Engine) Analyze(ctx context.Context, fen string, lim SearchLimits) (Analysis, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if err := e.send("position fen " + fen); err != nil {
		return Analysis{}, err
	}
	goCmd := "go"
	if lim.Depth > 0 {
		goCmd += fmt.Sprintf(" depth %d", lim.Depth)
	}
	if lim.MoveTime > 0 {
		goCmd += fmt.Sprintf(" movetime %d", lim.MoveTime.Milliseconds())
	}
	if goCmd == "go" {
		goCmd += " depth 15"
	}
	if err := e.send(goCmd); err != nil {
		return Analysis{}, err
	}

	var res Analysis
	timer := time.NewTimer(lim.MoveTime + 60*time.Second)
	defer timer.Stop()
	for {
		select {
		case line := <-e.lines:
			if strings.HasPrefix(line, "info ") {
				parseInfo(line, &res)
			} else if strings.HasPrefix(line, "bestmove") {
				f := strings.Fields(line)
				if len(f) >= 2 {
					res.BestMove = f[1]
				}
				return res, nil
			}
		case <-ctx.Done():
			_ = e.send("stop")
			_, _ = e.waitFor("bestmove", 5*time.Second)
			return res, ctx.Err()
		case <-e.closed:
			return res, errors.New("Stockfish se cerró inesperadamente")
		case <-timer.C:
			_ = e.send("stop")
			_, _ = e.waitFor("bestmove", 5*time.Second)
			return res, errors.New("Stockfish tardó demasiado")
		}
	}
}

// parseInfo lee una línea "info depth 18 ... score cp 34 ... pv e2e4 e7e5".
// Solo se usa la línea principal (multipv 1) y se ignoran cotas (lowerbound/upperbound).
func parseInfo(line string, res *Analysis) {
	f := strings.Fields(line)
	var (
		depth    int
		sc       Score
		hasScore bool
		pv       []string
	)
	for i := 1; i < len(f); i++ {
		switch f[i] {
		case "depth":
			if i+1 < len(f) {
				fmt.Sscan(f[i+1], &depth)
			}
		case "multipv":
			if i+1 < len(f) && f[i+1] != "1" {
				return
			}
		case "lowerbound", "upperbound":
			return
		case "score":
			if i+2 < len(f) {
				var v int
				fmt.Sscan(f[i+2], &v)
				switch f[i+1] {
				case "cp":
					sc = Score{CP: v}
					hasScore = true
				case "mate":
					sc = Score{Mate: v, IsMate: true}
					hasScore = true
				}
			}
		case "pv":
			pv = append([]string(nil), f[i+1:]...)
			i = len(f)
		}
	}
	if !hasScore {
		return
	}
	res.Score = sc
	res.Depth = depth
	if len(pv) > 0 {
		res.PV = pv
	}
}

// Close termina el proceso del motor.
func (e *Engine) Close() {
	if e == nil || e.cmd == nil || e.cmd.Process == nil {
		return
	}
	_ = e.send("quit")
	done := make(chan struct{})
	go func() { _ = e.cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		_ = e.cmd.Process.Kill()
	}
}
