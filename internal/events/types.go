package events

type BetPlaced struct {
	UserID  string
	MatchID string
	Amount  int
}

func (e BetPlaced) Name() string { return "BetPlaced" }

// Add more event types as needed

type BetSettled struct {
	UserID  string
	MatchID string
	Won     bool
}

func (e BetSettled) Name() string { return "BetSettled" }
