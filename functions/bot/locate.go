package bot

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

// Locate busca el ejecutable de Stockfish, en este orden:
//  1. variable de entorno TEACHESS_STOCKFISH
//  2. carpeta "engine" junto al ejecutable de la app (para la versión publicada)
//  3. carpeta "engine" en el directorio actual (desarrollo)
//  4. D:\stockfish (instalación local de desarrollo)
func Locate() (string, error) {
	if p := os.Getenv("TEACHESS_STOCKFISH"); p != "" {
		if isFile(p) {
			return p, nil
		}
		return "", errors.New("TEACHESS_STOCKFISH apunta a un archivo que no existe: " + p)
	}

	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), "engine"))
	}
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, filepath.Join(wd, "engine"))
	}
	if runtime.GOOS == "windows" {
		dirs = append(dirs, `D:\stockfish`)
	}

	for _, d := range dirs {
		for _, pattern := range candidates() {
			matches, _ := filepath.Glob(filepath.Join(d, pattern))
			for _, m := range matches {
				if isFile(m) {
					return m, nil
				}
			}
		}
	}
	return "", errors.New("no se encontró Stockfish. Colócalo en la carpeta 'engine' o define TEACHESS_STOCKFISH")
}

func candidates() []string {
	if runtime.GOOS == "windows" {
		return []string{"stockfish.exe", "stockfish*.exe"}
	}
	return []string{"stockfish", "stockfish*"}
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
