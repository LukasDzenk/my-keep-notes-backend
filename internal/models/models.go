package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Session struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type PasswordResetToken struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Used      bool      `json:"used"`
	CreatedAt time.Time `json:"created_at"`
}

type Label struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ChecklistItem struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	IsChecked bool   `json:"isChecked"`
}

type Note struct {
	ID             uuid.UUID       `json:"id"`
	UserID         uuid.UUID       `json:"user_id"`
	Title          string          `json:"title"`
	Content        string          `json:"content"`
	Color          string          `json:"color"`
	IsPinned       bool            `json:"is_pinned"`
	IsArchived     bool            `json:"is_archived"`
	IsTrashed      bool            `json:"is_trashed"`
	TrashedAt      *time.Time      `json:"trashed_at,omitempty"`
	IsChecklist    bool            `json:"is_checklist"`
	ChecklistItems []ChecklistItem `json:"checklist_items"`
	Position       int             `json:"position"`
	Labels         []Label         `json:"labels,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	Version        int             `json:"version"`
	ClientID       string          `json:"client_id,omitempty"`
}

// For JSON serialization/deserialization of checklist items
func (n *Note) GetChecklistItemsJSON() ([]byte, error) {
	return json.Marshal(n.ChecklistItems)
}

func (n *Note) SetChecklistItemsFromJSON(data []byte) error {
	if len(data) == 0 {
		n.ChecklistItems = []ChecklistItem{}
		return nil
	}
	return json.Unmarshal(data, &n.ChecklistItems)
}

type SyncLog struct {
	ID       uuid.UUID      `json:"id"`
	UserID   uuid.UUID      `json:"user_id"`
	NoteID   uuid.UUID      `json:"note_id"`
	Action   string         `json:"action"`
	Changes  map[string]any `json:"changes,omitempty"`
	ClientID string         `json:"client_id"`
	SyncedAt time.Time      `json:"synced_at"`
}

// Sync-related types
type SyncRequest struct {
	ClientID  string           `json:"client_id"`
	LastSync  time.Time        `json:"last_sync"`
	Changes   []NoteChange     `json:"changes"`
}

type NoteChange struct {
	ID             uuid.UUID       `json:"id"`
	Action         string          `json:"action"` // create, update, delete
	Title          string          `json:"title,omitempty"`
	Content        string          `json:"content,omitempty"`
	Color          string          `json:"color,omitempty"`
	IsPinned       *bool           `json:"is_pinned,omitempty"`
	IsArchived     *bool           `json:"is_archived,omitempty"`
	IsTrashed      *bool           `json:"is_trashed,omitempty"`
	IsChecklist    *bool           `json:"is_checklist,omitempty"`
	ChecklistItems []ChecklistItem `json:"checklist_items,omitempty"`
	LabelIDs       []uuid.UUID     `json:"label_ids,omitempty"`
	Position       *int            `json:"position,omitempty"`
	Version        int             `json:"version"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type SyncResponse struct {
	ServerChanges []Note       `json:"server_changes"`
	Conflicts     []Conflict   `json:"conflicts"`
	SyncedAt      time.Time    `json:"synced_at"`
}

type Conflict struct {
	NoteID        uuid.UUID `json:"note_id"`
	ClientVersion int       `json:"client_version"`
	ServerVersion int       `json:"server_version"`
	ServerNote    Note      `json:"server_note"`
}

// Google Keep import types
type GoogleKeepExport struct {
	Notes []GoogleKeepNote `json:"notes"`
}

type GoogleKeepNote struct {
	Title          string                   `json:"title"`
	TextContent    string                   `json:"textContent"`
	IsArchived     bool                     `json:"isArchived"`
	IsPinned       bool                     `json:"isPinned"`
	IsTrashed      bool                     `json:"isTrashed"`
	Color          string                   `json:"color"`
	Labels         []GoogleKeepLabel        `json:"labels"`
	ListContent    []GoogleKeepListItem     `json:"listContent"`
	UserEditedTime string                   `json:"userEditedTimestampUsec"`
}

type GoogleKeepLabel struct {
	Name string `json:"name"`
}

type GoogleKeepListItem struct {
	Text      string `json:"text"`
	IsChecked bool   `json:"isChecked"`
}

