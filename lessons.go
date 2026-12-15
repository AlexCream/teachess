package main

import "teachess/functions/lessons"

// GetLessons devuelve las lecciones de teoría.
func (a *App) GetLessons() ([]lessons.Lesson, error) { return lessons.All() }

// LessonBoard describe una posición de una lección (jugadas legales, mate…).
func (a *App) LessonBoard(fen string) (lessons.Board, error) { return lessons.Describe(fen) }

// LessonPlay aplica una jugada a una posición de una lección.
func (a *App) LessonPlay(fen, uci string) (lessons.Board, error) { return lessons.Play(fen, uci) }
