package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gestpyme/internal/config"
	"gestpyme/internal/handlers"
	mw "gestpyme/internal/middleware"
	"gestpyme/internal/repositories"
	"gestpyme/internal/swagger"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config", "err", err)
		os.Exit(1)
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-me"
	}
	mw.SetJWTSecret(secret)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.DatabaseURL))
	if err != nil {
		logger.Error("mongo connect", "err", err)
		os.Exit(1)
	}
	if err := client.Ping(ctx, nil); err != nil {
		logger.Error("mongo ping", "err", err)
		os.Exit(1)
	}
	logger.Info("mongo conectado", "db", cfg.Database, "coleccion", cfg.Coleccion)

	repo, err := repositories.NewRepo(client.Database(cfg.Database), cfg.Coleccion)
	if err != nil {
		logger.Error("repo init", "err", err)
		os.Exit(1)
	}
	h := handlers.New(repo)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// Públicos
	r.Get("/healthz", h.Healthz)
	r.Get("/readyz", h.Readyz)
	r.Get("/openapi.json", swagger.Spec)
	r.Get("/swagger", swagger.UI)
	r.Get("/swagger/", swagger.UI)
	r.Get("/swagger/index.html", swagger.UI)
	r.Post("/api/v1/auth/login", h.Login)

	// Protegidos
	r.Group(func(r chi.Router) {
		r.Use(mw.JWT)
		r.Use(mw.Tenant)

		r.Route("/api/v1/products", func(r chi.Router) {
			r.With(mw.RequireRole("admin", "operador", "lectura")).Get("/", h.ListProducts)
			r.With(mw.RequireRole("admin", "operador", "lectura")).Get("/{id}", h.GetProduct)
			r.With(mw.RequireRole("admin", "operador")).Post("/", h.CreateProduct)
			r.With(mw.RequireRole("admin", "operador")).Put("/{id}", h.UpdateProduct)
			r.With(mw.RequireRole("admin")).Delete("/{id}", h.DeleteProduct)
		})

		r.Route("/api/v1/stock", func(r chi.Router) {
			r.With(mw.RequireRole("admin", "operador")).Post("/movements", h.CreateMovement)
			r.With(mw.RequireRole("admin", "operador", "lectura")).Get("/{producto_id}", h.GetStock)
		})

		r.Route("/api/v1/branches", func(r chi.Router) {
			r.With(mw.RequireRole("admin", "operador", "lectura")).Get("/", h.ListBranches)
			r.With(mw.RequireRole("admin", "operador", "lectura")).Get("/{id}", h.GetBranch)
			r.With(mw.RequireRole("admin")).Post("/", h.CreateBranch)
			r.With(mw.RequireRole("admin")).Put("/{id}", h.UpdateBranch)
			r.With(mw.RequireRole("admin")).Delete("/{id}", h.DeleteBranch)
		})

		r.Route("/api/v1/reports", func(r chi.Router) {
			r.With(mw.RequireRole("admin", "operador", "lectura")).Get("/low-stock", h.ReportLowStock)
			r.With(mw.RequireRole("admin", "operador", "lectura")).Get("/valorizacion", h.ReportValorizacion)
		})
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		logger.Info("escuchando", "addr", srv.Addr, "swagger", "http://localhost:"+cfg.Port+"/swagger")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	logger.Info("apagando…")
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()
	_ = srv.Shutdown(shutCtx)
	_ = client.Disconnect(shutCtx)
}
