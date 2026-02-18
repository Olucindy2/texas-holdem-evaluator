import 'package:flutter/material.dart';
import '../models/models.dart';

class ResultCard extends StatelessWidget {
  final HandEvaluationResponse result;

  const ResultCard({Key? key, required this.result}) : super(key: key);

  Color _getRankColor(int rank) {
    switch (rank) {
      case 8: // Straight Flush / Royal Flush
        return Colors.red.shade600;
      case 7: // Four of a Kind
        return Colors.orange.shade600;
      case 6: // Full House
        return Colors.amber.shade600;
      case 5: // Flush
        return Colors.blue.shade600;
      case 4: // Straight
        return Colors.green.shade600;
      case 3: // Three of a Kind
        return Colors.purple.shade600;
      case 2: // Two Pair
        return Colors.indigo.shade600;
      case 1: // Pair
        return Colors.cyan.shade600;
      default: // High Card
        return Colors.grey.shade600;
    }
  }

  String _getRankDescription(int rank) {
    switch (rank) {
      case 8:
        return 'BEST';
      case 7:
        return 'EXCELLENT';
      case 6:
        return 'GREAT';
      case 5:
        return 'VERY GOOD';
      case 4:
        return 'GOOD';
      case 3:
        return 'DECENT';
      case 2:
        return 'OK';
      case 1:
        return 'FAIR';
      default:
        return 'BASIC';
    }
  }

  @override
  Widget build(BuildContext context) {
    final rankColor = _getRankColor(result.rank);
    final rankDesc = _getRankDescription(result.rank);

    return Card(
      elevation: 2,
      child: Container(
        decoration: BoxDecoration(
          borderRadius: BorderRadius.circular(12),
          gradient: LinearGradient(
            begin: Alignment.topLeft,
            end: Alignment.bottomRight,
            colors: [
              rankColor.withOpacity(0.1),
              rankColor.withOpacity(0.05),
            ],
          ),
        ),
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          result.name,
                          style:
                              Theme.of(context).textTheme.headlineSmall?.copyWith(
                                    fontWeight: FontWeight.bold,
                                    color: rankColor,
                                  ),
                        ),
                        const SizedBox(height: 4),
                        Text(
                          rankDesc,
                          style:
                              Theme.of(context).textTheme.labelSmall?.copyWith(
                                    color: rankColor,
                                    letterSpacing: 1,
                                  ),
                        ),
                      ],
                    ),
                  ),
                  Container(
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      color: rankColor,
                    ),
                    padding: const EdgeInsets.all(12),
                    child: Text(
                      '${result.rank}/8',
                      style: Theme.of(context)
                          .textTheme
                          .labelMedium
                          ?.copyWith(
                            color: Colors.white,
                            fontWeight: FontWeight.bold,
                          ),
                      textAlign: TextAlign.center,
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 16),
              Container(
                decoration: BoxDecoration(
                  color: Colors.white30,
                  borderRadius: BorderRadius.circular(8),
                ),
                padding: const EdgeInsets.all(12),
                child: Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: result.cards.map((card) {
                    return Chip(
                      label: Text(
                        card,
                        style: const TextStyle(
                          fontWeight: FontWeight.bold,
                          fontSize: 14,
                          letterSpacing: 1,
                        ),
                      ),
                      backgroundColor: rankColor.withOpacity(0.2),
                      labelStyle: TextStyle(
                        color: rankColor,
                        fontWeight: FontWeight.bold,
                      ),
                      side: BorderSide(
                        color: rankColor.withOpacity(0.5),
                      ),
                    );
                  }).toList(),
                ),
              ),
              const SizedBox(height: 12),
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Text(
                    'Hand Value',
                    style: Theme.of(context).textTheme.bodySmall?.copyWith(
                          color: Colors.grey.shade600,
                        ),
                  ),
                  Text(
                    result.score.toString(),
                    style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                          fontWeight: FontWeight.bold,
                          color: rankColor,
                        ),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
