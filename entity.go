package main

// Transaction represents a basic money transfer (optional for now)
type Transaction struct {
	From   string
	To     string
	Amount float64
}

// Block represents one block in the chain
type Block struct {
	Index     int
	Timestamp string
	Data      string
	PrevHash  string
	Hash      string
	Nonce     int
}
