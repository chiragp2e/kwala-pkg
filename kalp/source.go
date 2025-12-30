package kalp

import "context"

// Block represents a blockchain block with its data.
type Block struct {
	// Number is the block number/height.
	Number uint64
	// Hash is the block hash.
	Hash string
	// Timestamp is the block timestamp (Unix seconds).
	Timestamp int64
	// Transactions contains the block's transactions.
	Transactions []Transaction
	// RawData contains the raw block data for custom processing.
	RawData map[string]any
}

// Transaction represents a blockchain transaction.
type Transaction struct {
	// Hash is the transaction hash.
	Hash string
	// From is the sender address.
	From string
	// To is the recipient address.
	To string
	// Data contains transaction-specific data.
	Data map[string]any
}

// BlockSource defines the interface for fetching blocks from a blockchain.
type BlockSource interface {
	// GetLatestBlockNumber returns the latest block number available.
	GetLatestBlockNumber(ctx context.Context) (uint64, error)
	
	// GetBlock retrieves a specific block by number.
	GetBlock(ctx context.Context, blockNumber uint64) (*Block, error)
}

