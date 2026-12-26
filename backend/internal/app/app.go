package app

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"exemple.com/internal/admin"
	"exemple.com/internal/auth"
	"exemple.com/internal/db"
	"exemple.com/internal/httpx"
	"exemple.com/internal/message"
	mw "exemple.com/internal/middleware"
	"exemple.com/internal/pages"
	"exemple.com/internal/room"
	"exemple.com/internal/testui"
	"exemple.com/internal/user"
	"exemple.com/internal/ws"
)

type App struct {
	Router http.Handler
	Hub    *ws.Hub
	Tokens *auth.TokenManager
}

func New(pool *pgxpool.Pool, tokens *auth.TokenManager, logger *slog.Logger, corsOrigin string) (*App, error) {
	if logger == nil {
		logger = slog.Default()
	}
	testPage, err := testui.NewHandler()
	if err != nil {
		return nil, fmt.Errorf("create API test page: %w", err)
	}
	loginPage, err := testui.NewLoginHandler()
	if err != nil {
		return nil, fmt.Errorf("create login page: %w", err)
	}
	registerPage, err := testui.NewRegisterHandler()
	if err != nil {
		return nil, fmt.Errorf("create registration page: %w", err)
	}
	adminPage, err := pages.NewAdminHandler()
	if err != nil {
		return nil, fmt.Errorf("create admin dashboard page: %w", err)
	}
	docsPage, err := pages.NewDocsHandler()
	if err != nil {
		return nil, fmt.Errorf("create API documentation page: %w", err)
	}

	queries := db.New(pool)

	userRepo := user.NewRepository(queries)
	userService := user.NewService(userRepo, tokens)

	roomRepo := room.NewRepository(queries)
	roomService := room.NewService(roomRepo)

	messageRepo := message.NewRepository(queries)
	messageService := message.NewService(messageRepo, roomService)
	adminRepo := admin.NewRepository(queries)
	adminService := admin.NewService(adminRepo)

	hub := ws.NewHub()

	userHandler := user.NewHandler(userService)
	roomHandler := room.NewHandler(roomService)
	messageHandler := message.NewHandler(messageService)
	adminHandler := admin.NewHandler(adminService)
	wsHandler := ws.NewHandler(hub, tokens, roomService, messageService, logger)

	router := chi.NewRouter()
	router.Use(
		mw.Logging(logger),
		mw.Recoverer(logger),
		mw.CORS(corsOrigin),
	)

	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Get("/", testPage.ServeHTTP)
	router.Get("/test", testPage.ServeHTTP)
	router.Get("/login", loginPage.ServeHTTP)
	router.Get("/register", registerPage.ServeHTTP)
	router.Get("/admin", adminPage.ServeHTTP)
	router.Get("/docs", docsPage.ServeHTTP)

	router.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", userHandler.Register)
			r.With(mw.RateLimit(time.Second, 5)).Post("/login", userHandler.Login)
		})
		r.Group(func(r chi.Router) {
			r.Use(mw.Auth(tokens))
			r.Post("/rooms", roomHandler.Create)
			r.Get("/rooms", roomHandler.List)
			r.Get("/rooms/{id}", roomHandler.Get)
			r.Get("/rooms/{id}/messages", messageHandler.List)
		})
		r.Group(func(r chi.Router) {
			r.Use(mw.Auth(tokens), mw.Admin(userService))
			r.Get("/admin/dashboard", adminHandler.Dashboard)
		})
	})

	router.Get("/ws", wsHandler.ServeHTTP)

	return &App{
		Router: router,
		Hub:    hub,
		Tokens: tokens,
	}, nil
}
