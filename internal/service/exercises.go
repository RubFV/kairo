package service

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/RubFV/kairo/internal/models"
	"github.com/RubFV/kairo/internal/store"
)

type ExerciseRepository interface {
	GetBySlug(ctx context.Context, slug string) (*models.Exercise, error)
	HasSolved(ctx context.Context, userID, exerciseID int64) (bool, error)
	RecordAttempt(ctx context.Context, attempt *models.ExerciseAttempt) error
	GetLevelSummary(ctx context.Context, userID int64, levelID int16) (*models.LevelSummary, error)
}

type SubmitAnswerInput struct {
	UserID int64
	Slug   string
	Answer string
	Unit   string
}

type SubmissionResult struct {
	IsCorrect    bool
	UnitMismatch bool
	Hint         string
	Procedure    string
	PointsEarned int
	LevelSummary *models.LevelSummary
}

type ExerciseService struct {
	exercises ExerciseRepository
	levels    LevelRepository
	users     UserRepository
}

func NewExerciseService(ex ExerciseRepository, lvl LevelRepository, usr UserRepository) *ExerciseService {
	return &ExerciseService{
		exercises: ex,
		levels:    lvl,
		users:     usr,
	}
}

func (s *ExerciseService) SubmitAnswer(ctx context.Context, input SubmitAnswerInput) (*SubmissionResult, error) {
	ex, err := s.exercises.GetBySlug(ctx, input.Slug)
	if err != nil {
		return nil, err
	}

	isCorrect, unitMismatch := evaluateAnswer(ex, input.Answer, input.Unit)

	alreadySolved, err := s.exercises.HasSolved(ctx, input.UserID, ex.ID)
	if err != nil {
		return nil, err
	}

	pointsEarned := 0
	if isCorrect && !alreadySolved {
		pointsEarned = ex.PointsReward
	}

	attempt := &models.ExerciseAttempt{
		UserID:          input.UserID,
		ExerciseID:      ex.ID,
		SubmittedAnswer: strings.TrimSpace(input.Answer),
		SubmittedUnit:   strings.TrimSpace(input.Unit),
		IsCorrect:       isCorrect,
		PointsEarned:    pointsEarned,
	}

	if err := s.exercises.RecordAttempt(ctx, attempt); err != nil {
		return nil, err
	}

	if pointsEarned > 0 {
		if _, err := s.users.AddXP(ctx, input.UserID, pointsEarned); err != nil {
			return nil, err
		}
	}

	summary, err := s.exercises.GetLevelSummary(ctx, input.UserID, ex.LevelID)
	if err != nil {
		return nil, err
	}

	status := store.LevelStatusPending
	if summary.IsCompleted {
		status = store.LevelStatusCompleted
	}

	if err := s.levels.SaveProgress(ctx, input.UserID, ex.LevelID, models.LevelProgress{
		Status:       status,
		CorrectCount: summary.CorrectCount,
		WrongCount:   summary.WrongCount,
		Score:        summary.Score,
	}); err != nil {
		return nil, err
	}

	res := &SubmissionResult{
		IsCorrect:    isCorrect,
		UnitMismatch: unitMismatch,
		PointsEarned: pointsEarned,
		LevelSummary: summary,
	}

	if isCorrect {
		res.Procedure = ex.Procedure
	} else {
		res.Hint = ex.Hint
	}

	return res, nil
}

func (s *ExerciseService) GetLevelSummary(ctx context.Context, userID int64, levelID int16) (*models.LevelSummary, error) {
	return s.exercises.GetLevelSummary(ctx, userID, levelID)
}

func evaluateAnswer(ex *models.Exercise, rawAnswer, rawUnit string) (isCorrect bool, unitMismatch bool) {
	answer := strings.TrimSpace(rawAnswer)
	if answer == "" {
		return false, false
	}

	if ex.ExerciseType == store.ExerciseTypeMultipleChoice {
		return strings.EqualFold(answer, strings.TrimSpace(ex.CorrectAnswer)), false
	}

	// Validación numérica: aceptamos coma o punto decimal
	submittedVal, err := strconv.ParseFloat(strings.ReplaceAll(answer, ",", "."), 64)
	if err != nil {
		return false, false
	}

	expectedVal, err := strconv.ParseFloat(ex.CorrectAnswer, 64)
	if err != nil {
		return false, false
	}

	withinTolerance := math.Abs(submittedVal-expectedVal) <= ex.Tolerance

	if ex.ExpectedUnit != "" {
		if normalizeUnit(rawUnit) != normalizeUnit(ex.ExpectedUnit) {
			return false, withinTolerance // El número es correcto pero falló la unidad
		}
	}

	return withinTolerance, false
}

func normalizeUnit(u string) string {
	u = strings.ToLower(strings.TrimSpace(u))
	switch u {
	case "ω", "ohm", "ohms", "ohmios":
		return "ohm"
	case "v", "volt", "volts", "voltios":
		return "v"
	case "a", "amp", "amps", "amperes", "amperios":
		return "a"
	case "w", "watt", "watts", "vatios":
		return "w"
	default:
		return u
	}
}
