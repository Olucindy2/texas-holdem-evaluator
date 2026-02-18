# Texas Hold'em Evaluator - Flutter Frontend

A beautiful, cross-platform Flutter application for evaluating Texas Hold'em poker hands with real-time hand comparison and win probability calculation.

## Features

- ✅ **Evaluate Hands**: Analyze your poker hand strength with detailed rankings
- ✅ **Compare Hands**: Side-by-side comparison of two poker hands
- ✅ **Win Probability**: Monte Carlo simulations to calculate your chances of winning
- ✅ **Beautiful UI**: Material Design 3 with smooth animations
- ✅ **Responsive**: Works on mobile (iOS/Android) and web
- ✅ **Real-time**: Instant feedback as you enter cards
- ✅ **Cross-platform**: iOS, Android, and Web support

## Getting Started

### Prerequisites

- Flutter SDK 3.0+ ([Install Flutter](https://flutter.dev/docs/get-started/install))
- Dart 3.0+
- An instance of the Texas Hold'em evaluator backend running (see main README)

### Installation

1. **Navigate to the flutter app directory**
   ```bash
   cd flutter_app
   ```

2. **Install dependencies**
   ```bash
   flutter pub get
   ```

3. **Ensure the backend is running**
   ```bash
   # In a separate terminal from the project root
   ./texas-holdem-evaluator
   # Server should start on http://localhost:8080
   ```

4. **Run the app**

   **For Web:**
   ```bash
   flutter run -d chrome
   ```

   **For Android:**
   ```bash
   flutter run
   ```

   **For iOS:**
   ```bash
   flutter run -d ios
   ```

## Project Structure

```
flutter_app/
├── lib/
│   ├── main.dart                    # App entry point
│   ├── models/
│   │   └── models.dart              # Data models (API responses)
│   ├── services/
│   │   └── api_service.dart         # HTTP API client
│   ├── screens/
│   │   ├── home_screen.dart         # Main screen with tabs
│   │   ├── evaluate_screen.dart     # Hand evaluation screen
│   │   ├── compare_screen.dart      # Hand comparison screen
│   │   └── probability_screen.dart  # Win probability calculator
│   └── widgets/
│       ├── card_input_field.dart    # Custom input field for cards
│       └── result_card.dart         # Custom result display widget
├── pubspec.yaml                     # Package dependencies
└── .gitignore                       # Git ignore file
```

## Usage

### Evaluate Hand

1. Open the app and go to the **"Evaluate Hand"** tab
2. Enter your 2 hole cards (e.g., `HA SK`)
3. Enter 5 community cards (e.g., `HK HQ HJ HT H9`)
4. Tap **"Evaluate Hand"** button
5. View your best hand, rank, and score

### Compare Hands

1. Navigate to the **"Compare Hands"** tab
2. Enter Hand 1's cards (2 hole + 5 community)
3. Enter Hand 2's cards (2 hole + 5 community)
4. Tap **"Compare Hands"** button
5. See which hand wins with detailed information

### Calculate Win Probability

1. Go to **"Win Probability"** tab
2. Enter your 2 hole cards
3. Enter community cards (0, 3, 4, or 5 cards)
4. Adjust number of players (2-10)
5. Set number of simulations (100-10,000)
6. Tap **"Calculate Probability"** button
7. View your win percentage with visual representation

## Card Format

Cards are entered as 2-character codes:
- **Suit**: `H` (Hearts), `D` (Diamonds), `C` (Clubs), `S` (Spades)
- **Value**: `2`-`9`, `T` (10), `J` (Jack), `Q` (Queen), `K` (King), `A` (Ace)

**Examples:**
- `HA` = Heart-Ace
- `S7` = Spade-7
- `CT` = Club-Ten
- `DK` = Diamond-King

## Hand Rankings

The app displays hands ranked 0-8:

| Rank | Hand | Example |
|------|------|---------|
| 8 | Straight Flush / Royal Flush | A♥ K♥ Q♥ J♥ T♥ |
| 7 | Four of a Kind | A♠ A♥ A♦ A♣ K♠ |
| 6 | Full House | K♠ K♥ K♦ Q♠ Q♥ |
| 5 | Flush | 2♠ 4♠ 6♠ 8♠ T♠ |
| 4 | Straight | 5♠ 6♥ 7♦ 8♣ 9♠ |
| 3 | Three of a Kind | 7♠ 7♥ 7♦ 2♠ 3♥ |
| 2 | Two Pair | 9♠ 9♥ 5♦ 5♣ K♠ |
| 1 | Pair | J♠ J♥ 2♦ 4♠ 8♥ |
| 0 | High Card | A♠ K♥ Q♦ J♣ 9♠ |

## Configuration

The API base URL is hardcoded to `http://localhost:8080/api`. To change it:

Edit [lib/services/api_service.dart](lib/services/api_service.dart):

```dart
static const String baseUrl = 'http://your-server:8080/api';
```

## Dependencies

- **http**: For REST API calls
- **provider**: State management
- **google_fonts**: Beautiful typography
- **cupertino_icons**: iOS-style icons
- **flutter**: Core framework

## Building for Production

### Android APK
```bash
flutter build apk --release
```

### iOS IPA
```bash
flutter build ios --release
```

### Web
```bash
flutter build web --release
```

## Troubleshooting

### Connection Error
- Ensure the Go backend server is running on `localhost:8080`
- Check firewall settings to allow local connections
- Verify API endpoints are accessible

### Invalid Card Format
- Cards must be exactly 2 characters: `<Suit><Value>`
- Valid suits: H, D, C, S (uppercase)
- Valid values: 2-9, T, J, Q, K, A (uppercase)
- Example: `HA` ✓ | `Ha` ✗ | `H` ✗

### App Won't Start
- Ensure Flutter SDK is properly installed
- Run `flutter pub get` to install dependencies
- Clear build cache: `flutter clean`
- Rebuild: `flutter pub get && flutter run`

## Performance Tips

- For web, consider using Chrome for best performance
- Limit simulations to 1,000-5,000 for real-time probability calculations
- Close other applications to improve simulation speed

## Contributing

Contributions are welcome! Please follow these steps:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

MIT License - See LICENSE file for details

## Support

For issues, questions, or suggestions, please open an issue on GitHub.

## See Also

- [Backend Documentation](../README.md)
- [Go Backend Source](../)
- [API Endpoints Documentation](../README.md#api-endpoints)
