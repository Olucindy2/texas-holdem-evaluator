import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../services/api_service.dart';
import '../models/models.dart';
import '../widgets/card_input_field.dart';
import '../widgets/result_card.dart';

class EvaluateScreen extends StatefulWidget {
  const EvaluateScreen({Key? key}) : super(key: key);

  @override
  State<EvaluateScreen> createState() => _EvaluateScreenState();
}

class _EvaluateScreenState extends State<EvaluateScreen> {
  final _holeCardsController = TextEditingController(text: 'HA DA');
  final _communityCardsController =
      TextEditingController(text: 'CA CK CQ DJ D2');
  HandEvaluationResponse? _result;
  bool _loading = false;
  String? _error;

  @override
  void dispose() {
    _holeCardsController.dispose();
    _communityCardsController.dispose();
    super.dispose();
  }

  void _evaluate() async {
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
      if (communityCards.length != 5) {
        throw 'Please enter exactly 5 community cards';
      }

      final apiService = context.read<ApiService>();
      final result = await apiService.evaluateHand(
        holeCards: holeCards,
        communityCards: communityCards,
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
                  'Input Your Cards',
                  style: Theme.of(context).textTheme.titleLarge,
                ),
                const SizedBox(height: 16),
                CardInputField(
                  label: 'Hole Cards (2 cards)',
                  hint: 'HA SK',
                  controller: _holeCardsController,
                ),
                const SizedBox(height: 16),
                CardInputField(
                  label: 'Community Cards (5 cards)',
                  hint: 'HK HQ HJ HT H9',
                  controller: _communityCardsController,
                ),
                const SizedBox(height: 24),
                SizedBox(
                  width: double.infinity,
                  height: 48,
                  child: ElevatedButton(
                    onPressed: _loading ? null : _evaluate,
                    child: _loading
                        ? const SizedBox(
                            height: 24,
                            width: 24,
                            child: CircularProgressIndicator(
                              strokeWidth: 2,
                            ),
                          )
                        : const Text('Evaluate Hand'),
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
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Error',
                      style: Theme.of(context).textTheme.titleMedium?.copyWith(
                            color: Colors.red.shade700,
                            fontWeight: FontWeight.bold,
                          ),
                    ),
                    const SizedBox(height: 8),
                    Text(
                      _error ?? '',
                      style: TextStyle(color: Colors.red.shade700),
                    ),
                  ],
                ),
              ),
            ),
          ),
        if (_result != null && _result!.error == null)
          Padding(
            padding: const EdgeInsets.only(top: 16),
            child: ResultCard(result: _result!),
          ),
      ],
    );
  }
}
