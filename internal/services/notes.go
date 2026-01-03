package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/keep-notes/internal/models"
)

var (
	ErrNoteNotFound = errors.New("note not found")
	ErrUnauthorized = errors.New("unauthorized")
)

type NoteService struct {
	db *pgxpool.Pool
}

func NewNoteService(db *pgxpool.Pool) *NoteService {
	return &NoteService{db: db}
}

type CreateNoteInput struct {
	Title          string                 `json:"title"`
	Content        string                 `json:"content"`
	Color          string                 `json:"color"`
	IsPinned       bool                   `json:"is_pinned"`
	IsChecklist    bool                   `json:"is_checklist"`
	ChecklistItems []models.ChecklistItem `json:"checklist_items"`
	LabelIDs       []uuid.UUID            `json:"label_ids"`
	ClientID       string                 `json:"client_id"`
}

type UpdateNoteInput struct {
	Title          *string                `json:"title"`
	Content        *string                `json:"content"`
	Color          *string                `json:"color"`
	IsPinned       *bool                  `json:"is_pinned"`
	IsArchived     *bool                  `json:"is_archived"`
	IsTrashed      *bool                  `json:"is_trashed"`
	IsChecklist    *bool                  `json:"is_checklist"`
	ChecklistItems []models.ChecklistItem `json:"checklist_items"`
	LabelIDs       []uuid.UUID            `json:"label_ids"`
	Position       *int                   `json:"position"`
}

func (s *NoteService) Create(ctx context.Context, userID uuid.UUID, input CreateNoteInput) (*models.Note, error) {
	checklistJSON, err := json.Marshal(input.ChecklistItems)
	if err != nil {
		return nil, err
	}

	if input.Color == "" {
		input.Color = "default"
	}

	var note models.Note
	err = s.db.QueryRow(ctx,
		`INSERT INTO notes (user_id, title, content, color, is_pinned, is_checklist, checklist_items, client_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, user_id, title, content, color, is_pinned, is_archived, is_trashed, 
		           trashed_at, is_checklist, checklist_items, position, created_at, updated_at, version, client_id`,
		userID, input.Title, input.Content, input.Color, input.IsPinned, input.IsChecklist, checklistJSON, input.ClientID,
	).Scan(
		&note.ID, &note.UserID, &note.Title, &note.Content, &note.Color, &note.IsPinned,
		&note.IsArchived, &note.IsTrashed, &note.TrashedAt, &note.IsChecklist, &checklistJSON,
		&note.Position, &note.CreatedAt, &note.UpdatedAt, &note.Version, &note.ClientID,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(checklistJSON, &note.ChecklistItems); err != nil {
		note.ChecklistItems = []models.ChecklistItem{}
	}

	// Add labels
	if len(input.LabelIDs) > 0 {
		for _, labelID := range input.LabelIDs {
			_, err = s.db.Exec(ctx, "INSERT INTO note_labels (note_id, label_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", note.ID, labelID)
			if err != nil {
				return nil, err
			}
		}
		note.Labels, _ = s.getNoteLabels(ctx, note.ID)
	}

	return &note, nil
}

func (s *NoteService) GetByID(ctx context.Context, userID, noteID uuid.UUID) (*models.Note, error) {
	var note models.Note
	var checklistJSON []byte

	err := s.db.QueryRow(ctx,
		`SELECT id, user_id, title, content, color, is_pinned, is_archived, is_trashed, 
		        trashed_at, is_checklist, checklist_items, position, created_at, updated_at, version, client_id
		 FROM notes WHERE id = $1 AND user_id = $2`,
		noteID, userID,
	).Scan(
		&note.ID, &note.UserID, &note.Title, &note.Content, &note.Color, &note.IsPinned,
		&note.IsArchived, &note.IsTrashed, &note.TrashedAt, &note.IsChecklist, &checklistJSON,
		&note.Position, &note.CreatedAt, &note.UpdatedAt, &note.Version, &note.ClientID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNoteNotFound
		}
		return nil, err
	}

	if err := json.Unmarshal(checklistJSON, &note.ChecklistItems); err != nil {
		note.ChecklistItems = []models.ChecklistItem{}
	}

	note.Labels, _ = s.getNoteLabels(ctx, note.ID)

	return &note, nil
}

func (s *NoteService) List(ctx context.Context, userID uuid.UUID, archived, trashed bool, labelID *uuid.UUID) ([]models.Note, error) {
	var query string
	var args []any

	if labelID != nil {
		query = `SELECT n.id, n.user_id, n.title, n.content, n.color, n.is_pinned, n.is_archived, 
		                n.is_trashed, n.trashed_at, n.is_checklist, n.checklist_items, n.position, 
		                n.created_at, n.updated_at, n.version, n.client_id
		         FROM notes n
		         INNER JOIN note_labels nl ON n.id = nl.note_id
		         WHERE n.user_id = $1 AND n.is_archived = $2 AND n.is_trashed = $3 AND nl.label_id = $4
		         ORDER BY n.is_pinned DESC, n.position ASC, n.updated_at DESC`
		args = []any{userID, archived, trashed, *labelID}
	} else {
		query = `SELECT id, user_id, title, content, color, is_pinned, is_archived, is_trashed, 
		                trashed_at, is_checklist, checklist_items, position, created_at, updated_at, version, client_id
		         FROM notes
		         WHERE user_id = $1 AND is_archived = $2 AND is_trashed = $3
		         ORDER BY is_pinned DESC, position ASC, updated_at DESC`
		args = []any{userID, archived, trashed}
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []models.Note
	for rows.Next() {
		var note models.Note
		var checklistJSON []byte

		err := rows.Scan(
			&note.ID, &note.UserID, &note.Title, &note.Content, &note.Color, &note.IsPinned,
			&note.IsArchived, &note.IsTrashed, &note.TrashedAt, &note.IsChecklist, &checklistJSON,
			&note.Position, &note.CreatedAt, &note.UpdatedAt, &note.Version, &note.ClientID,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(checklistJSON, &note.ChecklistItems); err != nil {
			note.ChecklistItems = []models.ChecklistItem{}
		}

		note.Labels, _ = s.getNoteLabels(ctx, note.ID)
		notes = append(notes, note)
	}

	return notes, nil
}

func (s *NoteService) Update(ctx context.Context, userID, noteID uuid.UUID, input UpdateNoteInput) (*models.Note, error) {
	// First check if note exists and belongs to user
	_, err := s.GetByID(ctx, userID, noteID)
	if err != nil {
		return nil, err
	}

	// Build update query dynamically
	query := "UPDATE notes SET version = version + 1"
	args := []any{}
	argNum := 1

	if input.Title != nil {
		query += fmt.Sprintf(", title = $%d", argNum)
		args = append(args, *input.Title)
		argNum++
	}
	if input.Content != nil {
		query += fmt.Sprintf(", content = $%d", argNum)
		args = append(args, *input.Content)
		argNum++
	}
	if input.Color != nil {
		query += fmt.Sprintf(", color = $%d", argNum)
		args = append(args, *input.Color)
		argNum++
	}
	if input.IsPinned != nil {
		query += fmt.Sprintf(", is_pinned = $%d", argNum)
		args = append(args, *input.IsPinned)
		argNum++
	}
	if input.IsArchived != nil {
		query += fmt.Sprintf(", is_archived = $%d", argNum)
		args = append(args, *input.IsArchived)
		argNum++
	}
	if input.IsTrashed != nil {
		query += fmt.Sprintf(", is_trashed = $%d", argNum)
		args = append(args, *input.IsTrashed)
		argNum++
		if *input.IsTrashed {
			query += fmt.Sprintf(", trashed_at = $%d", argNum)
			args = append(args, time.Now())
			argNum++
		} else {
			query += ", trashed_at = NULL"
		}
	}
	if input.IsChecklist != nil {
		query += fmt.Sprintf(", is_checklist = $%d", argNum)
		args = append(args, *input.IsChecklist)
		argNum++
	}
	if input.ChecklistItems != nil {
		checklistJSON, err := json.Marshal(input.ChecklistItems)
		if err != nil {
			return nil, err
		}
		query += fmt.Sprintf(", checklist_items = $%d", argNum)
		args = append(args, checklistJSON)
		argNum++
	}
	if input.Position != nil {
		query += fmt.Sprintf(", position = $%d", argNum)
		args = append(args, *input.Position)
		argNum++
	}

	// Add WHERE clause
	query += fmt.Sprintf(" WHERE id = $%d AND user_id = $%d", argNum, argNum+1)
	args = append(args, noteID, userID)

	_, err = s.db.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	// Update labels if provided
	if input.LabelIDs != nil {
		// Remove existing labels
		_, err = s.db.Exec(ctx, "DELETE FROM note_labels WHERE note_id = $1", noteID)
		if err != nil {
			return nil, err
		}

		// Add new labels
		for _, labelID := range input.LabelIDs {
			_, err = s.db.Exec(ctx, "INSERT INTO note_labels (note_id, label_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", noteID, labelID)
			if err != nil {
				return nil, err
			}
		}
	}

	// Fetch and return updated note
	return s.GetByID(ctx, userID, noteID)
}

func (s *NoteService) Delete(ctx context.Context, userID, noteID uuid.UUID) error {
	result, err := s.db.Exec(ctx, "DELETE FROM notes WHERE id = $1 AND user_id = $2", noteID, userID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrNoteNotFound
	}

	return nil
}

func (s *NoteService) EmptyTrash(ctx context.Context, userID uuid.UUID) error {
	_, err := s.db.Exec(ctx, "DELETE FROM notes WHERE user_id = $1 AND is_trashed = TRUE", userID)
	return err
}

func (s *NoteService) Search(ctx context.Context, userID uuid.UUID, query string) ([]models.Note, error) {
	searchQuery := "%" + query + "%"

	rows, err := s.db.Query(ctx,
		`SELECT id, user_id, title, content, color, is_pinned, is_archived, is_trashed, 
		        trashed_at, is_checklist, checklist_items, position, created_at, updated_at, version, client_id
		 FROM notes
		 WHERE user_id = $1 AND is_trashed = FALSE 
		       AND (title ILIKE $2 OR content ILIKE $2)
		 ORDER BY updated_at DESC
		 LIMIT 50`,
		userID, searchQuery,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []models.Note
	for rows.Next() {
		var note models.Note
		var checklistJSON []byte

		err := rows.Scan(
			&note.ID, &note.UserID, &note.Title, &note.Content, &note.Color, &note.IsPinned,
			&note.IsArchived, &note.IsTrashed, &note.TrashedAt, &note.IsChecklist, &checklistJSON,
			&note.Position, &note.CreatedAt, &note.UpdatedAt, &note.Version, &note.ClientID,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(checklistJSON, &note.ChecklistItems); err != nil {
			note.ChecklistItems = []models.ChecklistItem{}
		}

		note.Labels, _ = s.getNoteLabels(ctx, note.ID)
		notes = append(notes, note)
	}

	return notes, nil
}

func (s *NoteService) getNoteLabels(ctx context.Context, noteID uuid.UUID) ([]models.Label, error) {
	rows, err := s.db.Query(ctx,
		`SELECT l.id, l.user_id, l.name, l.created_at, l.updated_at
		 FROM labels l
		 INNER JOIN note_labels nl ON l.id = nl.label_id
		 WHERE nl.note_id = $1`,
		noteID,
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
