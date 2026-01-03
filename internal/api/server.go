package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/yourusername/keep-notes/internal/config"
	"github.com/yourusername/keep-notes/internal/logger"
	"github.com/yourusername/keep-notes/internal/services"
)

type Server struct {
	cfg           *config.Config
	log           *logger.Logger
	authService   *services.AuthService
	noteService   *services.NoteService
	labelService  *services.LabelService
	syncService   *services.SyncService
	importService *services.ImportService
}

func NewServer(
	cfg *config.Config,
	log *logger.Logger,
	authService *services.AuthService,
	noteService *services.NoteService,
	labelService *services.LabelService,
	syncService *services.SyncService,
	importService *services.ImportService,
) *Server {
	return &Server{
		cfg:           cfg,
		log:           log,
		authService:   authService,
		noteService:   noteService,
		labelService:  labelService,
		syncService:   syncService,
		importService: importService,
	}
}

func (s *Server) Router() *chi.Mux {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(s.loggerMiddleware)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Client-ID"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check
	r.Get("/health", s.handleHealth)

	// Auth routes (mixed public and protected)
	r.Route("/api/auth", func(r chi.Router) {
		// Public routes
		r.Post("/register", s.handleRegister)
		r.Post("/login", s.handleLogin)
		r.Post("/forgot-password", s.handleForgotPassword)
		r.Post("/reset-password", s.handleResetPassword)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(s.authMiddleware)
			r.Post("/logout", s.handleLogout)
			r.Get("/me", s.handleMe)
		})
	})

	// Protected API routes
	r.Route("/api", func(r chi.Router) {
		r.Use(s.authMiddleware)

		// Notes
		r.Route("/notes", func(r chi.Router) {
			r.Get("/", s.handleListNotes)
			r.Post("/", s.handleCreateNote)
			r.Get("/search", s.handleSearchNotes)
			r.Delete("/trash", s.handleEmptyTrash)
			r.Get("/{noteID}", s.handleGetNote)
			r.Patch("/{noteID}", s.handleUpdateNote)
			r.Delete("/{noteID}", s.handleDeleteNote)
		})

		// Labels
		r.Route("/labels", func(r chi.Router) {
			r.Get("/", s.handleListLabels)
			r.Post("/", s.handleCreateLabel)
			r.Get("/{labelID}", s.handleGetLabel)
			r.Patch("/{labelID}", s.handleUpdateLabel)
			r.Delete("/{labelID}", s.handleDeleteLabel)
		})

		// Sync
		r.Post("/sync", s.handleSync)

		// Import
		r.Post("/import/google-keep", s.handleImportGoogleKeep)
	})

	return r
}

