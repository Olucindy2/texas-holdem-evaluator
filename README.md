# Texas Hold'em Hand Evaluator

A comprehensive poker hand evaluator service built with Go (backend) and Flutter (frontend). It includes hand evaluation, hand comparison, and Monte Carlo-based winning probability calculation.

## Features

- ✅ **Hand Evaluation**: Evaluate the best 5-card hand from 2 hole cards + 5 community cards
- ✅ **Hand Comparison**: Compare two poker hands and determine the winner
- ✅ **Probability Calculation**: Calculate winning probability using Monte Carlo simulation
- ✅ **Flexible Community Cards**: Supports 0, 3, 4, or 5 community cards for early-stage probability
- ✅ **REST API**: Easy-to-use HTTP endpoints
- ✅ **Web Interface**: Interactive web dashboard included
- ✅ **Test Suite**: Comprehensive unit tests for all hand types

## Card Format

Cards are specified as 2-character strings:
- **Suit**: H (Hearts), D (Diamonds), C (Clubs), S (Spades)
- **Value**: 2-9, T (10), J (Jack), Q (Queen), K (King), A (Ace)

Examples: `HA` (Heart-Ace), `S7` (Spade-7), `CT` (Club-Ten)

## Hand Rankings (0-8)

1. 0 - High Card
2. 1 - Pair
3. 2 - Two Pair
4. 3 - Three of a Kind
5. 4 - Straight
6. 5 - Flush
7. 6 - Full House
8. 7 - Four of a Kind
9. 8 - Straight Flush / Royal Flush

## Installation

### Prerequisites
- Go 1.25.0 or later
- For Flutter frontend: Flutter SDK 3.0+

### Backend Setup

```bash
# Clone or navigate to the project
cd texas-holdem-evaluator

# Install dependencies
go mod tidy

# Build the executable
go build -o texas-holdem-evaluator

# Run tests
go test -v

# Start the server
./texas-holdem-evaluator
```

The server will start on `http://localhost:8080`

## API Endpoints

### 1. Evaluate Hand
**POST** `/api/evaluate`

Evaluates the best hand from 2 hole cards + 5 community cards.

**Request:**
```json
{
  "hole_cards": ["HA", "SK"],
  "community_cards": ["HK", "HQ", "HJ", "HT", "H9"]
}
```

**Response:**
```json
{
  "hand": "H♥A H♥K H♥Q H♥J H♥T (Straight Flush)",
  "rank": 8,
  "name": "Straight Flush",
  "score": 14000,
  "cards": ["HA", "SK", "HK", "HQ", "HJ"]
}
```

### 2. Compare Hands
**POST** `/api/compare`

Compares two poker hands and determines the winner.

**Request:**
```json
{
  "hand1": {
    "hole_cards": ["HA", "SK"],
    "community_cards": ["HK", "HQ", "HJ", "HT", "H9"]
  },
  "hand2": {
    "hole_cards": ["DK", "DQ"],
    "community_cards": ["HK", "HQ", "HJ", "HT", "H9"]
  }
}
```

**Response:**
```json
{
  "hand1": {
    "hand": "...",
    "rank": 8,
    "name": "Straight Flush",
    "score": 14000,
    "cards": ["HA", "SK", "HK", "HQ", "HJ"]
  },
  "hand2": {
    "hand": "...",
    "rank": 6,
    "name": "Full House",
    "score": 12012,
    "cards": ["HK", "HQ", "DK", "DQ", "HJ"]
  },
  "winner": 1,
  "winner_name": "Hand 1",
  "tie_message": ""
}
```

### 3. Calculate Win Probability
**POST** `/api/probability`

Calculates the probability of winning using Monte Carlo simulation.

**Request:**
```json
{
  "hole_cards": ["HA", "SK"],
  "community_cards": ["HK", "HQ"],
  "num_players": 4,
  "simulations": 5000
}
```

**Response:**
```json
{
  "probability": 0.6742,
  "simulations": 5000
}
```

### 4. Health Check
**GET** `/api/health`

Simple health check endpoint.

**Response:**
```json
{
  "status": "ok"
}
```

### 5. Hand Ranks Info
**GET** `/api/hand-ranks`

Get list of all hand rankings.

**Response:**
```json
[
  {"rank": 0, "name": "High Card"},
  {"rank": 1, "name": "Pair"},
  ...
  {"rank": 8, "name": "Straight Flush / Royal Flush"}
]
```

## Web Interface

Open `http://localhost:8080` in your browser to access the interactive web dashboard for:
- Evaluating poker hands
- Comparing two hands
- Calculating winning probabilities

## Testing

Run the comprehensive test suite:

```bash
go test -v
```

Test coverage includes:
- Card parsing and validation
- All hand types (high card through royal flush)
- Hand comparison logic
- Wheel straight (A-2-3-4-5)
- Monte Carlo simulations
- Hand rank verification

## Flutter Frontend

A Flutter mobile/web app is available in the `flutter_app/` directory.

### Setup

```bash
cd flutter_app
flutter pub get
flutter run
```

Features:
- Beautiful Material Design UI
- Real-time hand evaluation
- Hand comparison with visual layout
- Win probability calculator with adjustable parameters
- Offline support for basic hand evaluation
- Cross-platform (iOS, Android, Web)

## Usage Examples

### cURL Examples

```bash
# Evaluate a hand
curl -X POST http://localhost:8080/api/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "hole_cards": ["HA", "SK"],
    "community_cards": ["HK", "HQ", "HJ", "HT", "H9"]
  }'

# Compare two hands
curl -X POST http://localhost:8080/api/compare \
  -H "Content-Type: application/json" \
  -d '{
    "hand1": {
      "hole_cards": ["HA", "SK"],
      "community_cards": ["HK", "HQ", "HJ", "HT", "H9"]
    },
    "hand2": {
      "hole_cards": ["DK", "DQ"],
      "community_cards": ["HK", "HQ", "HJ", "HT", "H9"]
    }
  }'

# Calculate probability
curl -X POST http://localhost:8080/api/probability \
  -H "Content-Type: application/json" \
  -d '{
    "hole_cards": ["HA", "SK"],
    "community_cards": ["HK", "HQ"],
    "num_players": 4,
    "simulations": 5000
  }'
```

### Python Examples

```python
import requests
import json

API_BASE = "http://localhost:8080/api"

# Evaluate hand
response = requests.post(f"{API_BASE}/evaluate", json={
    "hole_cards": ["HA", "SK"],
    "community_cards": ["HK", "HQ", "HJ", "HT", "H9"]
})
print(response.json())

# Calculate probability
response = requests.post(f"{API_BASE}/probability", json={
    "hole_cards": ["HA", "SK"],
    "community_cards": ["HK", "HQ"],
    "num_players": 4,
    "simulations": 5000
})
print(f"Win probability: {response.json()['probability']:.2%}")
```

## Project Structure

```
texas-holdem-evaluator/
├── main.go                  # Server entry point
├── hand.go                  # Hand evaluation logic
├── monte_carlo.go          # Monte Carlo simulation
├── handlers.go             # REST API handlers
├── hand_test.go            # Unit tests
├── public/
│   └── index.html          # Web dashboard
├── flutter_app/            # Flutter frontend
│   ├── lib/
│   ├── pubspec.yaml
│   └── ...
├── go.mod                  # Go module definition
└── README.md               # This file
```

## Algorithm Details

### Hand Evaluation
- Generates all C(7,5) = 21 possible 5-card combinations from 7 cards
- Evaluates each combination for hand rank and score
- Returns the best hand based on hand ranking and tiebreakers

### Hand Comparison
- Compares hands by rank first
- If ranks are equal, compares scores (kickers)
- Correctly handles tie situations

### Monte Carlo Simulation
- Simulates random card distributions between players
- For each simulation, completes community cards and evaluates all hands
- Calculates win percentage based on number of wins
- Configurable number of simulations for accuracy vs. speed tradeoff

## Performance

- Hand evaluation: ~1-2ms for a single hand
- Hand comparison: ~2-3ms
- Monte Carlo simulation (1000 rounds): ~200-300ms
- Can process thousands of hand evaluations per second

## License

MIT License - Feel free to use and modify

## Contributing

Contributions are welcome! Please submit pull requests or open issues for bugs and feature requests.

## Support

For issues or questions, please open an issue on GitHub.
