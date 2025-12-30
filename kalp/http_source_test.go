package kalp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPSource_GetLatestBlockNumber(t *testing.T) {
	ctx := context.Background()

	t.Run("successful fetch", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(map[string]any{
				"number": 12345,
			})
		}))
		defer server.Close()

		source := NewHTTPSource(HTTPSourceConfig{
			LatestEndpoint: server.URL,
		})

		blockNum, err := source.GetLatestBlockNumber(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if blockNum != 12345 {
			t.Errorf("expected block 12345, got %d", blockNum)
		}
	})

	t.Run("different field names", func(t *testing.T) {
		tests := []struct {
			name     string
			response map[string]any
			want     uint64
		}{
			{"number", map[string]any{"number": 100}, 100},
			{"block_number", map[string]any{"block_number": 200}, 200},
			{"blockNumber", map[string]any{"blockNumber": 300}, 300},
			{"height", map[string]any{"height": 400}, 400},
			{"block_height", map[string]any{"block_height": 500}, 500},
			{"blockHeight", map[string]any{"blockHeight": 600}, 600},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					json.NewEncoder(w).Encode(tt.response)
				}))
				defer server.Close()

				source := NewHTTPSource(HTTPSourceConfig{
					LatestEndpoint: server.URL,
				})

				blockNum, err := source.GetLatestBlockNumber(ctx)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if blockNum != tt.want {
					t.Errorf("expected block %d, got %d", tt.want, blockNum)
				}
			})
		}
	})

	t.Run("custom headers", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer test-token" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"number": 999})
		}))
		defer server.Close()

		source := NewHTTPSource(HTTPSourceConfig{
			LatestEndpoint: server.URL,
			Headers: map[string]string{
				"Authorization": "Bearer test-token",
			},
		})

		blockNum, err := source.GetLatestBlockNumber(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if blockNum != 999 {
			t.Errorf("expected block 999, got %d", blockNum)
		}
	})

	t.Run("server error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		source := NewHTTPSource(HTTPSourceConfig{
			LatestEndpoint: server.URL,
		})

		_, err := source.GetLatestBlockNumber(ctx)
		if err == nil {
			t.Error("expected error, got nil")
		}
	})

	t.Run("context cancellation", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}))
		defer server.Close()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		source := NewHTTPSource(HTTPSourceConfig{
			LatestEndpoint: server.URL,
		})

		_, err := source.GetLatestBlockNumber(ctx)
		if err == nil {
			t.Error("expected error due to cancelled context, got nil")
		}
	})
}

func TestHTTPSource_GetBlock(t *testing.T) {
	ctx := context.Background()

	t.Run("successful fetch", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(map[string]any{
				"number":    100,
				"hash":      "0xabc123",
				"timestamp": 1234567890,
				"transactions": []any{
					map[string]any{
						"hash": "0xtx1",
						"from": "0xaddr1",
						"to":   "0xaddr2",
					},
				},
			})
		}))
		defer server.Close()

		source := NewHTTPSource(HTTPSourceConfig{
			BlockEndpoint: server.URL + "/{block}",
		})

		block, err := source.GetBlock(ctx, 100)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if block.Number != 100 {
			t.Errorf("expected block number 100, got %d", block.Number)
		}
		if block.Hash != "0xabc123" {
			t.Errorf("expected hash 0xabc123, got %s", block.Hash)
		}
		if block.Timestamp != 1234567890 {
			t.Errorf("expected timestamp 1234567890, got %d", block.Timestamp)
		}
		if len(block.Transactions) != 1 {
			t.Fatalf("expected 1 transaction, got %d", len(block.Transactions))
		}
		if block.Transactions[0].Hash != "0xtx1" {
			t.Errorf("expected tx hash 0xtx1, got %s", block.Transactions[0].Hash)
		}
	})

	t.Run("block placeholder replacement", func(t *testing.T) {
		var requestedPath string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestedPath = r.URL.Path
			json.NewEncoder(w).Encode(map[string]any{"number": 42})
		}))
		defer server.Close()

		source := NewHTTPSource(HTTPSourceConfig{
			BlockEndpoint: server.URL + "/blocks/{block}",
		})

		_, err := source.GetBlock(ctx, 42)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if requestedPath != "/blocks/42" {
			t.Errorf("expected path /blocks/42, got %s", requestedPath)
		}
	})

	t.Run("parse different hash field names", func(t *testing.T) {
		tests := []struct {
			name     string
			response map[string]any
			want     string
		}{
			{"hash", map[string]any{"number": 1, "hash": "hash1"}, "hash1"},
			{"block_hash", map[string]any{"number": 1, "block_hash": "hash2"}, "hash2"},
			{"blockHash", map[string]any{"number": 1, "blockHash": "hash3"}, "hash3"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					json.NewEncoder(w).Encode(tt.response)
				}))
				defer server.Close()

				source := NewHTTPSource(HTTPSourceConfig{
					BlockEndpoint: server.URL,
				})

				block, err := source.GetBlock(ctx, 1)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if block.Hash != tt.want {
					t.Errorf("expected hash %s, got %s", tt.want, block.Hash)
				}
			})
		}
	})

	t.Run("server error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		source := NewHTTPSource(HTTPSourceConfig{
			BlockEndpoint: server.URL,
		})

		_, err := source.GetBlock(ctx, 999)
		if err == nil {
			t.Error("expected error, got nil")
		}
	})
}

func TestHTTPSource_WithCustomClient(t *testing.T) {
	customClient := &http.Client{}
	config := HTTPSourceConfig{
		BlockEndpoint:  "http://example.com/blocks/{block}",
		LatestEndpoint: "http://example.com/latest",
	}

	source := NewHTTPSourceWithClient(config, customClient)
	if source.client != customClient {
		t.Error("expected custom client to be used")
	}
}

