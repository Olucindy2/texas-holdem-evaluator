import 'package:flutter/material.dart';
import '../screens/evaluate_screen.dart';
import '../screens/compare_screen.dart';
import '../screens/probability_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({Key? key}) : super(key: key);

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen>
    with SingleTickerProviderStateMixin {
  late TabController _tabController;

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 3, vsync: this);
  }

  @override
  void dispose() {
    _tabController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Row(
          children: [
            const Text('♠ '),
            const SizedBox(width: 8),
            Text(
              'Texas Hold\'em Evaluator',
              style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                    fontWeight: FontWeight.bold,
                    color: Colors.white,
                  ),
            ),
            const SizedBox(width: 8),
            const Text('♥'),
          ],
        ),
        centerTitle: false,
        elevation: 0,
        bottom: TabBar(
          controller: _tabController,
          isScrollable: false,
          tabs: const [
            Tab(text: 'Evaluate Hand'),
            Tab(text: 'Compare Hands'),
            Tab(text: 'Win Probability'),
          ],
        ),
      ),
      body: TabBarView(
        controller: _tabController,
        children: const [
          EvaluateScreen(),
          CompareScreen(),
          ProbabilityScreen(),
        ],
      ),
    );
  }
}
