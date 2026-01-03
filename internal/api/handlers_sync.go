package api

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"

	"github.com/yourusername/keep-notes/internal/models"
)

func (s *Server) handleSync(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	var req models.SyncRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Get client ID from header if not in body
	if req.ClientID == "" {
		req.ClientID = r.Header.Get("X-Client-ID")
	}

	response, err := s.syncService.Sync(r.Context(), user.ID, req)
	if err != nil {
		s.log.Error("sync error", "error", err)
		writeError(w, http.StatusInternalServerError, "sync failed")
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleImportGoogleKeep(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	// Parse multipart form (max 100MB)
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse form")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	// Read file into memory
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read file")
		return
	}

	// Open as zip
	zipReader, err := zip.NewReader(bytes.NewReader(fileBytes), int64(len(fileBytes)))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid zip file")
		return
	}

	// Import
	result, err := s.importService.ImportGoogleKeepZip(r.Context(), user.ID, zipReader)
	if err != nil {
		s.log.Error("import error", "error", err)
		writeError(w, http.StatusInternalServerError, "import failed")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

