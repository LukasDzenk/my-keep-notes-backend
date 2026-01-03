package services

import (
	"archive/zip"
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/keep-notes/internal/models"
)

type ImportService struct {
	db *pgxpool.Pool
}

func NewImportService(db *pgxpool.Pool) *ImportService {
	return &ImportService{db: db}
}

type ImportResult struct {
	TotalNotes    int      `json:"total_notes"`
	ImportedNotes int      `json:"imported_notes"`
	SkippedNotes  int      `json:"skipped_notes"`
	Labels        []string `json:"labels"`
	Errors        []string `json:"errors"`
}

// ImportGoogleKeepZip imports notes from a Google Takeout Keep export (zip file)
func (s *ImportService) ImportGoogleKeepZip(ctx context.Context, userID uuid.UUID, zipReader *zip.Reader) (*ImportResult, error) {
	result := &ImportResult{
		Labels: []string{},
		Errors: []string{},
	}

	// Map to track labels
	labelCache := make(map[string]uuid.UUID)

	// Process each file in the zip
	for _, file := range zipReader.File {
		// Skip directories and non-JSON files
		if file.FileInfo().IsDir() || !strings.HasSuffix(file.Name, ".json") {
			continue
		}

		// Skip non-note files (like Labels.txt)
		if strings.Contains(file.Name, "Labels") {
			continue
		}

		result.TotalNotes++

		// Open and read the file
		rc, err := file.Open()
		if err != nil {
			result.Errors = append(result.Errors, "Failed to open: "+file.Name)
			result.SkippedNotes++
			continue
		}

		content, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			result.Errors = append(result.Errors, "Failed to read: "+file.Name)
			result.SkippedNotes++
			continue
		}

		// Parse the note
		var keepNote GoogleKeepNoteFile
		if err := json.Unmarshal(content, &keepNote); err != nil {
			result.Errors = append(result.Errors, "Failed to parse: "+file.Name)
			result.SkippedNotes++
			continue
		}

		// Import the note
		err = s.importNote(ctx, userID, keepNote, labelCache)
		if err != nil {
			result.Errors = append(result.Errors, "Failed to import: "+filepath.Base(file.Name)+": "+err.Error())
			result.SkippedNotes++
			continue
		}

		result.ImportedNotes++
	}

	// Collect label names
	for name := range labelCache {
		result.Labels = append(result.Labels, name)
	}

	return result, nil
}

// GoogleKeepNoteFile represents the structure of a Google Keep note JSON file
type GoogleKeepNoteFile struct {
	Title                   string                 `json:"title"`
	TextContent             string                 `json:"textContent"`
	ListContent             []GoogleKeepListItem   `json:"listContent"`
	Labels                  []GoogleKeepLabelRef   `json:"labels"`
	Color                   string                 `json:"color"`
	IsTrashed               bool                   `json:"isTrashed"`
	IsPinned                bool                   `json:"isPinned"`
	IsArchived              bool                   `json:"isArchived"`
	UserEditedTimestampUsec int64                  `json:"userEditedTimestampUsec"`
	CreatedTimestampUsec    int64                  `json:"createdTimestampUsec"`
	Annotations             []GoogleKeepAnnotation `json:"annotations"`
}

type GoogleKeepLabelRef struct {
	Name string `json:"name"`
}

type GoogleKeepListItem struct {
	Text      string `json:"text"`
	IsChecked bool   `json:"isChecked"`
}

type GoogleKeepAnnotation struct {
	Description string `json:"description"`
	Source      string `json:"source"`
	Title       string `json:"title"`
	URL         string `json:"url"`
}

func (s *ImportService) importNote(ctx context.Context, userID uuid.UUID, keepNote GoogleKeepNoteFile, labelCache map[string]uuid.UUID) error {
	// Convert color (Google uses different color names)
	color := convertGoogleColor(keepNote.Color)

	// Check if this is a checklist
	isChecklist := len(keepNote.ListContent) > 0
	var checklistItems []models.ChecklistItem
	content := keepNote.TextContent

	if isChecklist {
		for i, item := range keepNote.ListContent {
			checklistItems = append(checklistItems, models.ChecklistItem{
				ID:        strconv.Itoa(i),
				Text:      item.Text,
				IsChecked: item.IsChecked,
			})
		}
	}

	checklistJSON, err := json.Marshal(checklistItems)
	if err != nil {
		checklistJSON = []byte("[]")
	}

	// Parse timestamps
	var createdAt, updatedAt time.Time
	if keepNote.CreatedTimestampUsec > 0 {
		createdAt = time.UnixMicro(keepNote.CreatedTimestampUsec)
	} else {
		createdAt = time.Now()
	}
	if keepNote.UserEditedTimestampUsec > 0 {
		updatedAt = time.UnixMicro(keepNote.UserEditedTimestampUsec)
	} else {
		updatedAt = createdAt
	}

	// Insert the note
	var noteID uuid.UUID
	err = s.db.QueryRow(ctx,
		`INSERT INTO notes (user_id, title, content, color, is_pinned, is_archived, is_trashed, 
		                    is_checklist, checklist_items, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		 RETURNING id`,
		userID, keepNote.Title, content, color, keepNote.IsPinned, keepNote.IsArchived,
		keepNote.IsTrashed, isChecklist, checklistJSON, createdAt, updatedAt,
	).Scan(&noteID)
	if err != nil {
		return err
	}

	// Process labels
	for _, labelRef := range keepNote.Labels {
		labelID, ok := labelCache[labelRef.Name]
		if !ok {
			// Create or get the label
			var label models.Label
			err = s.db.QueryRow(ctx,
				`INSERT INTO labels (user_id, name) VALUES ($1, $2)
				 ON CONFLICT (user_id, name) DO UPDATE SET name = EXCLUDED.name
				 RETURNING id, user_id, name, created_at, updated_at`,
				userID, labelRef.Name,
			).Scan(&label.ID, &label.UserID, &label.Name, &label.CreatedAt, &label.UpdatedAt)
			if err != nil {
				continue
			}
			labelID = label.ID
			labelCache[labelRef.Name] = labelID
		}

		// Link note to label
		_, err = s.db.Exec(ctx,
			"INSERT INTO note_labels (note_id, label_id) VALUES ($1, $2) ON CONFLICT DO NOTHING",
			noteID, labelID,
		)
		if err != nil {
			continue
		}
	}

	return nil
}

// convertGoogleColor maps Google Keep colors to our color names
func convertGoogleColor(googleColor string) string {
	colorMap := map[string]string{
		"DEFAULT":    "default",
		"WHITE":      "default",
		"RED":        "red",
		"ORANGE":     "orange",
		"YELLOW":     "yellow",
		"GREEN":      "green",
		"TEAL":       "teal",
		"BLUE":       "blue",
		"DARK_BLUE":  "darkblue",
		"PURPLE":     "purple",
		"PINK":       "pink",
		"BROWN":      "brown",
		"GRAY":       "gray",
		"GREY":       "gray",
		"CERULEAN":   "blue",
	}

	if color, ok := colorMap[strings.ToUpper(googleColor)]; ok {
		return color
	}
	return "default"
}

