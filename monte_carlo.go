package main

import (
	"math/rand"
	"time"
)

// MonteCarloProbability calculates winning probability using Monte Carlo simulation
func MonteCarloProbability(holeCards []Card, communityCards []Card, numPlayers int, simulations int) float64 {
	if simulations <= 0 {
		simulations = 1000
	}
	
	wins := 0
	deck := createDeck()
	usedCards := make(map[string]bool)
	
	// Mark used cards
	for _, c := range holeCards {
		usedCards[string(c.Suit)+string(c.Value)] = true
	}
	for _, c := range communityCards {
		usedCards[string(c.Suit)+string(c.Value)] = true
	}
	
	rand.Seed(time.Now().UnixNano())
	
	for i := 0; i < simulations; i++ {
		// Get available cards
		availableCards := []Card{}
		for _, c := range deck {
			if !usedCards[string(c.Suit)+string(c.Value)] {
				availableCards = append(availableCards, c)
			}
		}
		
		// Complete community cards
		communityNeeded := 5 - len(communityCards)
		randomizedCards := make([]Card, len(availableCards))
		copy(randomizedCards, availableCards)
		shuffle(randomizedCards)
		
		completedCommunity := append(communityCards, randomizedCards[:communityNeeded]...)
		
		// Evaluate our hand
		ourHand := EvaluateHand(holeCards, completedCommunity)
		
		// Simulate opponent hands and check if we win
		startIdx := communityNeeded
		wonAgainstAll := true
		
		for j := 0; j < numPlayers-1; j++ {
			// Get opponent hole cards
			if startIdx+2 > len(randomizedCards) {
				wonAgainstAll = false
				break
			}
			
			oppHole := []Card{randomizedCards[startIdx], randomizedCards[startIdx+1]}
			startIdx += 2
			
			oppHand := EvaluateHand(oppHole, completedCommunity)
			
			winner, _ := CompareHands(ourHand, oppHand)
			if winner != 1 {
				wonAgainstAll = false
				break
			}
		}
		
		if wonAgainstAll {
			wins++
		}
	}
	
	return float64(wins) / float64(simulations)
}

// createDeck creates a full deck of 52 cards
func createDeck() []Card {
	suits := []byte{'H', 'D', 'C', 'S'}
	values := []byte{'2', '3', '4', '5', '6', '7', '8', '9', 'T', 'J', 'Q', 'K', 'A'}
	
	var deck []Card
	for _, suit := range suits {
		for _, value := range values {
			deck = append(deck, Card{Suit: suit, Value: value})
		}
	}
	return deck
}

// shuffle shuffles a slice of cards
func shuffle(cards []Card) {
	for i := len(cards) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		cards[i], cards[j] = cards[j], cards[i]
	}
}
