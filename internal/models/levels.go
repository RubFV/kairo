package models

import "time"

type Level struct {
	ID          int16
	UnitNumber  int16
	LevelNumber int16
	Slug        string
	Title       string
}

type LevelProgress struct {
	Status       string
	CorrectCount int16
	WrongCount   int16
	Score        int
	CompletedAt  *time.Time
}

type LevelWithProgress struct {
	Level
	LevelProgress
}
