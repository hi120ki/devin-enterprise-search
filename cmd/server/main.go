package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hi120ki/devin-enterprise-search/internal/aws/identity"
	"github.com/hi120ki/devin-enterprise-search/internal/aws/vector"
	"github.com/hi120ki/devin-enterprise-search/internal/env"
	"github.com/hi120ki/devin-enterprise-search/internal/gemini"
	"github.com/hi120ki/devin-enterprise-search/internal/server"
	"github.com/hi120ki/devin-enterprise-search/internal/wiki"
)

func main() {
	ctx := context.Background()

	// Load configuration
	cfg, err := env.Load()
	if err != nil {
		log.Fatalf("Failed to load environment: %v", err)
	}

	// Initialize Gemini client
	g, err := gemini.NewGemini(ctx, cfg.GCPProjectID, cfg.GeminiEnv)
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}

	// Initialize AWS credentials and vector search
	aws, err := identity.NewAws(
		ctx,
		cfg.Environment,
		&identity.AwsConfigParams{
			ServiceAccountEmail: cfg.AwsEnv.ServiceAccount,
			Audience:            cfg.AwsEnv.ServiceAccountAudience,
			RoleARN:             cfg.AwsEnv.RoleARN,
			Region:              cfg.AwsEnv.Region,
		},
	)
	if err != nil {
		log.Fatalf("Failed to get AWS config: %v", err)
	}

	vec := vector.NewVectorSearch(ctx, aws, cfg.AwsEnv)

	// Initialize Wiki client
	w, err := wiki.NewWiki(ctx, cfg.DevinAPIKey)
	if err != nil {
		log.Fatalf("Failed to create Wiki client: %v", err)
	}
	defer func() {
		if err := w.Close(); err != nil {
			log.Printf("Failed to close Wiki client: %v", err)
		}
	}()

	// Create search server
	searchServer := server.NewServer(g, vec, w)

	// Create handler
	handler, err := server.NewHandler(searchServer)
	if err != nil {
		log.Fatalf("Failed to create handler: %v", err)
	}

	// Setup HTTP server
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler.HandleIndex)

	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      mux,
		ReadTimeout:  120 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on http://localhost:%s", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
