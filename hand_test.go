package main

import (
	"testing"
)

// Test card parsing
func TestParseCard(t *testing.T) {
	tests := []struct {
		input    string
		expected Card
		wantErr  bool
	}{
		{"HA", Card{'H', 'A'}, false},
		{"S7", Card{'S', '7'}, false},
		{"CT", Card{'C', 'T'}, false},
		{"DK", Card{'D', 'K'}, false},
		{"ha", Card{'H', 'A'}, false},
		{"s7", Card{'S', '7'}, false},
		{"", Card{}, true},
		{"H", Card{}, true},
		{"HAA", Card{}, true},
		{"XA", Card{}, true},
		{"HZ", Card{}, true},
	}

	for _, tt := range tests {
		card, err := ParseCard(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseCard(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
		}
		if !tt.wantErr && card != tt.expected {
			t.Errorf("ParseCard(%q) = %v, want %v", tt.input, card, tt.expected)
		}
	}
}

// Test card value calculation
func TestCardValue(t *testing.T) {
	tests := []struct {
		card     byte
		expected int
	}{
		{'2', 2},
		{'9', 9},
		{'T', 10},
		{'J', 11},
		{'Q', 12},
		{'K', 13},
		{'A', 14},
	}

	for _, tt := range tests {
		val := CardValue(tt.card)
		if val != tt.expected {
			t.Errorf("CardValue(%q) = %d, want %d", tt.card, val, tt.expected)
		}
	}
}

// Test hand evaluation - Royal Flush
func TestRoyalFlush(t *testing.T) {
	hole := []Card{{'H', 'A'}, {'H', 'K'}}
	community := []Card{{'H', 'Q'}, {'H', 'J'}, {'H', 'T'}, {'D', '2'}, {'D', '3'}}

	hand := EvaluateHand(hole, community)
	if hand.Rank != 8 {
		t.Errorf("Expected rank 8 (Royal/Straight Flush), got %d", hand.Rank)
	}
	if hand.Name != "Royal Flush" && hand.Name != "Straight Flush" {
		t.Errorf("Expected Royal/Straight Flush, got %s", hand.Name)
	}
}

// Test hand evaluation - Four of a Kind
func TestFourOfAKind(t *testing.T) {
	hole := []Card{{'H', 'A'}, {'D', 'A'}}
	community := []Card{{'C', 'A'}, {'S', 'A'}, {'H', '2'}, {'D', '3'}, {'C', '4'}}

	hand := EvaluateHand(hole, community)
	if hand.Rank != 7 {
		t.Errorf("Expected rank 7 (Four of a Kind), got %d", hand.Rank)
	}
	if hand.Name != "Four of a Kind" {
		t.Errorf("Expected Four of a Kind, got %s", hand.Name)
	}
}

// Test hand evaluation - Full House
func TestFullHouse(t *testing.T) {
	hole := []Card{{'H', 'A'}, {'D', 'A'}}
	community := []Card{{'C', 'A'}, {'S', 'K'}, {'H', 'K'}, {'D', '2'}, {'C', '3'}}

	hand := EvaluateHand(hole, community)
	if hand.Rank != 6 {
		t.Errorf("Expected rank 6 (Full House), got %d", hand.Rank)
	}
	if hand.Name != "Full House" {
		t.Errorf("Expected Full House, got %s", hand.Name)
	}
}

// Test hand evaluation - Flush
func TestFlush(t *testing.T) {
	hole := []Card{{'H', 'A'}, {'H', 'K'}}
	community := []Card{{'H', 'Q'}, {'H', 'J'}, {'H', '9'}, {'D', '2'}, {'C', '3'}}

	hand := EvaluateHand(hole, community)
	if hand.Rank != 5 {
		t.Errorf("Expected rank 5 (Flush), got %d", hand.Rank)
	}
	if hand.Name != "Flush" {
		t.Errorf("Expected Flush, got %s", hand.Name)
	}
}

// Test hand evaluation - Straight
func TestStraight(t *testing.T) {
	hole := []Card{{'H', 'A'}, {'D', 'K'}}
	community := []Card{{'C', 'Q'}, {'S', 'J'}, {'H', 'T'}, {'D', '2'}, {'C', '3'}}

	hand := EvaluateHand(hole, community)
	if hand.Rank != 4 {
		t.Errorf("Expected rank 4 (Straight), got %d", hand.Rank)
	}
	if hand.Name != "Straight" {
		t.Errorf("Expected Straight, got %s", hand.Name)
	}
}

// Test hand evaluation - Three of a Kind
func TestThreeOfAKind(t *testing.T) {
	hole := []Card{{'H', 'A'}, {'D', 'A'}}
	community := []Card{{'C', 'A'}, {'S', 'K'}, {'H', 'Q'}, {'D', '2'}, {'C', '3'}}

	hand := EvaluateHand(hole, community)
	if hand.Rank != 3 {
		t.Errorf("Expected rank 3 (Three of a Kind), got %d", hand.Rank)
	}
	if hand.Name != "Three of a Kind" {
		t.Errorf("Expected Three of a Kind, got %s", hand.Name)
	}
}

// Test hand evaluation - Two Pair
func TestTwoPair(t *testing.T) {
	hole := []Card{{'H', 'A'}, {'D', 'A'}}
	community := []Card{{'C', 'K'}, {'S', 'K'}, {'H', 'Q'}, {'D', '2'}, {'C', '3'}}

	hand := EvaluateHand(hole, community)
	if hand.Rank != 2 {
		t.Errorf("Expected rank 2 (Two Pair), got %d", hand.Rank)
	}
	if hand.Name != "Two Pair" {
		t.Errorf("Expected Two Pair, got %s", hand.Name)
	}
}

// Test hand evaluation - Pair
func TestPair(t *testing.T) {
	hole := []Card{{'H', 'A'}, {'D', 'A'}}
	community := []Card{{'C', 'K'}, {'S', 'Q'}, {'H', 'J'}, {'D', '2'}, {'C', '3'}}

	hand := EvaluateHand(hole, community)
	if hand.Rank != 1 {
		t.Errorf("Expected rank 1 (Pair), got %d", hand.Rank)
	}
	if hand.Name != "Pair" {
		t.Errorf("Expected Pair, got %s", hand.Name)
	}
}

// Test hand evaluation - High Card
func TestHighCard(t *testing.T) {
	hole := []Card{{'H', 'A'}, {'D', 'K'}}
	community := []Card{{'C', 'Q'}, {'S', 'J'}, {'H', '9'}, {'D', '2'}, {'C', '3'}}

	hand := EvaluateHand(hole, community)
	if hand.Rank != 0 {
		t.Errorf("Expected rank 0 (High Card), got %d", hand.Rank)
	}
	if hand.Name != "High Card" {
		t.Errorf("Expected High Card, got %s", hand.Name)
	}
}

// Test comparing hands
func TestCompareHands(t *testing.T) {
	// Hand1: Royal Flush
	hand1 := Hand{
		Rank:  8,
		Name:  "Royal Flush",
		Score: 14,
	}

	// Hand2: Four of a Kind
	hand2 := Hand{
		Rank:  7,
		Name:  "Four of a Kind",
		Score: 14*1000 + 2,
	}

	winner, _ := CompareHands(hand1, hand2)
	if winner != 1 {
		t.Errorf("Expected hand1 to win, got winner %d", winner)
	}

	// Compare same rank
	hand3 := Hand{
		Rank:  1,
		Name:  "Pair",
		Score: 14*10000 + 13*100 + 12,
	}
	hand4 := Hand{
		Rank:  1,
		Name:  "Pair",
		Score: 14*10000 + 13*100 + 11,
	}

	winner, _ = CompareHands(hand3, hand4)
	if winner != 1 {
		t.Errorf("Expected hand3 to win (same rank, better kicker), got winner %d", winner)
	}

	// Compare identical hands
	hand5 := Hand{
		Rank:  1,
		Name:  "Pair",
		Score: 14*10000 + 13*100 + 12,
	}
	hand6 := Hand{
		Rank:  1,
		Name:  "Pair",
		Score: 14*10000 + 13*100 + 12,
	}

	winner, tieMsg := CompareHands(hand5, hand6)
	if winner != 0 || tieMsg != "Tie" {
		t.Errorf("Expected tie, got winner %d and message %q", winner, tieMsg)
	}
}

// Test wheel (A-2-3-4-5) straight
func TestWheelStraight(t *testing.T) {
	hole := []Card{{'H', 'A'}, {'D', '2'}}
	community := []Card{{'C', '3'}, {'S', '4'}, {'H', '5'}, {'D', 'K'}, {'C', 'Q'}}

	hand := EvaluateHand(hole, community)
	if hand.Rank != 4 {
		t.Errorf("Expected rank 4 (Straight), got %d", hand.Rank)
	}
	if hand.Name != "Straight" {
		t.Errorf("Expected Straight, got %s", hand.Name)
	}
}

// Test Monte Carlo simulation (basic sanity check)
func TestMonteCarloProbability(t *testing.T) {
	hole := []Card{{'H', 'A'}, {'D', 'A'}}
	community := []Card{{'C', 'A'}, {'S', 'K'}, {'H', 'Q'}}

	prob := MonteCarloProbability(hole, community, 2, 100)

	if prob < 0 || prob > 1 {
		t.Errorf("Probability should be between 0 and 1, got %f", prob)
	}

	// With three aces, probability should be reasonably high
	if prob < 0.3 {
		t.Logf("Warning: Probability seems low for three aces: %f", prob)
	}
}

// Test Flush that beats Straight
func TestFlushBeatsStraight(t *testing.T) {
	flushHand := Hand{
		Rank:  5,
		Name:  "Flush",
		Score: 14*10000 + 12*1000,
	}

	straightHand := Hand{
		Rank:  4,
		Name:  "Straight",
		Score: 14,
	}

	winner, _ := CompareHands(flushHand, straightHand)
	if winner != 1 {
		t.Errorf("Flush should beat straight, got winner %d", winner)
	}
}
