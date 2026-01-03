package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/yourusername/keep-notes/internal/models"
	"github.com/yourusername/keep-notes/internal/services"
)

func (s *Server) handleListLabels(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	labels, err := s.labelService.List(r.Context(), user.ID)
	if err != nil {
		s.log.Error("list labels error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to list labels")
		return
	}

	if labels == nil {
		labels = []models.Label{}
	}

	writeJSON(w, http.StatusOK, labels)
}

func (s *Server) handleCreateLabel(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	var input services.CreateLabelInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if input.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	label, err := s.labelService.Create(r.Context(), user.ID, input)
	if err != nil {
		if errors.Is(err, services.ErrLabelExists) {
			writeError(w, http.StatusConflict, "label already exists")
			return
		}
		s.log.Error("create label error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create label")
		return
	}

	writeJSON(w, http.StatusCreated, label)
}

func (s *Server) handleGetLabel(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	labelID, err := uuid.Parse(chi.URLParam(r, "labelID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid label ID")
		return
	}

	label, err := s.labelService.GetByID(r.Context(), user.ID, labelID)
	if err != nil {
		if errors.Is(err, services.ErrLabelNotFound) {
			writeError(w, http.StatusNotFound, "label not found")
			return
		}
		s.log.Error("get label error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to get label")
		return
	}

	writeJSON(w, http.StatusOK, label)
}

func (s *Server) handleUpdateLabel(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	labelID, err := uuid.Parse(chi.URLParam(r, "labelID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid label ID")
		return
	}

	var input services.UpdateLabelInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if input.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	label, err := s.labelService.Update(r.Context(), user.ID, labelID, input)
	if err != nil {
		if errors.Is(err, services.ErrLabelNotFound) {
			writeError(w, http.StatusNotFound, "label not found")
			return
		}
		s.log.Error("update label error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to update label")
		return
	}

	writeJSON(w, http.StatusOK, label)
}

func (s *Server) handleDeleteLabel(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	labelID, err := uuid.Parse(chi.URLParam(r, "labelID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid label ID")
		return
	}

	if err := s.labelService.Delete(r.Context(), user.ID, labelID); err != nil {
		if errors.Is(err, services.ErrLabelNotFound) {
			writeError(w, http.StatusNotFound, "label not found")
			return
		}
		s.log.Error("delete label error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to delete label")
		return
	}

	writeSuccess(w, "label deleted")
}
