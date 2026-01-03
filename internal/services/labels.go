package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/keep-notes/internal/models"
)

var (
	ErrLabelNotFound = errors.New("label not found")
	ErrLabelExists   = errors.New("label already exists")
)

type LabelService struct {
	db *pgxpool.Pool
}

func NewLabelService(db *pgxpool.Pool) *LabelService {
	return &LabelService{db: db}
}

type CreateLabelInput struct {
	Name string `json:"name"`
}

type UpdateLabelInput struct {
	Name string `json:"name"`
}

func (s *LabelService) Create(ctx context.Context, userID uuid.UUID, input CreateLabelInput) (*models.Label, error) {
	var label models.Label

	err := s.db.QueryRow(ctx,
		`INSERT INTO labels (user_id, name) VALUES ($1, $2)
		 RETURNING id, user_id, name, created_at, updated_at`,
		userID, input.Name,
	).Scan(&label.ID, &label.UserID, &label.Name, &label.CreatedAt, &label.UpdatedAt)
	if err != nil {
		// Check for unique constraint violation
		if err.Error() == "ERROR: duplicate key value violates unique constraint \"labels_user_id_name_key\" (SQLSTATE 23505)" {
			return nil, ErrLabelExists
		}
		return nil, err
	}

	return &label, nil
}

func (s *LabelService) GetByID(ctx context.Context, userID, labelID uuid.UUID) (*models.Label, error) {
	var label models.Label

	err := s.db.QueryRow(ctx,
		`SELECT id, user_id, name, created_at, updated_at
		 FROM labels WHERE id = $1 AND user_id = $2`,
		labelID, userID,
	).Scan(&label.ID, &label.UserID, &label.Name, &label.CreatedAt, &label.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLabelNotFound
		}
		return nil, err
	}

	return &label, nil
}

func (s *LabelService) List(ctx context.Context, userID uuid.UUID) ([]models.Label, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, user_id, name, created_at, updated_at
		 FROM labels WHERE user_id = $1
		 ORDER BY name ASC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var labels []models.Label
	for rows.Next() {
		var label models.Label
		if err := rows.Scan(&label.ID, &label.UserID, &label.Name, &label.CreatedAt, &label.UpdatedAt); err != nil {
			return nil, err
		}
		labels = append(labels, label)
	}

	return labels, nil
}

func (s *LabelService) Update(ctx context.Context, userID, labelID uuid.UUID, input UpdateLabelInput) (*models.Label, error) {
	var label models.Label

	err := s.db.QueryRow(ctx,
		`UPDATE labels SET name = $1 WHERE id = $2 AND user_id = $3
		 RETURNING id, user_id, name, created_at, updated_at`,
		input.Name, labelID, userID,
	).Scan(&label.ID, &label.UserID, &label.Name, &label.CreatedAt, &label.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLabelNotFound
		}
		return nil, err
	}

	return &label, nil
}

func (s *LabelService) Delete(ctx context.Context, userID, labelID uuid.UUID) error {
	result, err := s.db.Exec(ctx, "DELETE FROM labels WHERE id = $1 AND user_id = $2", labelID, userID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrLabelNotFound
	}

	return nil
}

func (s *LabelService) GetOrCreate(ctx context.Context, userID uuid.UUID, name string) (*models.Label, error) {
	// Try to find existing label
	var label models.Label
	err := s.db.QueryRow(ctx,
		`SELECT id, user_id, name, created_at, updated_at
		 FROM labels WHERE user_id = $1 AND name = $2`,
		userID, name,
	).Scan(&label.ID, &label.UserID, &label.Name, &label.CreatedAt, &label.UpdatedAt)
	if err == nil {
		return &label, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	// Create new label
	return s.Create(ctx, userID, CreateLabelInput{Name: name})
}

