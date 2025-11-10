package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

// Block 区块结构
type Block struct {
	Timestamp     int64          `json:"timestamp"`
	Transactions  []*Transaction `json:"transactions"`
	PrevBlockHash string         `json:"prev_block_hash"`
	Hash          string         `json:"hash"`
	Nonce         int            `json:"nonce"`
	Height        int64          `json:"height"`
	Difficulty    int            `json:"difficulty"`
}

// NewBlock 创建新区块
func NewBlock(transactions []*Transaction, prevBlockHash string, height int64) *Block {
	block := &Block{
		Timestamp:     time.Now().Unix(),
		Transactions:  transactions,
		PrevBlockHash: prevBlockHash,
		Height:        height,
		Difficulty:    DEFAULT_DIFFICULTY,
	}
	pow := NewProofWork(block)
	nonce, hash := pow.Run()
	block.Hash = hash
	block.Nonce = nonce
	return block
}

// CalculateHash 计算区块哈希
func (b *Block) CalculateHash() string {
	blockData := struct {
		Timestamp     int64          `json:"timestamp"`
		Transactions  []*Transaction `json:"transactions"`
		PrevBlockHash string         `json:"prev_block_hash"`
		Nonce         int            `json:"nonce"`
		Height        int64          `json:"height"`
	}{
		b.Timestamp,
		b.Transactions,
		b.PrevBlockHash,
		b.Nonce,
		b.Height,
	}
	data, _ := json.Marshal(blockData)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// Serialize 序列化区块
func (b *Block) Serialize() ([]byte, error) {
	return json.Marshal(b)
}

// DeserializeBlock 反序列化区块
func DeserializeBlock(data []byte) (*Block, error) {
	var block Block
	err := json.Unmarshal(data, &block)
	return &block, err
}
