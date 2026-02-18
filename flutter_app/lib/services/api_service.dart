import 'package:http/http.dart' as http;
import 'dart:convert';
import '../models/models.dart';

class ApiService {
  static const String baseUrl = 'http://localhost:8080/api';
  static const Duration timeout = Duration(seconds: 30);

  Future<HandEvaluationResponse> evaluateHand({
    required List<String> holeCards,
    required List<String> communityCards,
  }) async {
    try {
      final response = await http
          .post(
            Uri.parse('$baseUrl/evaluate'),
            headers: {'Content-Type': 'application/json'},
            body: jsonEncode({
              'hole_cards': holeCards,
              'community_cards': communityCards,
            }),
          )
          .timeout(timeout);

      if (response.statusCode == 200) {
        return HandEvaluationResponse.fromJson(jsonDecode(response.body));
      } else {
        throw 'Failed to evaluate hand: ${response.statusCode}';
      }
    } catch (e) {
      throw 'Error evaluating hand: $e';
    }
  }

  Future<CompareHandsResponse> compareHands({
    required List<String> hand1Hole,
    required List<String> hand1Community,
    required List<String> hand2Hole,
    required List<String> hand2Community,
  }) async {
    try {
      final response = await http
          .post(
            Uri.parse('$baseUrl/compare'),
            headers: {'Content-Type': 'application/json'},
            body: jsonEncode({
              'hand1': {
                'hole_cards': hand1Hole,
                'community_cards': hand1Community,
              },
              'hand2': {
                'hole_cards': hand2Hole,
                'community_cards': hand2Community,
              },
            }),
          )
          .timeout(timeout);

      if (response.statusCode == 200) {
        return CompareHandsResponse.fromJson(jsonDecode(response.body));
      } else {
        throw 'Failed to compare hands: ${response.statusCode}';
      }
    } catch (e) {
      throw 'Error comparing hands: $e';
    }
  }

  Future<ProbabilityResponse> calculateProbability({
    required List<String> holeCards,
    required List<String> communityCards,
    required int numPlayers,
    required int simulations,
  }) async {
    try {
      final response = await http
          .post(
            Uri.parse('$baseUrl/probability'),
            headers: {'Content-Type': 'application/json'},
            body: jsonEncode({
              'hole_cards': holeCards,
              'community_cards': communityCards,
              'num_players': numPlayers,
              'simulations': simulations,
            }),
          )
          .timeout(timeout);

      if (response.statusCode == 200) {
        return ProbabilityResponse.fromJson(jsonDecode(response.body));
      } else {
        throw 'Failed to calculate probability: ${response.statusCode}';
      }
    } catch (e) {
      throw 'Error calculating probability: $e';
    }
  }

  Future<List<HandRank>> getHandRanks() async {
    try {
      final response = await http
          .get(Uri.parse('$baseUrl/hand-ranks'))
          .timeout(timeout);

      if (response.statusCode == 200) {
        final List<dynamic> data = jsonDecode(response.body);
        return data.map((e) => HandRank.fromJson(e)).toList();
      } else {
        throw 'Failed to get hand ranks: ${response.statusCode}';
      }
    } catch (e) {
      throw 'Error getting hand ranks: $e';
    }
  }

  Future<bool> healthCheck() async {
    try {
      final response =
          await http.get(Uri.parse('$baseUrl/health')).timeout(timeout);
      return response.statusCode == 200;
    } catch (e) {
      return false;
    }
  }
}
