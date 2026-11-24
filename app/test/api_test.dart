import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:tickly/api.dart';

ApiClient clientFor(MockClientHandler handler) =>
    ApiClient(Uri.parse('https://api.test:8100'), client: MockClient(handler));

void main() {
  test('listItems reads the items from GET /v1/items', () async {
    final api = clientFor((request) async {
      expect(request.method, 'GET');
      expect(request.url.toString(), 'https://api.test:8100/v1/items');
      return http.Response(
        jsonEncode([
          {'id': 1, 'name': 'milk', 'created_at': '2026-11-23T10:00:00Z'},
        ]),
        200,
      );
    });
    final items = await api.listItems();
    expect(items.single.name, 'milk');
    expect(items.single.createdAt, DateTime.utc(2026, 11, 23, 10));
  });

  test('createItem posts the name as JSON', () async {
    final api = clientFor((request) async {
      expect(request.method, 'POST');
      expect(jsonDecode(request.body), {'name': 'eggs'});
      return http.Response(
        jsonEncode({
          'id': 2,
          'name': 'eggs',
          'created_at': '2026-11-23T10:00:00Z',
        }),
        201,
      );
    });
    expect((await api.createItem('eggs')).id, 2);
  });

  test('a problem details answer becomes an ApiException with its title and detail', () async {
    final api = clientFor(
      (request) async => http.Response(
        jsonEncode({
          'type': 'about:blank',
          'title': 'Unprocessable Content',
          'status': 422,
          'detail': 'the name must be 1 to 200 characters',
        }),
        422,
        headers: {'content-type': 'application/problem+json'},
      ),
    );
    await expectLater(
      api.createItem(' '),
      throwsA(
        isA<ApiException>()
            .having((e) => e.status, 'status', 422)
            .having(
              (e) => e.detail,
              'detail',
              'the name must be 1 to 200 characters',
            ),
      ),
    );
  });

  test('a request that fails before an answer is status 0', () async {
    final api = clientFor(
      (request) async => throw http.ClientException('connection refused'),
    );
    await expectLater(
      api.listItems(),
      throwsA(isA<ApiException>().having((e) => e.status, 'status', 0)),
    );
  });
}
