import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../services/api_service.dart';
import '../models/models.dart';
import '../widgets/card_input_field.dart';

class ProbabilityScreen extends StatefulWidget {
  const ProbabilityScreen({Key? key}) : super(key: key);

  @override
  State<ProbabilityScreen> createState() => _ProbabilityScreenState();
}

class _ProbabilityScreenState extends State<ProbabilityScreen> {
  final _holeCardsController = TextEditingController(text: 'HA DA');
  final _communityCardsController = TextEditingController(text: 'CA CK CQ');
  int _numPlayers = 4;
  int _simulations = 1000;
  ProbabilityResponse? _result;
  bool _loading = false;
  String? _error;

  @override
  void dispose() {
    _holeCardsController.dispose();
    _communityCardsController.dispose();
    super.dispose();
  }

  void _calculate() async {
    setState(() {
      _loading = true;
      _error = null;
      _result = null;
    });

    try {
      final holeCards = _holeCardsController.text
          .split(' ')
          .where((c) => c.isNotEmpty)
          .toList();
      final communityCards = _communityCardsController.text
          .split(' ')
          .where((c) => c.isNotEmpty)
          .toList();

      if (holeCards.length != 2) {
        throw 'Please enter exactly 2 hole cards';
      }
      if (![0, 3, 4, 5].contains(communityCards.length)) {
        throw 'Please enter 0, 3, 4, or 5 community cards';
      }

      final apiService = context.read<ApiService>();
      final result = await apiService.calculateProbability(
        holeCards: holeCards,
        communityCards: communityCards,
        numPlayers: _numPlayers,
        simulations: _simulations,
      );

      setState(() {
        _result = result;
        _error = result.error;
      });
    } catch (e) {
      setState(() {
        _error = e.toString();
      });
    } finally {
      setState(() {
        _loading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Calculate Your Winning Probability',
                  style: Theme.of(context).textTheme.titleLarge,
                ),
                const SizedBox(height: 16),
                CardInputField(
                  label: 'Your Hole Cards (2 cards)',
                  hint: 'HA SK',
                  controller: _holeCardsController,
                ),
                const SizedBox(height: 16),
                CardInputField(
                  label:
                      'Community Cards (0, 3, 4, or 5 cards, space-separated)',
                  hint: 'HK HQ HJ',
                  controller: _communityCardsController,
                ),
                const SizedBox(height: 16),
                Text(
                  'Number of Players: $_numPlayers',
                  style: Theme.of(context).textTheme.bodyLarge,
                ),
                Slider(
                  value: _numPlayers.toDouble(),
                  min: 2,
                  max: 10,
                  divisions: 8,
                  onChanged: (v) {
                    setState(() {
                      _numPlayers = v.toInt();
                    });
                  },
                ),
                const SizedBox(height: 16),
                Text(
                  'Monte Carlo Simulations: $_simulations',
                  style: Theme.of(context).textTheme.bodyLarge,
                ),
                Slider(
                  value: _simulations.toDouble(),
                  min: 100,
                  max: 10000,
                  divisions: 99,
                  onChanged: (v) {
                    setState(() {
                      _simulations = (v / 100).round() * 100;
                    });
                  },
                ),
                const SizedBox(height: 24),
                SizedBox(
                  width: double.infinity,
                  height: 48,
                  child: ElevatedButton(
                    onPressed: _loading ? null : _calculate,
                    child: _loading
                        ? const SizedBox(
                            height: 24,
                            width: 24,
                            child: CircularProgressIndicator(
                              strokeWidth: 2,
                            ),
                          )
                        : const Text('Calculate Probability'),
                  ),
                ),
              ],
            ),
          ),
        ),
        if (_error != null)
          Padding(
            padding: const EdgeInsets.only(top: 16),
            child: Card(
              color: Colors.red.shade50,
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Text(
                  _error ?? '',
                  style: TextStyle(color: Colors.red.shade700),
                ),
              ),
            ),
          ),
        if (_result != null && _result!.error == null)
          Padding(
            padding: const EdgeInsets.only(top: 16),
            child: Card(
              child: Padding(
                padding: const EdgeInsets.all(24),
                child: Column(
                  children: [
                    Text(
                      'Your Win Probability',
                      style: Theme.of(context).textTheme.titleLarge,
                    ),
                    const SizedBox(height: 24),
                    Container(
                      decoration: BoxDecoration(
                        gradient: LinearGradient(
                          colors: [
                            Colors.blue.shade400,
                            Colors.blue.shade600,
                          ],
                        ),
                        borderRadius: BorderRadius.circular(16),
                      ),
                      padding: const EdgeInsets.all(32),
                      child: Column(
                        children: [
                          Text(
                            _result!.percentageText,
                            style: Theme.of(context)
                                .textTheme
                                .displayMedium
                                ?.copyWith(
                                  fontWeight: FontWeight.bold,
                                  color: Colors.white,
                                ),
                          ),
                          const SizedBox(height: 16),
                          LinearProgressIndicator(
                            minHeight: 12,
                            value: _result!.probability,
                            backgroundColor: Colors.white24,
                            valueColor: AlwaysStoppedAnimation(
                              Colors.green.shade400,
                            ),
                          ),
                        ],
                      ),
                    ),
                    const SizedBox(height: 24),
                    Card(
                      color: Colors.grey.shade50,
                      child: Padding(
                        padding: const EdgeInsets.all(16),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            _buildDetailRow(
                              'Simulations',
                              _result!.simulations.toString(),
                            ),
                            const SizedBox(height: 8),
                            _buildDetailRow(
                              'Number of Players',
                              _numPlayers.toString(),
                            ),
                            const SizedBox(height: 8),
                            _buildDetailRow(
                              'Community Cards',
                              '${_communityCardsController.text.split(' ').where((c) => c.isNotEmpty).length}/5',
                            ),
                          ],
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
      ],
    );
  }

  Widget _buildDetailRow(String label, String value) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: [
        Text(label, style: Theme.of(context).textTheme.bodyMedium),
        Text(
          value,
          style: Theme.of(context)
              .textTheme
              .bodyMedium
              ?.copyWith(fontWeight: FontWeight.bold),
        ),
      ],
    );
  }
}
