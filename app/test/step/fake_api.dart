import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:tickly/api.dart';

/// The API the scenarios talk to. A Given step sets it up and `the app starts` uses it.
late FakeTicketsApi fakeApi;

/// The key behind a status's display name, as the feature files write it.
String statusKey(String name) =>
    statusNames.entries.firstWhere((entry) => entry.value == name).key;

/// The key behind a priority's display name, as the feature files write it.
String priorityKey(String name) =>
    priorityNames.entries.firstWhere((entry) => entry.value == name).key;

const _statusOrder = [
  'submitted',
  'triaged',
  'assigned',
  'in_progress',
  'resolved',
  'closed',
];

const _teams = {
  'access': 'Service desk',
  'hardware': 'Field support',
  'software': 'Applications',
  'other': 'Service desk',
};

/// An API that keeps its tickets in memory, as the backend's memory store does.
class FakeTicketsApi {
  FakeTicketsApi({
    this.unreachable = false,
    this.takeTickets = true,
    bool holdSend = false,
  }) : _hold = holdSend ? Completer<void>() : null;

  static const _at = '2026-11-24T09:00:00Z';

  /// The API answers no request at all.
  final bool unreachable;

  /// The API lists tickets but every submit fails as a connection would.
  final bool takeTickets;

  /// Set while a submit waits for [release].
  final Completer<void>? _hold;

  final List<Map<String, Object?>> _tickets = [];
  int? _refuseStatus;
  String? _refuseTitle;
  String? _refuseDetail;

  ApiClient get api => ApiClient(
    Uri.parse('https://api.test:8100'),
    token: 'req-token',
    client: MockClient(_answer),
  );

  /// Lets a held submit answer.
  void release() => _hold?.complete();

  /// Refuses every submitted ticket with this problem details answer.
  void refuse({
    required int status,
    required String title,
    required String detail,
  }) {
    _refuseStatus = status;
    _refuseTitle = title;
    _refuseDetail = detail;
  }

  /// Adds a ticket in this status, with the events the API's history would hold.
  void addTicket(
    String subject,
    String status, {
    String? at,
    String? assignee,
    String? resolutionNote,
    String description = 'Paper jams on every page',
    String priority = 'high',
    String team = 'Field support',
  }) {
    final time = at ?? _at;
    final id = _tickets.length + 1;
    _tickets.add({
      'id': id,
      'reference': 'TKT-${id.toString().padLeft(4, '0')}',
      'subject': subject,
      'description': description,
      'category': 'hardware',
      'priority': priority,
      'status': status,
      'team': team,
      'created_at': time,
      'assignee_name': ?assignee,
      'resolution_note': ?resolutionNote,
      'events': [
        for (final each in _statusesUpTo(status)) {'status': each, 'at': time},
      ],
    });
  }

  /// Moves the latest ticket, as a staff member does through the API.
  void moveLatestTo(String status) {
    final ticket = _tickets.last;
    ticket['status'] = status;
    (ticket['events']! as List<Object?>).add({'status': status, 'at': _at});
  }

  List<String> _statusesUpTo(String status) {
    final index = _statusOrder.indexOf(status);
    return _statusOrder.sublist(0, index < 0 ? _statusOrder.length : index + 1);
  }

  Future<http.Response> _answer(http.Request request) async {
    if (unreachable) throw http.ClientException('connection refused');
    if (request.method == 'POST' && !takeTickets) {
      throw http.ClientException('connection refused');
    }
    final refusal = _refuseStatus;
    if (request.method == 'POST') {
      if (refusal != null) {
        return http.Response(
          jsonEncode({
            'type': 'about:blank',
            'title': _refuseTitle,
            'status': refusal,
            'detail': _refuseDetail,
          }),
          refusal,
          headers: {'content-type': 'application/problem+json'},
        );
      }
      if (request.url.pathSegments.last == 'close') {
        return _close(request.url);
      }
      await _hold?.future;
      return _create(request);
    }
    final id = _idIn(request.url);
    if (id != null) {
      for (final ticket in _tickets) {
        if (ticket['id'] == id) return http.Response(jsonEncode(ticket), 200);
      }
      return http.Response(
        jsonEncode({
          'title': 'Not Found',
          'status': 404,
          'detail': 'no ticket with that id',
        }),
        404,
      );
    }
    return http.Response(
      jsonEncode([
        for (final ticket in _tickets.reversed)
          {
            'id': ticket['id'],
            'reference': ticket['reference'],
            'subject': ticket['subject'],
            'status': ticket['status'],
            'priority': ticket['priority'],
            'team': ticket['team'],
            'created_at': ticket['created_at'],
          },
      ]),
      200,
    );
  }

  http.Response _create(http.Request request) {
    final body = jsonDecode(request.body) as Map<String, Object?>;
    final id = _tickets.length + 1;
    final category = body['category']! as String;
    final ticket = <String, Object?>{
      'id': id,
      'reference': 'TKT-${id.toString().padLeft(4, '0')}',
      'subject': body['subject']! as String,
      'description': body['description'] as String? ?? '',
      'category': category,
      'priority': body['priority']! as String,
      'status': 'triaged',
      'team': _teams[category] ?? 'Service desk',
      'created_at': _at,
      'events': [
        {'status': 'submitted', 'at': _at},
        {'status': 'triaged', 'at': _at},
      ],
    };
    _tickets.add(ticket);
    return http.Response(jsonEncode(ticket), 201);
  }

  http.Response _close(Uri url) {
    final id = _idIn(url);
    for (final ticket in _tickets) {
      if (ticket['id'] != id) continue;
      if (ticket['status'] != 'resolved') {
        return http.Response(
          jsonEncode({
            'title': 'Conflict',
            'status': 409,
            'detail': 'only a resolved ticket can be closed',
          }),
          409,
        );
      }
      ticket['status'] = 'closed';
      (ticket['events']! as List<Object?>).add({'status': 'closed', 'at': _at});
      return http.Response(jsonEncode(ticket), 200);
    }
    return http.Response(
      jsonEncode({
        'title': 'Not Found',
        'status': 404,
        'detail': 'no ticket with that id',
      }),
      404,
    );
  }

  int? _idIn(Uri url) {
    final segments = url.pathSegments;
    if (segments.length != 3 && segments.length != 4) return null;
    return int.tryParse(segments[2]);
  }
}
