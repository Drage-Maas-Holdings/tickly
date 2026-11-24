import 'dart:convert';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:tickly/api.dart';
import 'package:tickly/main.dart';

void main() {
  testWidgets('a refused item shows the API problem in a snack bar', (
    tester,
  ) async {
    final api = ApiClient(
      Uri.parse('https://api.test:8100'),
      client: MockClient((request) async {
        if (request.method == 'GET') return http.Response('[]', 200);
        return http.Response(
          jsonEncode({
            'title': 'Unprocessable Content',
            'status': 422,
            'detail': 'too long',
          }),
          422,
        );
      }),
    );
    await tester.pumpWidget(App(api: api));
    await tester.pumpAndSettle();
    expect(find.text('No items yet'), findsOneWidget);

    await tester.enterText(find.byKey(const Key('name-field')), 'x');
    await tester.tap(find.byKey(const Key('add-button')));
    await tester.pumpAndSettle();

    expect(find.text('Unprocessable Content: too long'), findsOneWidget);
  });
}
