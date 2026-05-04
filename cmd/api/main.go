package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/drussel5/Cursor-AI-Super-Fun-Time/internal/handler"
	"github.com/drussel5/Cursor-AI-Super-Fun-Time/internal/repository"
	"github.com/drussel5/Cursor-AI-Super-Fun-Time/internal/service"

	_ "modernc.org/sqlite"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "bookmarks.db"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	repo := repository.NewBookmarkRepository(db)
	if err := repo.Init(); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	svc := service.NewBookmarkService(repo)
	h := handler.NewBookmarkHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
	h.RegisterRoutes(mux)

	server := handler.LoggingMiddleware(mux)

	log.Printf("Bookmark API server starting on :%s", port)
	if err := http.ListenAndServe(":"+port, server); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
