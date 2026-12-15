# Teachess

A desktop app for learning chess. You play against the Stockfish engine and a built-in "coach" grades every move, explains why it was good or bad, and suggests the idea behind the best line.

Personal project, in active development.

## Features
- **Play** against Stockfish: choose color and strength, promotion picker, undo
- **Coach:** classifies each move (good, inaccuracy, mistake, blunder), shows hints and an evaluation bar, and explains moves with positional rules (development, center, castling, threats, defense, open files, passed pawns)
- **Openings:** recognizes the opening by name, translated to Spanish, and marks book moves
- **Puzzles:** 5,578 puzzles from the Lichess database, with a personal rating, themes, a gallery with filters, and practice mode that does not affect the rating
- **Lessons:** 11 interactive lessons with exercises on fundamentals, tactics, openings and endgames
- **Games:** save games and review them move by move with analysis
- Custom boards, sounds and a player profile

## Tech stack
Go · [Wails](https://wails.io) (Go backend + web frontend in one desktop app) · React · SQLite · Stockfish over the UCI protocol

## Project structure
```
app.go, *.go          Wails bindings exposed to the frontend
functions/
  bot/                Stockfish process and UCI communication
  coach/              move classification and explanations
  analisis/           game analysis
  gameplay/           game rules and state
  openings/           opening recognition (data from Lichess)
  puzzles/            puzzle selection and rating
  lessons/            lessons and exercises
  storage/            SQLite persistence
frontend/src/         React views: play, review, puzzles, lessons, boards, settings
tools/                scripts that generate the openings and puzzles data
```

## Running locally
1. Install Go, Node.js and the [Wails CLI](https://wails.io/docs/gettingstarted/installation).
2. Download [Stockfish](https://stockfishchess.org/download/) and put the executable in an `engine/` folder at the project root (or set `TEACHESS_STOCKFISH` to its path). The engine is not included in this repository.
3. Run:
```bash
wails dev      # development with hot reload
wails build    # production build
```

## Data and credits
- Puzzles and opening names come from the [Lichess open database](https://database.lichess.org/) (CC0).
- [Stockfish](https://stockfishchess.org/) is a separate GPL-licensed program; Teachess talks to it through UCI and does not bundle it.

The original plan and requirements (Spanish) are in [docs/REQUISITOS.md](docs/REQUISITOS.md).
