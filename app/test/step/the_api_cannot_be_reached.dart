import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:tickly/api.dart';

import 'fake_api.dart';

/// Usage: the API cannot be reached
Future<void> theApiCannotBeReached(WidgetTester tester) async {
  fakeApi = ApiClient(
    Uri.parse('https://api.test:8100'),
    client: MockClient(
      (request) async => throw http.ClientException('connection refused'),
    ),
  );
}
