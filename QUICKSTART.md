# Quick Start Guide - Texas Hold'em Poker Evaluator

Welcome! This guide will get you up and running with the Texas Hold'em poker hand evaluator in minutes.

## What is This?

A complete poker hand evaluation system with:
- **REST API Backend** (Go): Evaluates poker hands, compares hands, calculates win probabilities
- **Web Interface**: Interactive dashboard for testing
- **Flutter Mobile App**: Beautiful cross-platform app (iOS/Android/Web)

## 30-Second Startup

### 1. Start the Backend Server

```bash
cd texas-holdem-evaluator
go build -o texas-holdem-evaluator
./texas-holdem-evaluator
```

You should see:
```
Texas Hold'em Evaluator Server starting on http://localhost:8080
```

### 2. Open the Web Interface

Open your browser and go to: **http://localhost:8080**

You'll see an interactive dashboard with three tabs:
- ✅ **Evaluate Hand** - Find your best 5-card hand
- ✅ **Compare Hands** - See who wins between two hands
- ✅ **Win Probability** - Calculate your winning chances

### 3. Try an Example

**Evaluate your cards:**
- Hole Cards: `HA SK`
- Community Cards: `HK HQ HJ HT H9`
- Click "Evaluate Hand" → **Result: Royal Flush!**

## Running Locally

### Prerequisites
- Go 1.25+ (for backend)
- Flutter 3.0+ (optional, for mobile app)

### Backend Only

```bash
# Build
go build -o texas-holdem-evaluator

# Run
./texas-holdem-evaluator

# Test endpoints (PowerShell)
$body = @{hole_cards=@("HA","SK"); community_cards=@("HK","HQ","HJ","HT","H9")} | ConvertTo-Json
Invoke-WebRequest -Uri "http://localhost:8080/api/evaluate" -Method Post -ContentType "application/json" -Body $body -UseBasicParsing
```

### Flutter Mobile App

```bash
cd flutter_app

# Web
flutter run -d chrome

# Android
flutter run

# iOS
flutter run -d ios
```

## API Usage

### 1. Evaluate a Hand
```bash
POST /api/evaluate
{
  "hole_cards": ["HA", "SK"],
  "community_cards": ["HK", "HQ", "HJ", "HT", "H9"]
}
```

Response:
```json
{
  "rank": 8,
  "name": "Royal Flush",
  "score": 14,
  "cards": ["HA", "HK", "HQ", "HJ", "HT"]
}
```

### 2. Compare Two Hands
```bash
POST /api/compare
{
  "hand1": {
    "hole_cards": ["HA", "SK"],
    "community_cards": ["HK", "HQ", "HJ", "HT", "H9"]
  },
  "hand2": {
    "hole_cards": ["DA", "DK"],
    "community_cards": ["HK", "HQ", "HJ", "HT", "H9"]
  }
}
```

### 3. Calculate Win Probability
```bash
POST /api/probability
{
  "hole_cards": ["HA", "SK"],
  "community_cards": ["HK", "HQ"],
  "num_players": 4,
  "simulations": 5000
}
```

Response:
```json
{
  "probability": 0.8342,
  "simulations": 5000
}
```

## Card Format

Cards are 2-character strings:

| Suit | Card |
|------|------|
| H | Hearts |
| D | Diamonds |
| C | Clubs |
| S | Spades |

| Value | Card |
|-------|------|
| 2-9 | Number cards |
| T | 10 |
| J | Jack |
| Q | Queen |
| K | King |
| A | Ace |

**Examples:**
- `HA` = Heart-Ace
- `S7` = Spade-7
- `CT` = Club-Ten
- `DK` = Diamond-King

## Hand Rankings

```
8 ♠ Royal Flush / Straight Flush
7 ♠ Four of a Kind
6 ♠ Full House
5 ♠ Flush
4 ♠ Straight
3 ♠ Three of a Kind
2 ♠ Two Pair
1 ♠ Pair
0 ♠ High Card
```

## Folder Structure

```
texas-holdem-evaluator/
├── *.go             ← Backend code
├── go.mod           ← Go dependencies
├── main.go          ← Server entry point
├── hand_test.go     ← Unit tests
├── public/
│   └── index.html   ← Web dashboard
└── flutter_app/     ← Mobile/web app
    └── lib/         ← Flutter source code
```

## Running Tests

```bash
go test -v
```

Expected output:
```
✅ TestParseCard
✅ TestCardValue
✅ TestRoyalFlush
✅ TestFourOfAKind
... (and more)

PASS
```

## Troubleshooting

### Server won't start
- Check if port 8080 is available
- Run: `netstat -ano | findstr :8080` (Windows)
- Kill existing process if needed

### "Connection refused" error
- Make sure backend is running on `localhost:8080`
- Check firewall settings

### Flutter app can't connect
- Ensure backend is running
- Check API URL in `flutter_app/lib/services/api_service.dart`
- For Android emulator, use `http://10.0.2.2:8080` instead of `localhost`

## Next Steps

1. **Explore the API**: Try all endpoints at http://localhost:8080
2. **Run the Flutter app**: `cd flutter_app && flutter run -d chrome`
3. **Read the docs**: See [README.md](README.md) for detailed documentation
4. **Deploy**: Build for production with `go build -ldflags="-s -w"`

## Deploy to Google Cloud Run (Public URL)

This project uses **Go + REST** and serves the homepage from the same backend, so one Cloud Run URL works for both UI and API.

### 1. Prerequisites
- Install and login to Google Cloud CLI (`gcloud auth login`)
- Select your project:

```bash
gcloud config set project YOUR_PROJECT_ID
```

### 2. Enable required services (one-time)

```bash
gcloud services enable run.googleapis.com cloudbuild.googleapis.com artifactregistry.googleapis.com
```

### 3. Build and deploy from source

```bash
gcloud run deploy texas-holdem-evaluator \
  --source . \
  --region us-central1 \
  --allow-unauthenticated
```

### 4. Get the public URL to share

```bash
gcloud run services describe texas-holdem-evaluator \
  --region us-central1 \
  --format='value(status.url)'
```

Open that URL in a browser. Your professor will see the homepage, and all hand-evaluation/hand-comparison calls will work via the same domain.

### 5. Run tests before sharing URL

```bash
go test -v
```

This includes spreadsheet-driven regression tests from `Texas HoldEm Hand comparison test cases.xlsx`.

## Example Use Cases

### Real-time Hand Analysis
```go
// Your code can call the API directly
hand := evaluateHand(holeCards, communityCards)
```

### Poker Game App
Use the Flutter frontend as a starting point for your poker application.

### Probability Calculator
Use Monte Carlo to calculate odds for game analysis.

## Performance

- Hand evaluation: ~1-2ms per hand
- Hand comparison: ~2-3ms
- Monte Carlo (1000 sims): ~200-300ms
- Can process 1000+ hands/second

## Questions?

- Read the full [README.md](README.md)
- Check [Go backend docs](README.md)
- See [Flutter app docs](flutter_app/README.md)

## License

MIT - Use freely and modify as needed!

---

**Ready?** Run `./texas-holdem-evaluator` and open http://localhost:8080! 🎰
