package app

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"exemple.com/internal/auth"
	"exemple.com/internal/db"
	"exemple.com/internal/httpx"
	"exemple.com/internal/message"
	mw "exemple.com/internal/middleware"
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

	queries := db.New(pool)

	userRepo := user.NewRepository(queries)
	userService := user.NewService(userRepo, tokens)

	roomRepo := room.NewRepository(queries)
	roomService := room.NewService(roomRepo)

	messageRepo := message.NewRepository(queries)
	messageService := message.NewService(messageRepo, roomService)

	hub := ws.NewHub()

	userHandler := user.NewHandler(userService)
	roomHandler := room.NewHandler(roomService)
	messageHandler := message.NewHandler(messageService)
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
	})

	router.Get("/ws", wsHandler.ServeHTTP)

	return &App{
		Router: router,
		Hub:    hub,
		Tokens: tokens,
	}, nil
}
