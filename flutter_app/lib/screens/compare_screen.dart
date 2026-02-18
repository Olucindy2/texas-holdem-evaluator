import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../services/api_service.dart';
import '../models/models.dart';
import '../widgets/card_input_field.dart';
import '../widgets/result_card.dart';

class CompareScreen extends StatefulWidget {
  const CompareScreen({Key? key}) : super(key: key);

  @override
  State<CompareScreen> createState() => _CompareScreenState();
}

class _CompareScreenState extends State<CompareScreen> {
  final _hand1HoleController = TextEditingController(text: 'HA DA');
  final _hand1CommunityController =
      TextEditingController(text: 'CA CK CQ DJ D2');
  final _hand2HoleController = TextEditingController(text: 'CK CJ');
  final _hand2CommunityController =
      TextEditingController(text: 'CA CK CQ DJ D2');
  CompareHandsResponse? _result;
  bool _loading = false;
  String? _error;

  @override
  void dispose() {
    _hand1HoleController.dispose();
    _hand1CommunityController.dispose();
    _hand2HoleController.dispose();
    _hand2CommunityController.dispose();
    super.dispose();
  }

  void _compare() async {
    setState(() {
      _loading = true;
      _error = null;
      _result = null;
    });

    try {
      final hand1Hole = _hand1HoleController.text
          .split(' ')
          .where((c) => c.isNotEmpty)
          .toList();
      final hand1Community = _hand1CommunityController.text
          .split(' ')
          .where((c) => c.isNotEmpty)
          .toList();
      final hand2Hole = _hand2HoleController.text
          .split(' ')
          .where((c) => c.isNotEmpty)
          .toList();
      final hand2Community = _hand2CommunityController.text
          .split(' ')
          .where((c) => c.isNotEmpty)
          .toList();

      if (hand1Hole.length != 2 ||
          hand1Community.length != 5 ||
          hand2Hole.length != 2 ||
          hand2Community.length != 5) {
        throw 'Each hand must have 2 hole cards and 5 community cards';
      }

      final apiService = context.read<ApiService>();
      final result = await apiService.compareHands(
        hand1Hole: hand1Hole,
        hand1Community: hand1Community,
        hand2Hole: hand2Hole,
        hand2Community: hand2Community,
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
                  'Hand 1',
                  style: Theme.of(context)
                      .textTheme
                      .titleLarge
                      ?.copyWith(color: Colors.blue.shade700),
                ),
                const SizedBox(height: 12),
                CardInputField(
                  label: 'Hole Cards',
                  hint: 'HA SK',
                  controller: _hand1HoleController,
                ),
                const SizedBox(height: 12),
                CardInputField(
                  label: 'Community Cards',
                  hint: 'HK HQ HJ HT H9',
                  controller: _hand1CommunityController,
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 16),
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Hand 2',
                  style: Theme.of(context)
                      .textTheme
                      .titleLarge
                      ?.copyWith(color: Colors.red.shade700),
                ),
                const SizedBox(height: 12),
                CardInputField(
                  label: 'Hole Cards',
                  hint: 'DK DQ',
                  controller: _hand2HoleController,
                ),
                const SizedBox(height: 12),
                CardInputField(
                  label: 'Community Cards',
                  hint: 'HK HQ HJ HT H9',
                  controller: _hand2CommunityController,
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 24),
        SizedBox(
          width: double.infinity,
          height: 48,
          child: ElevatedButton(
            onPressed: _loading ? null : _compare,
            child: _loading
                ? const SizedBox(
                    height: 24,
                    width: 24,
                    child: CircularProgressIndicator(
                      strokeWidth: 2,
                    ),
                  )
                : const Text('Compare Hands'),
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
            child: Column(
              children: [
                ResultCard(result: _result!.hand1),
                const SizedBox(height: 16),
                ResultCard(result: _result!.hand2),
                const SizedBox(height: 24),
                Card(
                  color: _result!.winner == 0
                      ? Colors.grey.shade100
                      : Colors.green.shade50,
                  child: Padding(
                    padding: const EdgeInsets.all(20),
                    child: Column(
                      children: [
                        Text(
                          'Winner',
                          style: Theme.of(context).textTheme.titleMedium,
                        ),
                        const SizedBox(height: 12),
                        Text(
                          _result!.winnerName,
                          style: Theme.of(context)
                              .textTheme
                              .headlineSmall
                              ?.copyWith(
                                fontWeight: FontWeight.bold,
                                color: _result!.winner == 0
                                    ? Colors.grey.shade700
                                    : Colors.green.shade700,
                              ),
                        ),
                      ],
                    ),
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}
