class HandEvaluationResponse {
  final String hand;
  final int rank;
  final String name;
  final int score;
  final List<String> cards;
  final String? error;

  HandEvaluationResponse({
    required this.hand,
    required this.rank,
    required this.name,
    required this.score,
    required this.cards,
    this.error,
  });

  factory HandEvaluationResponse.fromJson(Map<String, dynamic> json) {
    return HandEvaluationResponse(
      hand: json['hand'] ?? '',
      rank: json['rank'] ?? 0,
      name: json['name'] ?? 'Unknown',
      score: json['score'] ?? 0,
      cards: List<String>.from(json['cards'] ?? []),
      error: json['error'],
    );
  }
}

class CompareHandsResponse {
  final HandEvaluationResponse hand1;
  final HandEvaluationResponse hand2;
  final int winner; // 1, 2, or 0 for tie
  final String winnerName;
  final String? tieMessage;
  final String? error;

  CompareHandsResponse({
    required this.hand1,
    required this.hand2,
    required this.winner,
    required this.winnerName,
    this.tieMessage,
    this.error,
  });

  factory CompareHandsResponse.fromJson(Map<String, dynamic> json) {
    return CompareHandsResponse(
      hand1: HandEvaluationResponse.fromJson(json['hand1'] ?? {}),
      hand2: HandEvaluationResponse.fromJson(json['hand2'] ?? {}),
      winner: json['winner'] ?? 0,
      winnerName: json['winner_name'] ?? 'Unknown',
      tieMessage: json['tie_message'],
      error: json['error'],
    );
  }
}

class ProbabilityResponse {
  final double probability;
  final int simulations;
  final String? error;

  ProbabilityResponse({
    required this.probability,
    required this.simulations,
    this.error,
  });

  factory ProbabilityResponse.fromJson(Map<String, dynamic> json) {
    return ProbabilityResponse(
      probability: (json['probability'] ?? 0).toDouble(),
      simulations: json['simulations'] ?? 0,
      error: json['error'],
    );
  }

  String get percentageText => '${(probability * 100).toStringAsFixed(2)}%';
}

class HandRank {
  final int rank;
  final String name;

  HandRank({
    required this.rank,
    required this.name,
  });

  factory HandRank.fromJson(Map<String, dynamic> json) {
    return HandRank(
      rank: json['rank'] ?? 0,
      name: json['name'] ?? 'Unknown',
    );
  }
}
