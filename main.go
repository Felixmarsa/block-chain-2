package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// calculateHash computes the SHA-256 hash of a block
func calculateHash(block Block) string {
	record := strconv.Itoa(block.Index) + block.Timestamp + block.Data + block.PrevHash + strconv.Itoa(block.Nonce)
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

// mineBlock performs proof-of-work by finding a hash with a certain number of leading zeros
func mineBlock(b *Block, difficulty int) {
	target := strings.Repeat("0", difficulty)
	for {
		hash := calculateHash(*b)
		if strings.HasPrefix(hash, target) {
			b.Hash = hash
			break
		}
		b.Nonce++
	}
}

// generateBlock creates a new block from the previous one and mines it
func generateBlock(oldBlock Block, data string, difficulty int) Block {
	newBlock := Block{
		Index:     oldBlock.Index + 1,
		Timestamp: time.Now().String(),
		Data:      data,
		PrevHash:  oldBlock.Hash,
	}
	mineBlock(&newBlock, difficulty)
	return newBlock
}

// isValidChain checks whether the entire blockchain is valid
func isValidChain(chain []Block, difficulty int) bool {
	target := strings.Repeat("0", difficulty)

	for i := 1; i < len(chain); i++ {
		currentBlock := chain[i]
		prevBlock := chain[i-1]

		// Recalculate hash and compare
		if currentBlock.Hash != calculateHash(currentBlock) {
			fmt.Printf("❌ Invalid hash at block %d\n", currentBlock.Index)
			return false
		}

		// Check hash prefix (proof of work)
		if !strings.HasPrefix(currentBlock.Hash, target) {
			fmt.Printf("❌ Block %d failed proof-of-work validation\n", currentBlock.Index)
			return false
		}

		// Check previous hash link
		if currentBlock.PrevHash != prevBlock.Hash {
			fmt.Printf("❌ Invalid previous hash link at block %d\n", currentBlock.Index)
			return false
		}
	}

	return true
}

func main() {
	const difficulty = 4 // number of leading zeros required

	// Create genesis block
	genesisBlock := Block{Index: 0, Timestamp: time.Now().String(), Data: "Genesis Block"}
	mineBlock(&genesisBlock, difficulty)

	blockchain := []Block{genesisBlock}

	// Add new blocks
	block2 := generateBlock(blockchain[len(blockchain)-1], "Send 10 coins to Felix", difficulty)
	blockchain = append(blockchain, block2)

	block3 := generateBlock(blockchain[len(blockchain)-1], "Send 5 coins to Alice", difficulty)
	blockchain = append(blockchain, block3)

	// Print the chain
	for _, block := range blockchain {
		fmt.Printf("Index: %d\nData: %s\nHash: %s\nPrev: %s\nNonce: %d\n\n",
			block.Index, block.Data, block.Hash, block.PrevHash, block.Nonce)
	}

	// Validate blockchain
	if isValidChain(blockchain, difficulty) {
		fmt.Println("✅ Blockchain is valid!")
	} else {
		fmt.Println("❌ Blockchain is invalid!")
	}
}
