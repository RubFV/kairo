package store

import (
	"context"
	"errors"

	"github.com/RubFV/kairo/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrExerciseNotFound = errors.New("ejercicio no encontrado")

const (
	ExerciseTypeMultipleChoice = "multiple_choice"
	ExerciseTypeNumeric        = "numeric"
)

type ExerciseStore struct {
	db *pgxpool.Pool
}

func NewExerciseStore(db *pgxpool.Pool) *ExerciseStore {
	return &ExerciseStore{db: db}
}

func (s *ExerciseStore) GetBySlug(ctx context.Context, slug string) (*models.Exercise, error) {
	query := `
		SELECT
			id, level_id, order_index, slug, exercise_type,
			correct_answer, expected_unit, tolerance, hint, procedure, points_reward
		FROM exercises
		WHERE slug = $1
	`

	var e models.Exercise
	err := s.db.QueryRow(ctx, query, slug).Scan(
		&e.ID,
		&e.LevelID,
		&e.OrderIndex,
		&e.Slug,
		&e.ExerciseType,
		&e.CorrectAnswer,
		&e.ExpectedUnit,
		&e.Tolerance,
		&e.Hint,
		&e.Procedure,
		&e.PointsReward,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrExerciseNotFound
		}
		return nil, err
	}

	return &e, nil
}

// HasSolved verifica si el usuario ya respondió correctamente este ejercicio antes (evita duplicar XP).
func (s *ExerciseStore) HasSolved(ctx context.Context, userID, exerciseID int64) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM user_exercise_attempts
			WHERE user_id = $1 AND exercise_id = $2 AND is_correct = TRUE
		)
	`

	var solved bool
	err := s.db.QueryRow(ctx, query, userID, exerciseID).Scan(&solved)
	return solved, err
}

func (s *ExerciseStore) RecordAttempt(ctx context.Context, attempt *models.ExerciseAttempt) error {
	query := `
		INSERT INTO user_exercise_attempts (
			user_id, exercise_id, submitted_answer, submitted_unit, is_correct, points_earned
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, attempted_at
	`

	return s.db.QueryRow(
		ctx, query,
		attempt.UserID,
		attempt.ExerciseID,
		attempt.SubmittedAnswer,
		attempt.SubmittedUnit,
		attempt.IsCorrect,
		attempt.PointsEarned,
	).Scan(&attempt.ID, &attempt.AttemptedAt)
}

// GetLevelSummary calcula aciertos únicos, errores totales y puntuación acumulada del usuario en un nivel.
func (s *ExerciseStore) GetLevelSummary(ctx context.Context, userID int64, levelID int16) (*models.LevelSummary, error) {
	query := `
		SELECT
			(SELECT COUNT(*) FROM exercises WHERE level_id = $2) AS total_exercises,
			COUNT(DISTINCT CASE WHEN uea.is_correct THEN uea.exercise_id END) AS correct_count,
			COUNT(CASE WHEN NOT uea.is_correct THEN 1 END) AS wrong_count,
			COALESCE(SUM(uea.points_earned), 0) AS score
		FROM exercises e
		LEFT JOIN user_exercise_attempts uea
			ON uea.exercise_id = e.id AND uea.user_id = $1
		WHERE e.level_id = $2
	`

	var sum models.LevelSummary
	err := s.db.QueryRow(ctx, query, userID, levelID).Scan(
		&sum.TotalExercises,
		&sum.CorrectCount,
		&sum.WrongCount,
		&sum.Score,
	)
	if err != nil {
		return nil, err
	}

	sum.IsCompleted = sum.TotalExercises > 0 && sum.CorrectCount >= sum.TotalExercises
	return &sum, nil
}
