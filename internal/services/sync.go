package services

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/keep-notes/internal/models"
)

type SyncService struct {
	db *pgxpool.Pool
}

func NewSyncService(db *pgxpool.Pool) *SyncService {
	return &SyncService{db: db}
}

func (s *SyncService) Sync(ctx context.Context, userID uuid.UUID, req models.SyncRequest) (*models.SyncResponse, error) {
	response := &models.SyncResponse{
		ServerChanges: []models.Note{},
		Conflicts:     []models.Conflict{},
		SyncedAt:      time.Now(),
	}

	// Process client changes
	for _, change := range req.Changes {
		switch change.Action {
		case "create":
			err := s.handleCreate(ctx, userID, change, req.ClientID, response)
			if err != nil {
				return nil, err
			}
		case "update":
			err := s.handleUpdate(ctx, userID, change, req.ClientID, response)
			if err != nil {
				return nil, err
			}
		case "delete":
			err := s.handleDelete(ctx, userID, change, req.ClientID)
			if err != nil {
				return nil, err
			}
		}
	}

	// Get all server changes since last sync
	serverChanges, err := s.getChangesSince(ctx, userID, req.LastSync, req.ClientID)
	if err != nil {
		return nil, err
	}
	response.ServerChanges = serverChanges

	return response, nil
}

func (s *SyncService) handleCreate(ctx context.Context, userID uuid.UUID, change models.NoteChange, clientID string, response *models.SyncResponse) error {
	// Check if note with this ID already exists (in case of duplicate create)
	var exists bool
	err := s.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM notes WHERE id = $1 AND user_id = $2)", change.ID, userID).Scan(&exists)
	if err != nil {
		return err
	}

	if exists {
		// Note already exists, might be a conflict
		return nil
	}

	checklistJSON, _ := json.Marshal(change.ChecklistItems)
	if len(change.ChecklistItems) == 0 {
		checklistJSON = []byte("[]")
	}

	color := change.Color
	if color == "" {
		color = "default"
	}

	isPinned := false
	if change.IsPinned != nil {
		isPinned = *change.IsPinned
	}
	isChecklist := false
	if change.IsChecklist != nil {
		isChecklist = *change.IsChecklist
	}

	_, err = s.db.Exec(ctx,
		`INSERT INTO notes (id, user_id, title, content, color, is_pinned, is_checklist, checklist_items, client_id, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10)`,
		change.ID, userID, change.Title, change.Content, color, isPinned, isChecklist, checklistJSON, clientID, change.UpdatedAt,
	)
	if err != nil {
		return err
	}

	// Log the sync
	s.logSync(ctx, userID, change.ID, "create", nil, clientID)

	return nil
}

func (s *SyncService) handleUpdate(ctx context.Context, userID uuid.UUID, change models.NoteChange, clientID string, response *models.SyncResponse) error {
	// Get current server version
	var serverVersion int
	var serverUpdatedAt time.Time
	err := s.db.QueryRow(ctx,
		"SELECT version, updated_at FROM notes WHERE id = $1 AND user_id = $2",
		change.ID, userID,
	).Scan(&serverVersion, &serverUpdatedAt)
	if err != nil {
		// Note doesn't exist, skip
		return nil
	}

	// Check for conflict (server version is higher than client's base version)
	if serverVersion > change.Version {
		// Conflict detected - server has a newer version
		// Return the server's version as a conflict
		var note models.Note
		var checklistJSON []byte
		err := s.db.QueryRow(ctx,
			`SELECT id, user_id, title, content, color, is_pinned, is_archived, is_trashed, 
			        trashed_at, is_checklist, checklist_items, position, created_at, updated_at, version, client_id
			 FROM notes WHERE id = $1 AND user_id = $2`,
			change.ID, userID,
		).Scan(
			&note.ID, &note.UserID, &note.Title, &note.Content, &note.Color, &note.IsPinned,
			&note.IsArchived, &note.IsTrashed, &note.TrashedAt, &note.IsChecklist, &checklistJSON,
			&note.Position, &note.CreatedAt, &note.UpdatedAt, &note.Version, &note.ClientID,
		)
		if err != nil {
			return err
		}

		json.Unmarshal(checklistJSON, &note.ChecklistItems)

		response.Conflicts = append(response.Conflicts, models.Conflict{
			NoteID:        change.ID,
			ClientVersion: change.Version,
			ServerVersion: serverVersion,
			ServerNote:    note,
		})
		return nil
	}

	// Apply the update
	checklistJSON, _ := json.Marshal(change.ChecklistItems)

	_, err = s.db.Exec(ctx,
		`UPDATE notes SET 
			title = COALESCE($1, title),
			content = COALESCE($2, content),
			color = COALESCE($3, color),
			is_pinned = COALESCE($4, is_pinned),
			is_archived = COALESCE($5, is_archived),
			is_trashed = COALESCE($6, is_trashed),
			is_checklist = COALESCE($7, is_checklist),
			checklist_items = COALESCE($8, checklist_items),
			position = COALESCE($9, position),
			version = version + 1,
			client_id = $10
		 WHERE id = $11 AND user_id = $12`,
		nullString(change.Title), nullString(change.Content), nullString(change.Color),
		change.IsPinned, change.IsArchived, change.IsTrashed,
		change.IsChecklist, checklistJSON, change.Position,
		clientID, change.ID, userID,
	)
	if err != nil {
		return err
	}

	// Update labels if provided
	if len(change.LabelIDs) > 0 {
		s.db.Exec(ctx, "DELETE FROM note_labels WHERE note_id = $1", change.ID)
		for _, labelID := range change.LabelIDs {
			s.db.Exec(ctx, "INSERT INTO note_labels (note_id, label_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", change.ID, labelID)
		}
	}

	// Log the sync
	changes := map[string]any{"version": change.Version}
	s.logSync(ctx, userID, change.ID, "update", changes, clientID)

	return nil
}

func (s *SyncService) handleDelete(ctx context.Context, userID uuid.UUID, change models.NoteChange, clientID string) error {
	_, err := s.db.Exec(ctx, "DELETE FROM notes WHERE id = $1 AND user_id = $2", change.ID, userID)
	if err != nil {
		return err
	}

	// We can't log to sync_log because the note is deleted (foreign key)
	// The deletion will be detected by absence during next sync

	return nil
}

func (s *SyncService) getChangesSince(ctx context.Context, userID uuid.UUID, since time.Time, excludeClientID string) ([]models.Note, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, user_id, title, content, color, is_pinned, is_archived, is_trashed, 
		        trashed_at, is_checklist, checklist_items, position, created_at, updated_at, version, client_id
		 FROM notes
		 WHERE user_id = $1 AND updated_at > $2 AND (client_id != $3 OR client_id IS NULL)
		 ORDER BY updated_at ASC`,
		userID, since, excludeClientID,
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

		notes = append(notes, note)
	}

	return notes, nil
}

func (s *SyncService) logSync(ctx context.Context, userID, noteID uuid.UUID, action string, changes map[string]any, clientID string) {
	changesJSON, _ := json.Marshal(changes)
	s.db.Exec(ctx,
		"INSERT INTO sync_log (user_id, note_id, action, changes, client_id) VALUES ($1, $2, $3, $4, $5)",
		userID, noteID, action, changesJSON, clientID,
	)
}

func nullString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// GetDeletedNoteIDs returns IDs of notes that were deleted since the given time
// This is used to inform clients about deletions
func (s *SyncService) GetDeletedNoteIDs(ctx context.Context, userID uuid.UUID, since time.Time) ([]uuid.UUID, error) {
	rows, err := s.db.Query(ctx,
		`SELECT DISTINCT note_id FROM sync_log 
		 WHERE user_id = $1 AND action = 'delete' AND synced_at > $2`,
		userID, since,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	return ids, nil
}

