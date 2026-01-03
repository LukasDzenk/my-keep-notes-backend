package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/yourusername/keep-notes/internal/models"
	"github.com/yourusername/keep-notes/internal/services"
)

func (s *Server) handleListNotes(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	// Parse query params
	archived := r.URL.Query().Get("archived") == "true"
	trashed := r.URL.Query().Get("trashed") == "true"

	var labelID *uuid.UUID
	if labelIDStr := r.URL.Query().Get("label_id"); labelIDStr != "" {
		id, err := uuid.Parse(labelIDStr)
		if err == nil {
			labelID = &id
		}
	}

	notes, err := s.noteService.List(r.Context(), user.ID, archived, trashed, labelID)
	if err != nil {
		s.log.Error("list notes error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to list notes")
		return
	}

	if notes == nil {
		notes = []models.Note{}
	}

	writeJSON(w, http.StatusOK, notes)
}

func (s *Server) handleCreateNote(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	var input services.CreateNoteInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Get client ID from header
	input.ClientID = r.Header.Get("X-Client-ID")

	note, err := s.noteService.Create(r.Context(), user.ID, input)
	if err != nil {
		s.log.Error("create note error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create note")
		return
	}

	writeJSON(w, http.StatusCreated, note)
}

func (s *Server) handleGetNote(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	noteID, err := uuid.Parse(chi.URLParam(r, "noteID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid note ID")
		return
	}

	note, err := s.noteService.GetByID(r.Context(), user.ID, noteID)
	if err != nil {
		if errors.Is(err, services.ErrNoteNotFound) {
			writeError(w, http.StatusNotFound, "note not found")
			return
		}
		s.log.Error("get note error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to get note")
		return
	}

	writeJSON(w, http.StatusOK, note)
}

func (s *Server) handleUpdateNote(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	noteID, err := uuid.Parse(chi.URLParam(r, "noteID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid note ID")
		return
	}

	var input services.UpdateNoteInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	note, err := s.noteService.Update(r.Context(), user.ID, noteID, input)
	if err != nil {
		if errors.Is(err, services.ErrNoteNotFound) {
			writeError(w, http.StatusNotFound, "note not found")
			return
		}
		s.log.Error("update note error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to update note")
		return
	}

	writeJSON(w, http.StatusOK, note)
}

func (s *Server) handleDeleteNote(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	noteID, err := uuid.Parse(chi.URLParam(r, "noteID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid note ID")
		return
	}

	if err := s.noteService.Delete(r.Context(), user.ID, noteID); err != nil {
		if errors.Is(err, services.ErrNoteNotFound) {
			writeError(w, http.StatusNotFound, "note not found")
			return
		}
		s.log.Error("delete note error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to delete note")
		return
	}

	writeSuccess(w, "note deleted")
}

func (s *Server) handleEmptyTrash(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	if err := s.noteService.EmptyTrash(r.Context(), user.ID); err != nil {
		s.log.Error("empty trash error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to empty trash")
		return
	}

	writeSuccess(w, "trash emptied")
}

func (s *Server) handleSearchNotes(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	query := r.URL.Query().Get("q")
	if query == "" {
		writeJSON(w, http.StatusOK, []struct{}{})
		return
	}

	notes, err := s.noteService.Search(r.Context(), user.ID, query)
	if err != nil {
		s.log.Error("search notes error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to search notes")
		return
	}

	if notes == nil {
		notes = []models.Note{}
	}

	writeJSON(w, http.StatusOK, notes)
}
