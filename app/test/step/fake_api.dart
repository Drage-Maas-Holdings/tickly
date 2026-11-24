import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:tickly/api.dart';

/// The API the scenarios talk to. A Given step sets it up and `the app starts` uses it.
late ApiClient fakeApi;

/// An API that keeps its items in memory, as the backend's memory store does.
ApiClient apiWithItems(List<String> names) {
  final items = [
    for (final (index, name) in names.indexed)
      {'id': index + 1, 'name': name, 'created_at': '2026-11-23T10:00:00Z'},
  ];
  return ApiClient(
    Uri.parse('https://api.test:8100'),
    client: MockClient((request) async {
      if (request.method == 'POST') {
        final name =
            (jsonDecode(request.body) as Map<String, Object?>)['name']!
                as String;
        final item = {
          'id': items.length + 1,
          'name': name,
          'created_at': '2026-11-23T10:00:00Z',
        };
        items.add(item);
        return http.Response(jsonEncode(item), 201);
      }
      return http.Response(jsonEncode(items), 200);
    }),
  );
}
