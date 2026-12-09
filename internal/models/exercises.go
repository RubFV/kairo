package models

import "time"

type Exercise struct {
	ID            int64
	LevelID       int16
	OrderIndex    int16
	Slug          string
	ExerciseType  string
	CorrectAnswer string
	ExpectedUnit  string
	Tolerance     float64
	Hint          string
	Procedure     string
	PointsReward  int
}

type ExerciseAttempt struct {
	ID              int64
	UserID          int64
	ExerciseID      int64
	SubmittedAnswer string
	SubmittedUnit   string
	IsCorrect       bool
	PointsEarned    int
	AttemptedAt     time.Time
}

type LevelSummary struct {
	TotalExercises int16
	CorrectCount   int16
	WrongCount     int16
	Score          int
	IsCompleted    bool
}
