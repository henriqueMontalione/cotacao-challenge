package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type ServerResponse struct {
	Bid string `json:"bid"`
}

type Client struct {
	httpClient *http.Client
	logger     *slog.Logger
	serverURL  string
}

func NewClient() *Client {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	httpClient := &http.Client{}

	return &Client{
		httpClient: httpClient,
		logger:     logger,
		serverURL:  "http://localhost:8080/cotacao",
	}
}

func (c *Client) fetchCotacao(ctx context.Context) (*ServerResponse, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", c.serverURL, nil)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	var cotacao ServerResponse
	if err := json.NewDecoder(resp.Body).Decode(&cotacao); err != nil {
		return nil, fmt.Errorf("failed to decode json: %w", err)
	}

	return &cotacao, nil
}

func (c *Client) saveCotacaoToFile(bid string) error {
	content := fmt.Sprintf("Dólar: %s", bid)

	err := os.WriteFile("cotacao.txt", []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// Run executa o fluxo principal do cliente
func (c *Client) Run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	cotacao, err := c.fetchCotacao(ctx)
	if err != nil {
		c.logger.Error("failed to fetch cotacao", "error", err)
		return err
	}

	c.logger.Info("cotacao fetched", "bid", cotacao.Bid)

	if err := c.saveCotacaoToFile(cotacao.Bid); err != nil {
		c.logger.Error("failed to save cotacao to file", "error", err)
		return err
	}

	c.logger.Info("cotacao saved to file", "file", "cotacao.txt", "bid", cotacao.Bid)

	return nil
}

func main() {
	client := NewClient()

	if err := client.Run(); err != nil {
		slog.Error("client failed", "error", err)
		os.Exit(1)
	}

	slog.Info("client completed successfully")
}
