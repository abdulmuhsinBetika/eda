package main

import (
	"fmt"
	"time"

	"github.com/abdulmuhsiniddris/eda/internal/betting"
	"github.com/abdulmuhsiniddris/eda/internal/events"
	"github.com/abdulmuhsiniddris/eda/internal/services"
)

func main() {
	bus := events.NewEventBus()

	// Register subscribers
	services.RegisterSubscribers(bus)

	fmt.Println("Placing bet...")
	betting.PlaceBet(bus, "user123", "match456", 100)

	fmt.Println("Settling bet...")
	betting.SettleBet(bus, "user123", "match456", true)

	fmt.Println("Waiting for event handlers...")
	time.Sleep(3 * time.Second)
	fmt.Println("Done.")
}
