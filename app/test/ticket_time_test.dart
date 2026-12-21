import 'package:flutter_test/flutter_test.dart';

import 'package:tickly/ticket_time.dart';

void main() {
  final now = DateTime.utc(2026, 11, 25, 11);

  test('relativeTime follows the shared rule', () {
    expect(
      relativeTime(now.subtract(const Duration(seconds: 30)), now),
      'just now',
    );
    expect(
      relativeTime(now.subtract(const Duration(minutes: 5)), now),
      '5 min ago',
    );
    expect(
      relativeTime(now.subtract(const Duration(hours: 2)), now),
      '2 h ago',
    );
    expect(relativeTime(now.subtract(const Duration(days: 3)), now), '3 d ago');
  });
}
