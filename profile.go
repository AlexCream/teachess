package main

import (
	"errors"

	"teachess/functions/puzzles"
	"teachess/functions/storage"
)

// ProfileStats son las métricas del perfil que viven en la base de datos.
// El progreso de las lecciones lo añade el frontend (está en localStorage).
type ProfileStats struct {
	Games      storage.GameStats   `json:"games"`
	Puzzles    storage.PuzzleStats `json:"puzzles"`
	ActiveDays []string            `json:"activeDays"`
}

// GetProfileStats reúne las estadísticas para el perfil.
func (a *App) GetProfileStats() (ProfileStats, error) {
	if a.db == nil {
		return ProfileStats{}, errors.New("no hay base de datos")
	}
	var p ProfileStats
	var err error
	if p.Games, err = storage.GetGameStats(a.db); err != nil {
		return p, err
	}
	if p.Puzzles, err = storage.GetPuzzleStats(a.db, puzzles.StartRating); err != nil {
		return p, err
	}
	p.ActiveDays, err = storage.ActiveDays(a.db, 400)
	return p, err
}
