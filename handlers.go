package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Request/Response types
type EvaluateHandRequest struct {
	HoleCards      []string `json:"hole_cards"`      // 2 cards
	CommunityCards []string `json:"community_cards"` // 5 cards
}

type EvaluateHandResponse struct {
	Hand   string `json:"hand"`
	Rank   int    `json:"rank"` // 0-8
	Name   string `json:"name"`
	Score  int    `json:"score"`
	Cards  []string `json:"cards"`
	Error  string `json:"error,omitempty"`
}

type CompareHandsRequest struct {
	Hand1 EvaluateHandRequest `json:"hand1"`
	Hand2 EvaluateHandRequest `json:"hand2"`
}

type CompareHandsResponse struct {
	Hand1       EvaluateHandResponse `json:"hand1"`
	Hand2       EvaluateHandResponse `json:"hand2"`
	Winner      int    `json:"winner"` // 1 or 2, 0 for tie
	WinnerName  string `json:"winner_name"`
	TieMessage  string `json:"tie_message,omitempty"`
	Error       string `json:"error,omitempty"`
}

type ProbabilityRequest struct {
	HoleCards      []string `json:"hole_cards"`      // 2 cards
	CommunityCards []string `json:"community_cards"` // 0, 3, 4, or 5 cards
	NumPlayers     int      `json:"num_players"`
	Simulations    int      `json:"simulations"` // Number of Monte Carlo simulations
}

type ProbabilityResponse struct {
	Probability float64 `json:"probability"`
	Simulations int     `json:"simulations"`
	Error       string  `json:"error,omitempty"`
}

// ParseCards converts string slice to Card slice
func ParseCards(cardStrings []string) ([]Card, error) {
	var cards []Card
	for _, s := range cardStrings {
		card, err := ParseCard(s)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	return cards, nil
}

// HandlerEvaluate handles POST /api/evaluate
func HandlerEvaluate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var req EvaluateHandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(EvaluateHandResponse{
			Error: "Invalid request: " + err.Error(),
		})
		return
	}
	
	// Validate inputs
	if len(req.HoleCards) != 2 {
		json.NewEncoder(w).Encode(EvaluateHandResponse{
			Error: "Must provide exactly 2 hole cards",
		})
		return
	}
	if len(req.CommunityCards) != 5 {
		json.NewEncoder(w).Encode(EvaluateHandResponse{
			Error: "Must provide exactly 5 community cards",
		})
		return
	}
	
	holeCards, err := ParseCards(req.HoleCards)
	if err != nil {
		json.NewEncoder(w).Encode(EvaluateHandResponse{
			Error: "Invalid card format: " + err.Error(),
		})
		return
	}
	
	communityCards, err := ParseCards(req.CommunityCards)
	if err != nil {
		json.NewEncoder(w).Encode(EvaluateHandResponse{
			Error: "Invalid card format: " + err.Error(),
		})
		return
	}
	
	hand := EvaluateHand(holeCards, communityCards)
	
	cards := make([]string, len(hand.Cards))
	for i, c := range hand.Cards {
		cards[i] = fmt.Sprintf("%c%c", c.Suit, c.Value)
	}
	
	json.NewEncoder(w).Encode(EvaluateHandResponse{
		Hand:  hand.String(),
		Rank:  hand.Rank,
		Name:  hand.Name,
		Score: hand.Score,
		Cards: cards,
	})
}

// HandlerCompare handles POST /api/compare
func HandlerCompare(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var req CompareHandsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(CompareHandsResponse{
			Error: "Invalid request: " + err.Error(),
		})
		return
	}
	
	// Parse hand 1
	if len(req.Hand1.HoleCards) != 2 || len(req.Hand1.CommunityCards) != 5 {
		json.NewEncoder(w).Encode(CompareHandsResponse{
			Error: "Hand 1: Must provide exactly 2 hole cards and 5 community cards",
		})
		return
	}
	
	holeCards1, err := ParseCards(req.Hand1.HoleCards)
	if err != nil {
		json.NewEncoder(w).Encode(CompareHandsResponse{
			Error: "Hand 1: Invalid card format: " + err.Error(),
		})
		return
	}
	
	communityCards1, err := ParseCards(req.Hand1.CommunityCards)
	if err != nil {
		json.NewEncoder(w).Encode(CompareHandsResponse{
			Error: "Hand 1: Invalid card format: " + err.Error(),
		})
		return
	}
	
	// Parse hand 2
	if len(req.Hand2.HoleCards) != 2 || len(req.Hand2.CommunityCards) != 5 {
		json.NewEncoder(w).Encode(CompareHandsResponse{
			Error: "Hand 2: Must provide exactly 2 hole cards and 5 community cards",
		})
		return
	}
	
	holeCards2, err := ParseCards(req.Hand2.HoleCards)
	if err != nil {
		json.NewEncoder(w).Encode(CompareHandsResponse{
			Error: "Hand 2: Invalid card format: " + err.Error(),
		})
		return
	}
	
	communityCards2, err := ParseCards(req.Hand2.CommunityCards)
	if err != nil {
		json.NewEncoder(w).Encode(CompareHandsResponse{
			Error: "Hand 2: Invalid card format: " + err.Error(),
		})
		return
	}
	
	hand1 := EvaluateHand(holeCards1, communityCards1)
	hand2 := EvaluateHand(holeCards2, communityCards2)
	
	cards1 := make([]string, len(hand1.Cards))
	for i, c := range hand1.Cards {
		cards1[i] = fmt.Sprintf("%c%c", c.Suit, c.Value)
	}
	
	cards2 := make([]string, len(hand2.Cards))
	for i, c := range hand2.Cards {
		cards2[i] = fmt.Sprintf("%c%c", c.Suit, c.Value)
	}
	
	winner, tieMsg := CompareHands(hand1, hand2)
	
	winnerName := ""
	if winner == 1 {
		winnerName = "Hand 1"
	} else if winner == 2 {
		winnerName = "Hand 2"
	} else {
		winnerName = "Tie"
	}
	
	json.NewEncoder(w).Encode(CompareHandsResponse{
		Hand1: EvaluateHandResponse{
			Hand:  hand1.String(),
			Rank:  hand1.Rank,
			Name:  hand1.Name,
			Score: hand1.Score,
			Cards: cards1,
		},
		Hand2: EvaluateHandResponse{
			Hand:  hand2.String(),
			Rank:  hand2.Rank,
			Name:  hand2.Name,
			Score: hand2.Score,
			Cards: cards2,
		},
		Winner:     winner,
		WinnerName: winnerName,
		TieMessage: tieMsg,
	})
}

// HandlerProbability handles POST /api/probability
func HandlerProbability(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var req ProbabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(ProbabilityResponse{
			Error: "Invalid request: " + err.Error(),
		})
		return
	}
	
	// Validate inputs
	if len(req.HoleCards) != 2 {
		json.NewEncoder(w).Encode(ProbabilityResponse{
			Error: "Must provide exactly 2 hole cards",
		})
		return
	}
	
	validCommunityCardCounts := map[int]bool{0: true, 3: true, 4: true, 5: true}
	if !validCommunityCardCounts[len(req.CommunityCards)] {
		json.NewEncoder(w).Encode(ProbabilityResponse{
			Error: "Must provide 0, 3, 4, or 5 community cards",
		})
		return
	}
	
	if req.NumPlayers < 2 || req.NumPlayers > 10 {
		json.NewEncoder(w).Encode(ProbabilityResponse{
			Error: "Number of players must be between 2 and 10",
		})
		return
	}
	
	holeCards, err := ParseCards(req.HoleCards)
	if err != nil {
		json.NewEncoder(w).Encode(ProbabilityResponse{
			Error: "Invalid card format: " + err.Error(),
		})
		return
	}
	
	communityCards, err := ParseCards(req.CommunityCards)
	if err != nil {
		json.NewEncoder(w).Encode(ProbabilityResponse{
			Error: "Invalid card format: " + err.Error(),
		})
		return
	}
	
	probability := MonteCarloProbability(holeCards, communityCards, req.NumPlayers, req.Simulations)
	if req.Simulations == 0 {
		req.Simulations = 1000
	}
	
	json.NewEncoder(w).Encode(ProbabilityResponse{
		Probability: probability,
		Simulations: req.Simulations,
	})
}

// HandlerHealth handles GET /api/health
func HandlerHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// HandlerRankInfo handles GET /api/hand-ranks
func HandlerRankInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	ranks := []map[string]interface{}{
		{"rank": 0, "name": "High Card"},
		{"rank": 1, "name": "Pair"},
		{"rank": 2, "name": "Two Pair"},
		{"rank": 3, "name": "Three of a Kind"},
		{"rank": 4, "name": "Straight"},
		{"rank": 5, "name": "Flush"},
		{"rank": 6, "name": "Full House"},
		{"rank": 7, "name": "Four of a Kind"},
		{"rank": 8, "name": "Straight Flush / Royal Flush"},
	}
	json.NewEncoder(w).Encode(ranks)
}

// EnableCORS outputs middleware to enable CORS
func EnableCORS(w *http.ResponseWriter) {
	(*w).Header().Set("Access-Control-Allow-Origin", "*")
	(*w).Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	(*w).Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// CORSMiddleware wraps handlers with CORS support
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		EnableCORS(&w)
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

// LoggingMiddleware logs requests
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[%s] %s %s\n", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}
