import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:tickly/api.dart';

ApiClient clientFor(MockClientHandler handler, {String token = 'req-token'}) =>
    ApiClient(
      Uri.parse('https://api.test:8100'),
      token: token,
      client: MockClient(handler),
    );

void main() {
  test('every request carries the bearer token', () async {
    final sent = <String?>[];
    final api = clientFor((request) async {
      sent.add(request.headers['authorization']);
      throw http.ClientException('this test checks what was sent');
    });

    // The fake never answers, so each call ends as a status 0 error. This test
    // is about the request, not the answer.
    Future<void> send(Future<Object?> call) async {
      await expectLater(
        call,
        throwsA(isA<ApiException>().having((e) => e.status, 'status', 0)),
      );
    }

    await send(api.listTickets());
    await send(api.getTicket(1));
    await send(
      api.submitTicket(
        subject: 'Printer jams',
        description: 'Paper jams on every page',
        category: 'hardware',
        priority: 'high',
      ),
    );

    expect(sent, ['Bearer req-token', 'Bearer req-token', 'Bearer req-token']);
  });

  test('submitTicket posts the ticket as JSON', () async {
    final api = clientFor((request) async {
      expect(request.method, 'POST');
      expect(request.url.toString(), 'https://api.test:8100/v1/tickets');
      expect(jsonDecode(request.body), {
        'subject': 'Printer jams',
        'description': 'Paper jams on every page',
        'category': 'hardware',
        'priority': 'high',
      });
      return http.Response(
        jsonEncode({
          'id': 1,
          'reference': 'TKT-0001',
          'subject': 'Printer jams',
          'description': 'Paper jams on every page',
          'category': 'hardware',
          'priority': 'high',
          'status': 'triaged',
          'team': 'Field support',
          'created_at': '2026-11-24T09:00:00Z',
          'events': [
            {'status': 'submitted', 'at': '2026-11-24T09:00:00Z'},
            {'status': 'triaged', 'at': '2026-11-24T09:00:00Z'},
          ],
        }),
        201,
      );
    });

    final ticket = await api.submitTicket(
      subject: 'Printer jams',
      description: 'Paper jams on every page',
      category: 'hardware',
      priority: 'high',
    );

    expect(ticket.reference, 'TKT-0001');
  });

  test('listTickets and getTicket read tickets', () async {
    final api = clientFor((request) async {
      if (request.url.path == '/v1/tickets') {
        expect(request.method, 'GET');
        return http.Response(
          jsonEncode([
            {
              'id': 1,
              'reference': 'TKT-0001',
              'subject': 'Printer jams',
              'status': 'triaged',
              'priority': 'high',
              'team': 'Field support',
              'created_at': '2026-11-24T09:00:00Z',
            },
          ]),
          200,
        );
      }
      expect(request.method, 'GET');
      expect(request.url.toString(), 'https://api.test:8100/v1/tickets/1');
      return http.Response(
        jsonEncode({
          'id': 1,
          'reference': 'TKT-0001',
          'subject': 'Printer jams',
          'description': 'Paper jams on every page',
          'category': 'hardware',
          'priority': 'high',
          'status': 'triaged',
          'team': 'Field support',
          'created_at': '2026-11-24T09:00:00Z',
          'events': [
            {'status': 'submitted', 'at': '2026-11-24T09:00:00Z'},
            {'status': 'triaged', 'at': '2026-11-24T09:00:00Z'},
          ],
        }),
        200,
      );
    });

    final summaries = await api.listTickets();
    expect(summaries.single.reference, 'TKT-0001');
    expect(summaries.single.subject, 'Printer jams');
    expect(summaries.single.status, 'triaged');

    final ticket = await api.getTicket(1);
    expect(ticket.reference, 'TKT-0001');
    expect(ticket.subject, 'Printer jams');
    expect(ticket.status, 'triaged');
    expect(ticket.team, 'Field support');
    expect(ticket.events.first.status, 'submitted');
    expect(ticket.events.first.at, DateTime.utc(2026, 11, 24, 9));
  });

  test('listTickets reads priority, team and created_at', () async {
    final api = clientFor(
      (request) async => http.Response(
        jsonEncode([
          {
            'id': 1,
            'reference': 'TKT-0001',
            'subject': 'Printer jams',
            'status': 'triaged',
            'priority': 'high',
            'team': 'Field support',
            'created_at': '2026-11-24T09:00:00Z',
          },
        ]),
        200,
      ),
    );

    final summary = (await api.listTickets()).single;

    expect(summary.priority, 'high');
    expect(summary.team, 'Field support');
    expect(summary.createdAt, DateTime.utc(2026, 11, 24, 9));
  });

  test('getTicket reads the assignee name and resolution note', () async {
    Map<String, Object?> ticketJson(Map<String, Object?> extra) => {
      'id': 1,
      'reference': 'TKT-0001',
      'subject': 'Printer jams',
      'description': 'Paper jams on every page',
      'category': 'hardware',
      'priority': 'high',
      'status': 'resolved',
      'team': 'Field support',
      'created_at': '2026-11-24T09:00:00Z',
      'events': [
        {'status': 'submitted', 'at': '2026-11-24T09:00:00Z'},
        {'status': 'resolved', 'at': '2026-11-24T09:00:00Z'},
      ],
      ...extra,
    };

    final withDetails = clientFor(
      (request) async => http.Response(
        jsonEncode({
          ...ticketJson({
            'assignee_name': 'Demo staff',
            'resolution_note': 'Replaced the fuser.',
          }),
        }),
        200,
      ),
    );
    final assigned = await withDetails.getTicket(1);
    expect(assigned.assigneeName, 'Demo staff');
    expect(assigned.resolutionNote, 'Replaced the fuser.');

    final withoutDetails = clientFor(
      (request) async => http.Response(jsonEncode(ticketJson({})), 200),
    );
    final plain = await withoutDetails.getTicket(1);
    expect(plain.assigneeName, isNull);
    expect(plain.resolutionNote, isNull);
  });

  test('closeTicket posts to the close route', () async {
    final api = clientFor((request) async {
      expect(request.method, 'POST');
      expect(
        request.url.toString(),
        'https://api.test:8100/v1/tickets/1/close',
      );
      expect(request.headers['authorization'], 'Bearer req-token');
      return http.Response(
        jsonEncode({
          'id': 1,
          'reference': 'TKT-0001',
          'subject': 'Printer jams',
          'description': 'Paper jams on every page',
          'category': 'hardware',
          'priority': 'high',
          'status': 'closed',
          'team': 'Field support',
          'created_at': '2026-11-24T09:00:00Z',
          'events': [
            {'status': 'submitted', 'at': '2026-11-24T09:00:00Z'},
            {'status': 'resolved', 'at': '2026-11-24T09:00:00Z'},
            {'status': 'closed', 'at': '2026-11-24T09:00:00Z'},
          ],
        }),
        200,
      );
    });

    final ticket = await api.closeTicket(1);
    expect(ticket.status, 'closed');
  });

  test('a problem details answer becomes an ApiException with its title and detail', () async {
    final api = clientFor(
      (request) async => http.Response(
        jsonEncode({
          'type': 'about:blank',
          'title': 'Unprocessable Content',
          'status': 422,
          'detail': 'the subject must be 1 to 200 characters',
        }),
        422,
        headers: {'content-type': 'application/problem+json'},
      ),
    );
    await expectLater(
      api.submitTicket(
        subject: ' ',
        description: '',
        category: 'hardware',
        priority: 'high',
      ),
      throwsA(
        isA<ApiException>()
            .having((e) => e.status, 'status', 422)
            .having(
              (e) => e.detail,
              'detail',
              'the subject must be 1 to 200 characters',
            ),
      ),
    );
  });

  test('a request that fails before an answer is status 0', () async {
    final api = clientFor(
      (request) async => throw http.ClientException('connection refused'),
    );
    await expectLater(
      api.listTickets(),
      throwsA(isA<ApiException>().having((e) => e.status, 'status', 0)),
    );
  });
}
