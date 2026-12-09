package store

import (
	"context"
	"errors"

	"github.com/RubFV/kairo/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrLevelNotFound = errors.New("nivel no encontrado")

const (
	LevelStatusPending   = "pending"
	LevelStatusCompleted = "completed"
)

type LevelStore struct {
	db *pgxpool.Pool
}

func NewLevelStore(db *pgxpool.Pool) *LevelStore {
	return &LevelStore{db: db}
}

// ListForUser devuelve los 6 niveles ordenados por unidad y número junto con el progreso del estudiante.
func (s *LevelStore) ListForUser(ctx context.Context, userID int64) ([]models.LevelWithProgress, error) {
	query := `
		SELECT
			l.id,
			l.unit_number,
			l.level_number,
			l.slug,
			l.title,
			COALESCE(ulp.status, 'pending') AS status,
			COALESCE(ulp.correct_count, 0) AS correct_count,
			COALESCE(ulp.wrong_count, 0) AS wrong_count,
			COALESCE(ulp.score, 0) AS score,
			ulp.completed_at
		FROM levels l
		LEFT JOIN user_level_progress ulp
			ON ulp.level_id = l.id AND ulp.user_id = $1
		ORDER BY l.unit_number ASC, l.level_number ASC
	`

	rows, err := s.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.LevelWithProgress
	for rows.Next() {
		var item models.LevelWithProgress
		if err := rows.Scan(
			&item.ID,
			&item.UnitNumber,
			&item.LevelNumber,
			&item.Slug,
			&item.Title,
			&item.Status,
			&item.CorrectCount,
			&item.WrongCount,
			&item.Score,
			&item.CompletedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}

	return result, rows.Err()
}

func (s *LevelStore) GetBySlug(ctx context.Context, slug string) (*models.Level, error) {
	query := `
		SELECT id, unit_number, level_number, slug, title
		FROM levels
		WHERE slug = $1
	`

	var l models.Level
	err := s.db.QueryRow(ctx, query, slug).Scan(
		&l.ID,
		&l.UnitNumber,
		&l.LevelNumber,
		&l.Slug,
		&l.Title,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLevelNotFound
		}
		return nil, err
	}

	return &l, nil
}

func (s *LevelStore) GetProgress(ctx context.Context, userID int64, levelID int16) (*models.LevelProgress, error) {
	query := `
		SELECT status, correct_count, wrong_count, score, completed_at
		FROM user_level_progress
		WHERE user_id = $1 AND level_id = $2
	`

	var p models.LevelProgress
	err := s.db.QueryRow(ctx, query, userID, levelID).Scan(
		&p.Status,
		&p.CorrectCount,
		&p.WrongCount,
		&p.Score,
		&p.CompletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &models.LevelProgress{Status: LevelStatusPending}, nil
		}
		return nil, err
	}

	return &p, nil
}

// SaveProgress guarda o actualiza el resumen de aciertos, errores y puntuación de un nivel.
func (s *LevelStore) SaveProgress(ctx context.Context, userID int64, levelID int16, p models.LevelProgress) error {
	query := `
		INSERT INTO user_level_progress (user_id, level_id, status, correct_count, wrong_count, score, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, CASE WHEN $3::varchar(20) = 'completed' THEN NOW() ELSE NULL END)
		ON CONFLICT ON CONSTRAINT pk_user_level_progress
		DO UPDATE SET
			status = EXCLUDED.status,
			correct_count = EXCLUDED.correct_count,
			wrong_count = EXCLUDED.wrong_count,
			score = EXCLUDED.score,
			completed_at = CASE
				WHEN EXCLUDED.status = 'completed' THEN COALESCE(user_level_progress.completed_at, NOW())
				ELSE NULL
			END
	`

	_, err := s.db.Exec(
		ctx, query,
		userID,
		levelID,
		p.Status,
		p.CorrectCount,
		p.WrongCount,
		p.Score,
	)
	return err
}
