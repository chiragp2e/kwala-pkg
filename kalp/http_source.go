package kalp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// HTTPSourceConfig configures the HTTP block source.
type HTTPSourceConfig struct {
	// BlockEndpoint is the URL template for fetching a specific block.
	// Use {block} as placeholder for block number.
	// Example: "https://api.example.com/blocks/{block}"
	BlockEndpoint string
	
	// LatestEndpoint is the URL for fetching the latest block number.
	// Example: "https://api.example.com/blocks/latest"
	LatestEndpoint string
	
	// Headers contains custom HTTP headers to include in requests.
	Headers map[string]string
	
	// Timeout is the HTTP request timeout. Defaults to 30s.
	Timeout time.Duration
}

// HTTPSource fetches blocks via HTTP endpoints.
type HTTPSource struct {
	config HTTPSourceConfig
	client *http.Client
}

// NewHTTPSource creates a new HTTP block source.
func NewHTTPSource(config HTTPSourceConfig) *HTTPSource {
	timeout := config.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &HTTPSource{
		config: config,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// NewHTTPSourceWithClient creates a new HTTP block source with a custom client.
func NewHTTPSourceWithClient(config HTTPSourceConfig, client *http.Client) *HTTPSource {
	return &HTTPSource{
		config: config,
		client: client,
	}
}

// GetLatestBlockNumber fetches the latest block number from the API.
// The endpoint should return JSON with a "number" field.
func (h *HTTPSource) GetLatestBlockNumber(ctx context.Context) (uint64, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", h.config.LatestEndpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	// Add custom headers
	for key, value := range h.config.Headers {
		req.Header.Set(key, value)
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch latest block: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	// Try to extract block number from various possible fields
	blockNum, err := h.extractBlockNumber(result)
	if err != nil {
		return 0, fmt.Errorf("failed to extract block number: %w", err)
	}

	return blockNum, nil
}

// GetBlock fetches a specific block by number.
func (h *HTTPSource) GetBlock(ctx context.Context, blockNumber uint64) (*Block, error) {
	// Replace {block} placeholder with actual block number
	url := strings.ReplaceAll(h.config.BlockEndpoint, "{block}", strconv.FormatUint(blockNumber, 10))

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add custom headers
	for key, value := range h.config.Headers {
		req.Header.Set(key, value)
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch block %d: %w", blockNumber, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d for block %d", resp.StatusCode, blockNumber)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var rawData map[string]any
	if err := json.Unmarshal(body, &rawData); err != nil {
		return nil, fmt.Errorf("failed to parse block response: %w", err)
	}

	// Parse the raw data into a Block structure
	block, err := h.parseBlock(rawData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse block: %w", err)
	}

	return block, nil
}

// extractBlockNumber extracts block number from API response.
func (h *HTTPSource) extractBlockNumber(data map[string]any) (uint64, error) {
	// Try common field names
	fields := []string{"number", "block_number", "blockNumber", "height", "block_height", "blockHeight"}
	
	for _, field := range fields {
		if val, ok := data[field]; ok {
			return h.toUint64(val)
		}
	}

	return 0, fmt.Errorf("block number not found in response")
}

// parseBlock converts raw API response into a Block.
func (h *HTTPSource) parseBlock(data map[string]any) (*Block, error) {
	block := &Block{
		RawData: data,
	}

	// Extract block number
	num, err := h.extractBlockNumber(data)
	if err != nil {
		return nil, err
	}
	block.Number = num

	// Extract hash (optional)
	if hash, ok := data["hash"].(string); ok {
		block.Hash = hash
	} else if hash, ok := data["block_hash"].(string); ok {
		block.Hash = hash
	} else if hash, ok := data["blockHash"].(string); ok {
		block.Hash = hash
	}

	// Extract timestamp (optional)
	if ts, ok := data["timestamp"]; ok {
		if tsNum, err := h.toInt64(ts); err == nil {
			block.Timestamp = tsNum
		}
	}

	// Extract transactions (optional)
	if txs, ok := data["transactions"].([]any); ok {
		block.Transactions = h.parseTransactions(txs)
	} else if txs, ok := data["txs"].([]any); ok {
		block.Transactions = h.parseTransactions(txs)
	}

	return block, nil
}

// parseTransactions converts raw transaction data.
func (h *HTTPSource) parseTransactions(txsData []any) []Transaction {
	var transactions []Transaction
	
	for _, txData := range txsData {
		txMap, ok := txData.(map[string]any)
		if !ok {
			continue
		}

		tx := Transaction{
			Data: txMap,
		}

		if hash, ok := txMap["hash"].(string); ok {
			tx.Hash = hash
		} else if hash, ok := txMap["tx_hash"].(string); ok {
			tx.Hash = hash
		} else if hash, ok := txMap["txHash"].(string); ok {
			tx.Hash = hash
		}

		if from, ok := txMap["from"].(string); ok {
			tx.From = from
		}

		if to, ok := txMap["to"].(string); ok {
			tx.To = to
		}

		transactions = append(transactions, tx)
	}

	return transactions
}

// toUint64 converts various numeric types to uint64.
func (h *HTTPSource) toUint64(val any) (uint64, error) {
	switch v := val.(type) {
	case float64:
		return uint64(v), nil
	case int:
		return uint64(v), nil
	case int64:
		return uint64(v), nil
	case uint64:
		return v, nil
	case string:
		return strconv.ParseUint(v, 10, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to uint64", val)
	}
}

// toInt64 converts various numeric types to int64.
func (h *HTTPSource) toInt64(val any) (int64, error) {
	switch v := val.(type) {
	case float64:
		return int64(v), nil
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	case uint64:
		return int64(v), nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to int64", val)
	}
}

