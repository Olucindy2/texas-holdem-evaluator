package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestExcelHandEvaluationAndComparisonCases(t *testing.T) {
	f, err := excelize.OpenFile("Texas HoldEm Hand comparison test cases.xlsx")
	if err != nil {
		t.Fatalf("failed to open Excel cases: %v", err)
	}
	defer f.Close()

	rows, err := f.GetRows("Sheet1")
	if err != nil {
		t.Fatalf("failed to read Sheet1 rows: %v", err)
	}

	if len(rows) <= 1 {
		t.Fatalf("Sheet1 does not contain data rows")
	}

	category := ""
	communityCardsRaw := ""
	player1Raw := ""
	player2Raw := ""

	dataRows := 0
	comparisonRows := 0

	for rowNum := 2; rowNum <= len(rows); rowNum++ {
		row := rows[rowNum-1]
		if len(row) == 0 {
			continue
		}

		if v := cleanedCell(row, 0); v != "" {
			category = v
		}
		if v := cleanedCell(row, 1); v != "" {
			communityCardsRaw = v
		}
		if v := cleanedCell(row, 2); v != "" {
			player1Raw = v
		}
		hand1ExpectedRaw := cleanedCell(row, 3)
		if v := cleanedCell(row, 4); v != "" {
			player2Raw = v
		}
		hand2ExpectedRaw := cleanedCell(row, 5)
		comparisonExpected := strings.ToLower(cleanedCell(row, 6))

		if category == "" || communityCardsRaw == "" || hand1ExpectedRaw == "" {
			continue
		}

		communityCards, err := parseCardsList(communityCardsRaw)
		if err != nil {
			t.Fatalf("row %d: invalid community cards %q: %v", rowNum, communityCardsRaw, err)
		}
		if len(communityCards) != 5 {
			t.Fatalf("row %d: expected 5 community cards, got %d (%q)", rowNum, len(communityCards), communityCardsRaw)
		}

		hole1, err := parsePlayerCardsOrFallback(player1Raw, communityCards)
		if err != nil {
			t.Fatalf("row %d: invalid player 1 cards %q: %v", rowNum, player1Raw, err)
		}

		hand1 := EvaluateHand(hole1, communityCards)
		expectedRank, expectedName, err := expectedCategory(category)
		if err != nil {
			t.Fatalf("row %d: unsupported category %q: %v", rowNum, category, err)
		}
		if hand1.Rank != expectedRank {
			t.Fatalf("row %d: hand1 expected rank %d (%s), got %d (%s)", rowNum, expectedRank, expectedName, hand1.Rank, hand1.Name)
		}

		dataRows++

		if hand2ExpectedRaw == "" || comparisonExpected == "" {
			continue
		}

		hole2, err := parsePlayerCardsOrFallback(player2Raw, communityCards)
		if err != nil {
			t.Fatalf("row %d: invalid player 2 cards %q: %v", rowNum, player2Raw, err)
		}

		hand2 := EvaluateHand(hole2, communityCards)
		if hand2.Rank != expectedRank {
			t.Fatalf("row %d: hand2 expected rank %d (%s), got %d (%s)", rowNum, expectedRank, expectedName, hand2.Rank, hand2.Name)
		}

		actualWinner, _ := CompareHands(hand1, hand2)
		expectedWinner, err := expectedWinner(comparisonExpected)
		if err != nil {
			t.Fatalf("row %d: unsupported comparison result %q: %v", rowNum, comparisonExpected, err)
		}
		if actualWinner != expectedWinner {
			t.Fatalf("row %d: expected winner %d from %q, got %d", rowNum, expectedWinner, comparisonExpected, actualWinner)
		}

		comparisonRows++
	}

	if dataRows == 0 {
		t.Fatalf("no evaluation rows were validated from Excel sheet")
	}
	if comparisonRows == 0 {
		t.Fatalf("no comparison rows were validated from Excel sheet")
	}
}

func cleanedCell(row []string, idx int) string {
	if idx >= len(row) {
		return ""
	}
	v := row[idx]
	v = strings.ReplaceAll(v, "\u00a0", " ")
	v = strings.ReplaceAll(v, "\t", " ")
	v = strings.TrimSpace(v)
	return v
}

func parseCardsList(raw string) ([]Card, error) {
	if raw == "" {
		return nil, nil
	}
	tokens := strings.Fields(raw)
	cards := make([]Card, 0, len(tokens))
	for _, token := range tokens {
		card, err := ParseCard(strings.ToUpper(token))
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	return cards, nil
}

func parsePlayerCardsOrFallback(raw string, community []Card) ([]Card, error) {
	if raw == "" || raw == "-" || raw == "–" || raw == "—" {
		return fallbackHoleCards(community), nil
	}
	cards, err := parseCardsList(raw)
	if err != nil {
		return nil, err
	}
	if len(cards) != 2 {
		return nil, fmt.Errorf("expected 2 hole cards, got %d", len(cards))
	}
	return cards, nil
}

func fallbackHoleCards(community []Card) []Card {
	used := map[string]bool{}
	for _, c := range community {
		used[fmt.Sprintf("%c%c", c.Suit, c.Value)] = true
	}

	values := []byte{'2', '3', '4', '5', '6', '7', '8', '9', 'T', 'J', 'Q', 'K', 'A'}
	suits := []byte{'C', 'D', 'H', 'S'}
	fallback := make([]Card, 0, 2)

	for _, suit := range suits {
		for _, value := range values {
			key := fmt.Sprintf("%c%c", suit, value)
			if !used[key] {
				fallback = append(fallback, Card{Suit: suit, Value: value})
				if len(fallback) == 2 {
					return fallback
				}
			}
		}
	}

	return fallback
}

func expectedCategory(category string) (int, string, error) {
	switch strings.ToLower(strings.TrimSpace(category)) {
	case "high card":
		return 0, "High Card", nil
	case "one pair":
		return 1, "Pair", nil
	case "two pairs":
		return 2, "Two Pair", nil
	case "three of a kind":
		return 3, "Three of a Kind", nil
	case "straight":
		return 4, "Straight", nil
	case "flush":
		return 5, "Flush", nil
	case "full house":
		return 6, "Full House", nil
	case "four of a kind":
		return 7, "Four of a Kind", nil
	case "straight flush":
		return 8, "Straight Flush", nil
	case "royal flush":
		return 8, "Royal Flush", nil
	default:
		return -1, "", fmt.Errorf("unknown category")
	}
}

func expectedWinner(result string) (int, error) {
	switch strings.TrimSpace(strings.ToLower(result)) {
	case "hand 1 > hand 2":
		return 1, nil
	case "hand 2 > hand 1":
		return 2, nil
	case "hand 1 = hand 2":
		return 0, nil
	default:
		return -1, fmt.Errorf("unknown result")
	}
}
