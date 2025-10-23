package services

import (
	"fmt"
	"github.com/abdulmuhsiniddris/eda/internal/events"
)

func RegisterSubscribers(bus *events.EventBus) {
	bus.Subscribe("BetPlaced", func(e events.Event) {
		switch bet := e.(type) {
		case *events.BetPlaced:
			fmt.Printf("[OddsEngine] Bet placed: User %s, Match %s, Amount %d\n", bet.UserID, bet.MatchID, bet.Amount)
		default:
			fmt.Println("[OddsEngine] Received unknown event type for BetPlaced")
		}
	})

	bus.Subscribe("BetSettled", func(e events.Event) {
		switch settled := e.(type) {
		case *events.BetSettled:
			result := "lost"
			if settled.Won {
				result = "won"
			}
			fmt.Printf("[Notification] User %s has %s bet on match %s\n", settled.UserID, result, settled.MatchID)
		default:
			fmt.Println("[Notification] Received unknown event type for BetSettled")
		}
	})
}
