package main

import (
	"fmt"
	"sort"
	"strings"
)

// Card represents a poker card
type Card struct {
	Suit  byte // H, D, C, S
	Value byte // 2-9, T (10), J, Q, K, A
}

// Hand represents a poker hand and its rank
type Hand struct {
	Cards []Card
	Rank  int    // 0-8: high card, pair, two pair, three of a kind, straight, flush, full house, four of a kind, straight flush, royal flush
	Name  string // Human readable name
	Score int    // Tiebreaker score
}

// ParseCard parses a card string (e.g., "HA", "S7", "CT")
func ParseCard(s string) (Card, error) {
	if len(s) != 2 {
		return Card{}, fmt.Errorf("invalid card format: %s", s)
	}
	suit := toUpperByte(s[0])
	value := toUpperByte(s[1])
	if !isValidSuit(suit) || !isValidValue(value) {
		return Card{}, fmt.Errorf("invalid card value: %s", s)
	}
	return Card{
		Suit:  suit,
		Value: value,
	}, nil
}

// CardValue returns numeric value of card (2-14: 2-10=2-10, T=10, J=11, Q=12, K=13, A=14)
func CardValue(v byte) int {
	switch v {
	case '2', '3', '4', '5', '6', '7', '8', '9':
		return int(v - '0')
	case 'T':
		return 10
	case 'J':
		return 11
	case 'Q':
		return 12
	case 'K':
		return 13
	case 'A':
		return 14
	}
	return 0
}

// EvaluateHand evaluates best 5-card hand from 7 cards (2 hole + 5 community)
func EvaluateHand(holeCards []Card, communityCards []Card) Hand {
	allCards := append(holeCards, communityCards...)

	// Generate all 5-card combinations from 7 cards
	best := Hand{Rank: -1, Score: -1}
	combinations := generateCombinations(allCards, 5)

	for _, combo := range combinations {
		hand := evaluateFiveCardHand(combo)
		if hand.Rank > best.Rank || (hand.Rank == best.Rank && hand.Score > best.Score) {
			best = hand
		}
	}

	return best
}

// evaluateFiveCardHand evaluates a specific 5-card hand
func evaluateFiveCardHand(cards []Card) Hand {
	hand := Hand{Cards: cards}

	// Check for flushes
	if isFlush(cards) {
		if straightHigh, ok := getStraightHighCard(cards); ok {
			highCard := straightHigh
			if highCard == 14 { // Ace-high straight flush (Royal flush)
				hand.Rank = 8
				hand.Name = "Royal Flush"
				hand.Score = 14
			} else {
				hand.Rank = 8
				hand.Name = "Straight Flush"
				hand.Score = highCard
			}
			return hand
		}
		hand.Rank = 5
		hand.Name = "Flush"
		hand.Score = getFlushScore(cards)
		return hand
	}

	// Check for straights
	if straightHigh, ok := getStraightHighCard(cards); ok {
		hand.Rank = 4
		hand.Name = "Straight"
		hand.Score = straightHigh
		return hand
	}

	// Check for pairs, three of a kind, four of a kind
	counts := countValues(cards)

	// Sort by count then by value
	type kv struct {
		value int
		count int
	}
	var pairs []kv
	for val, count := range counts {
		pairs = append(pairs, kv{val, count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].value > pairs[j].value
	})

	if pairs[0].count == 4 {
		hand.Rank = 7
		hand.Name = "Four of a Kind"
		hand.Score = pairs[0].value*1000 + pairs[1].value
		return hand
	}

	if pairs[0].count == 3 && pairs[1].count == 2 {
		hand.Rank = 6
		hand.Name = "Full House"
		hand.Score = pairs[0].value*1000 + pairs[1].value
		return hand
	}

	if pairs[0].count == 3 {
		hand.Rank = 3
		hand.Name = "Three of a Kind"
		score := pairs[0].value * 1000
		for i := 1; i < len(pairs); i++ {
			score = score*100 + pairs[i].value
		}
		hand.Score = score
		return hand
	}

	if pairs[0].count == 2 && pairs[1].count == 2 {
		hand.Rank = 2
		hand.Name = "Two Pair"
		score := pairs[0].value*100 + pairs[1].value
		hand.Score = score*100 + pairs[2].value
		return hand
	}

	if pairs[0].count == 2 {
		hand.Rank = 1
		hand.Name = "Pair"
		score := pairs[0].value * 10000
		for i := 1; i < len(pairs); i++ {
			score = score*100 + pairs[i].value
		}
		hand.Score = score
		return hand
	}

	hand.Rank = 0
	hand.Name = "High Card"
	hand.Score = getHighCardScore(cards)
	return hand
}

// Helper functions
func isFlush(cards []Card) bool {
	suit := cards[0].Suit
	for _, c := range cards {
		if c.Suit != suit {
			return false
		}
	}
	return true
}

func isStraight(cards []Card) bool {
	_, ok := getStraightHighCard(cards)
	return ok
}

func getStraightHighCard(cards []Card) (int, bool) {
	values := make([]int, len(cards))
	for i, c := range cards {
		values[i] = CardValue(c.Value)
	}
	sort.Ints(values)

	if len(values) != 5 {
		return 0, false
	}

	for i := 1; i < len(values); i++ {
		if values[i] == values[i-1] {
			return 0, false
		}
	}

	// Check for regular straight
	if values[4]-values[0] == 4 {
		return values[4], true
	}

	// Check for A-2-3-4-5 (wheel)
	if values[0] == 2 && values[1] == 3 && values[2] == 4 && values[3] == 5 && values[4] == 14 {
		return 5, true
	}

	return 0, false
}

func getHighCard(cards []Card) int {
	maxVal := 0
	for _, c := range cards {
		val := CardValue(c.Value)
		if val > maxVal {
			maxVal = val
		}
	}
	return maxVal
}

func getFlushScore(cards []Card) int {
	if len(cards) != 5 {
		return 0
	}
	values := make([]int, len(cards))
	for i, c := range cards {
		values[i] = CardValue(c.Value)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(values)))
	return values[0]*10000 + values[1]*1000 + values[2]*100 + values[3]*10 + values[4]
}

func getHighCardScore(cards []Card) int {
	if len(cards) < 5 {
		return 0
	}
	values := make([]int, len(cards))
	for i, c := range cards {
		values[i] = CardValue(c.Value)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(values)))
	return values[0]*10000 + values[1]*1000 + values[2]*100 + values[3]*10 + values[4]
}

func countValues(cards []Card) map[int]int {
	counts := make(map[int]int)
	for _, c := range cards {
		val := CardValue(c.Value)
		counts[val]++
	}
	return counts
}

func toUpperByte(b byte) byte {
	if b >= 'a' && b <= 'z' {
		return b - ('a' - 'A')
	}
	return b
}

func isValidSuit(suit byte) bool {
	switch suit {
	case 'H', 'D', 'C', 'S':
		return true
	default:
		return false
	}
}

func isValidValue(value byte) bool {
	switch value {
	case '2', '3', '4', '5', '6', '7', '8', '9', 'T', 'J', 'Q', 'K', 'A':
		return true
	default:
		return false
	}
}

func generateCombinations(cards []Card, n int) [][]Card {
	if n == 0 {
		// We've selected all needed cards
		return [][]Card{{}}
	}
	if len(cards) == 0 {
		// No more cards but still need to select some
		return [][]Card{}
	}
	if n > len(cards) {
		// Not enough cards left
		return [][]Card{}
	}

	var result [][]Card

	// Include current card
	rest := generateCombinations(cards[1:], n-1)
	for _, combo := range rest {
		newCombo := append([]Card{cards[0]}, combo...)
		result = append(result, newCombo)
	}

	// Exclude current card
	rest = generateCombinations(cards[1:], n)
	result = append(result, rest...)

	return result
}

// CompareHands compares two hands and returns winner (1 or 2) and tie status
func CompareHands(hand1, hand2 Hand) (int, string) {
	if hand1.Rank > hand2.Rank {
		return 1, ""
	}
	if hand2.Rank > hand1.Rank {
		return 2, ""
	}

	// Same rank, compare scores
	if hand1.Score > hand2.Score {
		return 1, ""
	}
	if hand2.Score > hand1.Score {
		return 2, ""
	}

	return 0, "Tie"
}

// String representation of Hand
func (h Hand) String() string {
	cardStr := make([]string, len(h.Cards))
	for i, c := range h.Cards {
		cardStr[i] = fmt.Sprintf("%c%c", c.Suit, c.Value)
	}
	return fmt.Sprintf("%s (%s)", strings.Join(cardStr, " "), h.Name)
}
