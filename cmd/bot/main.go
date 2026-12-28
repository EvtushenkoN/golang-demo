package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/EvtushenkoN/golang-demo/internal/adapters/claude"
	"github.com/EvtushenkoN/golang-demo/internal/adapters/httpapi"
	"github.com/EvtushenkoN/golang-demo/internal/adapters/indexfile"
	"github.com/EvtushenkoN/golang-demo/internal/adapters/telegram"
	"github.com/EvtushenkoN/golang-demo/internal/adapters/voyage"
	"github.com/EvtushenkoN/golang-demo/internal/commands"
	"github.com/EvtushenkoN/golang-demo/internal/config"
	"github.com/EvtushenkoN/golang-demo/internal/knowledge"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	// Cancelled on Ctrl+C locally and on SIGTERM from Docker/Render.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}
	cfg, err := config.LoadBot()
	if err != nil {
		return err
	}

	// Composition root: core, adapters and the server are wired here only.
	emb := voyage.NewClient(cfg.Voyage.APIKey, voyage.Config{
		BaseURL: cfg.Voyage.BaseURL,
		Model:   cfg.Voyage.Model,
		Dims:    cfg.Voyage.Dims,
		Timeout: cfg.Voyage.Timeout,
	})
	store, err := indexfile.Open(cfg.IndexPath)
	if err != nil {
		return fmt.Errorf("open index: %w", err)
	}
	if store.Model() != emb.Model() || store.Dims() != emb.Dims() {
		return fmt.Errorf("index built with %s/%d, embedder is %s/%d: rebuild the index",
			store.Model(), store.Dims(), emb.Model(), emb.Dims())
	}
	logger.Info("index loaded", "entries", store.Len(), "model", store.Model())

	searcher := knowledge.NewSearcher(emb, store)
	generator := claude.NewClient(cfg.Claude.APIKey, claude.Config{
		Model:     cfg.Claude.Model,
		MaxTokens: cfg.Claude.MaxTokens,
	})
	answerer := knowledge.NewAnswerer(searcher, generator, cfg.Matrix.SelectHits, cfg.Matrix.MinScore)
	dispatcher := commands.NewDispatcher(answerer)

	router := httpapi.NewRouter(logger)
	tgClient := telegram.NewClient(cfg.TelegramToken)
	webhook := telegram.NewWebhook(logger, cfg.WebhookSecret, dispatcher, tgClient, cfg.MaxConcurrent)
	webhook.Register(router)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err // failed to start, e.g. port in use
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil { // 1. stop accepting requests
		return err
	}
	if err := webhook.Wait(shutdownCtx); err != nil { // 2. let in-flight updates finish
		logger.Warn("updates still running at shutdown", "err", err)
	}
	return nil
}
