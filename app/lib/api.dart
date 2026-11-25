import 'dart:convert';

import 'package:http/http.dart' as http;

/// The statuses' display names, keyed by the API's status.
const statusNames = {
  'submitted': 'Submitted',
  'triaged': 'Triaged',
  'assigned': 'Assigned',
  'in_progress': 'In progress',
  'resolved': 'Resolved',
  'closed': 'Closed',
};

/// The categories a requester can pick, with their display names, keyed by the
/// migration's key.
const categoryNames = {
  'access': 'Access',
  'hardware': 'Hardware',
  'software': 'Software',
  'other': 'Other',
};

/// The priorities a requester can pick, with their display names, keyed by the
/// migration's key.
const priorityNames = {'low': 'Low', 'medium': 'Medium', 'high': 'High'};

/// One ticket in a list, as the API returns it.
class TicketSummary {
  const TicketSummary({
    required this.id,
    required this.reference,
    required this.subject,
    required this.status,
    required this.priority,
    required this.team,
    required this.createdAt,
  });

  factory TicketSummary.fromJson(Map<String, Object?> json) => TicketSummary(
    id: json['id']! as int,
    reference: json['reference']! as String,
    subject: json['subject']! as String,
    status: json['status']! as String,
    priority: json['priority']! as String,
    team: json['team']! as String,
    createdAt: DateTime.parse(json['created_at']! as String),
  );

  final int id;
  final String reference;
  final String subject;
  final String status;
  final String priority;
  final String team;

  /// When the ticket was submitted.
  final DateTime createdAt;
}

/// One event in a ticket's history.
class TicketEvent {
  const TicketEvent({required this.status, required this.at});

  factory TicketEvent.fromJson(Map<String, Object?> json) => TicketEvent(
    status: json['status']! as String,
    at: DateTime.parse(json['at']! as String),
  );

  final String status;
  final DateTime at;
}

/// One ticket with its description, team and history.
class Ticket {
  const Ticket({
    required this.id,
    required this.reference,
    required this.subject,
    required this.description,
    required this.category,
    required this.priority,
    required this.status,
    required this.team,
    required this.events,
    this.assigneeName,
    this.resolutionNote,
  });

  factory Ticket.fromJson(Map<String, Object?> json) => Ticket(
    id: json['id']! as int,
    reference: json['reference']! as String,
    subject: json['subject']! as String,
    description: json['description']! as String,
    category: json['category']! as String,
    priority: json['priority']! as String,
    status: json['status']! as String,
    team: json['team']! as String,
    events: [
      for (final event in json['events'] as List<Object?>? ?? const [])
        TicketEvent.fromJson(event! as Map<String, Object?>),
    ],
    assigneeName: json['assignee_name'] as String?,
    resolutionNote: json['resolution_note'] as String?,
  );

  final int id;
  final String reference;
  final String subject;
  final String description;
  final String category;
  final String priority;
  final String status;
  final String team;
  final List<TicketEvent> events;
  final String? assigneeName;
  final String? resolutionNote;
}

/// An error answer from the API, read from its RFC 9457 problem details, or a request that
/// never got an answer (status 0).
class ApiException implements Exception {
  const ApiException(this.status, this.title, [this.detail]);

  final int status;
  final String title;
  final String? detail;

  @override
  String toString() =>
      detail == null || detail!.isEmpty ? title : '$title: $detail';
}

/// The only code that talks to the backend. Widgets call its methods and never build URLs.
class ApiClient {
  ApiClient(this.baseUrl, {required this.token, http.Client? client})
    : _client = client ?? http.Client();

  static const timeout = Duration(seconds: 10);

  final Uri baseUrl;
  final String token;
  final http.Client _client;

  Future<List<TicketSummary>> listTickets() async {
    final body = await _send(
      (headers) =>
          _client.get(baseUrl.resolve('/v1/tickets'), headers: headers),
    );
    return [
      for (final item in body! as List<Object?>)
        TicketSummary.fromJson(item! as Map<String, Object?>),
    ];
  }

  Future<Ticket> getTicket(int id) async {
    final body = await _send(
      (headers) =>
          _client.get(baseUrl.resolve('/v1/tickets/$id'), headers: headers),
    );
    return Ticket.fromJson(body! as Map<String, Object?>);
  }

  Future<Ticket> submitTicket({
    required String subject,
    required String description,
    required String category,
    required String priority,
  }) async {
    final body = await _send(
      (headers) => _client.post(
        baseUrl.resolve('/v1/tickets'),
        headers: headers,
        body: jsonEncode({
          'subject': subject,
          'description': description,
          'category': category,
          'priority': priority,
        }),
      ),
      json: true,
    );
    return Ticket.fromJson(body! as Map<String, Object?>);
  }

  Future<Ticket> closeTicket(int id) async {
    final body = await _send(
      (headers) => _client.post(
        baseUrl.resolve('/v1/tickets/$id/close'),
        headers: headers,
      ),
    );
    return Ticket.fromJson(body! as Map<String, Object?>);
  }

  void close() => _client.close();

  Future<Object?> _send(
    Future<http.Response> Function(Map<String, String> headers) request, {
    bool json = false,
  }) async {
    final http.Response response;
    try {
      response = await request({
        'Authorization': 'Bearer $token',
        if (json) 'Content-Type': 'application/json',
      }).timeout(timeout);
    } on Exception catch (error) {
      throw ApiException(
        0,
        'The server could not be reached',
        error.toString(),
      );
    }
    final decoded = response.body.isEmpty
        ? null
        : jsonDecode(utf8.decode(response.bodyBytes));
    if (response.statusCode >= 400) {
      final problem = decoded is Map<String, Object?>
          ? decoded
          : const <String, Object?>{};
      throw ApiException(
        response.statusCode,
        problem['title'] as String? ?? 'HTTP ${response.statusCode}',
        problem['detail'] as String?,
      );
    }
    return decoded;
  }
}
