package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

type CurrencyData struct {
	Bid string `json:"bid"`
}

type ExternalAPIResponse struct {
	USDBRL CurrencyData `json:"USDBRL"`
}

type ClientResponse struct {
	Bid string `json:"bid"`
}

type Server struct {
	db     *sql.DB
	client *http.Client
	logger *slog.Logger
}

func setupDatabase() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "database.db")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	schema := `
	CREATE TABLE IF NOT EXISTS cotacoes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		pair TEXT NOT NULL,
		bid TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`

	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	return db, nil
}

func (s *Server) saveCotacao(ctx context.Context, pair, bid string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()

	query := "INSERT INTO cotacoes (pair, bid) VALUES (?, ?)"
	_, err := s.db.ExecContext(ctx, query, pair, bid)
	if err != nil {
		return fmt.Errorf("failed to save cotacao: %w", err)
	}

	return nil
}

func (s *Server) fetchCotacao(ctx context.Context) (*ExternalAPIResponse, error) {
	url := "https://economia.awesomeapi.com.br/json/last/USD-BRL"

	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call api: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api returned status %d", resp.StatusCode)
	}

	var response ExternalAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode json: %w", err)
	}

	return &response, nil
}

func (s *Server) handleCotacao(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 200*time.Millisecond)
	defer cancel()

	w.Header().Set("Content-Type", "application/json")

	apiResponse, err := s.fetchCotacao(ctx)
	if err != nil {
		s.logger.Error("failed to fetch cotacao", "error", err)
		http.Error(w, "Failed to get cotacao", http.StatusInternalServerError)
		return
	}

	if err := s.saveCotacao(ctx, "USD-BRL", apiResponse.USDBRL.Bid); err != nil {
		s.logger.Error("failed to save cotacao", "error", err)
	}

	result := ClientResponse{
		Bid: apiResponse.USDBRL.Bid,
	}

	if err := json.NewEncoder(w).Encode(result); err != nil {
		s.logger.Error("failed to encode json", "error", err)
		return
	}

	s.logger.Info("cotacao served", "bid", result.Bid, "pair", "USD-BRL")
}

func NewServer() (*Server, error) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	client := &http.Client{}

	db, err := setupDatabase()
	if err != nil {
		return nil, fmt.Errorf("failed to setup database: %w", err)
	}

	return &Server{
		db:     db,
		client: client,
		logger: logger,
	}, nil
}

func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/cotacao", s.handleCotacao)

	s.logger.Info("server starting", "port", 8080)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	return server.ListenAndServe()
}

func main() {
	server, err := NewServer()
	if err != nil {
		slog.Error("failed to create server", "error", err)
		os.Exit(1)
	}

	if err := server.Start(); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
