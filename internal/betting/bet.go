package betting

import (
	"github.com/abdulmuhsiniddris/eda/internal/events"
)

func PlaceBet(bus *events.EventBus, userID, matchID string, amount int) {
	bus.Publish(&events.BetPlaced{UserID: userID, MatchID: matchID, Amount: amount})
}

func SettleBet(bus *events.EventBus, userID, matchID string, won bool) {
	bus.Publish(&events.BetSettled{UserID: userID, MatchID: matchID, Won: won})
}
