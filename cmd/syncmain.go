package main

import (
	"fmt"
	"github.com/abdulmuhsiniddris/eda/internal/syncbet"
)

func main() {
	fmt.Println("Starting synchronous betting app...")
	// Synchronous betting actions
	syncbet.PlaceBet("user456", "match789", 200)
	syncbet.SettleBet("user456", "match789", false)
}
