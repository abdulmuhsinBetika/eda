package syncbet

import "fmt"

func PlaceBet(userID, matchID string, amount int) {
	// Odds engine logic (synchronous)
	fmt.Printf("[OddsEngine] Bet placed: User %s, Match %s, Amount %d\n", userID, matchID, amount)
}

func SettleBet(userID, matchID string, won bool) {
	result := "lost"
	if won {
		result = "won"
	}
	// Notification logic (synchronous)
	fmt.Printf("[Notification] User %s has %s bet on match %s\n", userID, result, matchID)
}
