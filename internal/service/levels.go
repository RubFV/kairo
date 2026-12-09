package service

import (
	"context"

	"github.com/RubFV/kairo/internal/models"
	"github.com/RubFV/kairo/internal/store"
)

type LevelRepository interface {
	ListForUser(ctx context.Context, userID int64) ([]models.LevelWithProgress, error)
	GetBySlug(ctx context.Context, slug string) (*models.Level, error)
	GetProgress(ctx context.Context, userID int64, levelID int16) (*models.LevelProgress, error)
	SaveProgress(ctx context.Context, userID int64, levelID int16, p models.LevelProgress) error
}

type UnitGroup struct {
	UnitNumber int16
	Levels     []models.LevelWithProgress
}

type LevelService struct {
	repo LevelRepository
}

func NewLevelService(repo LevelRepository) *LevelService {
	return &LevelService{repo: repo}
}

// ListGroupedByUnit devuelve los niveles organizados en las 3 unidades para el menú principal.
func (s *LevelService) ListGroupedByUnit(ctx context.Context, userID int64) ([]UnitGroup, error) {
	levels, err := s.repo.ListForUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	var units []UnitGroup
	for _, lvl := range levels {
		if len(units) == 0 || units[len(units)-1].UnitNumber != lvl.UnitNumber {
			units = append(units, UnitGroup{UnitNumber: lvl.UnitNumber})
		}
		units[len(units)-1].Levels = append(units[len(units)-1].Levels, lvl)
	}

	return units, nil
}

// GetLevelWithProgress obtiene cualquier nivel (navegación libre) junto con el avance del usuario.
func (s *LevelService) GetLevelWithProgress(ctx context.Context, userID int64, slug string) (*models.LevelWithProgress, error) {
	level, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	progress, err := s.repo.GetProgress(ctx, userID, level.ID)
	if err != nil {
		return nil, err
	}

	return &models.LevelWithProgress{
		Level:         *level,
		LevelProgress: *progress,
	}, nil
}

func (s *LevelService) SaveLevelResults(ctx context.Context, userID int64, levelID int16, correct, wrong int16, score int, completed bool) error {
	status := store.LevelStatusPending
	if completed {
		status = store.LevelStatusCompleted
	}

	return s.repo.SaveProgress(ctx, userID, levelID, models.LevelProgress{
		Status:       status,
		CorrectCount: correct,
		WrongCount:   wrong,
		Score:        score,
	})
}
