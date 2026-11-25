import 'dart:convert';

import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';
import 'package:tickly/api.dart';
import 'package:tickly/theme/app_theme.dart';
import 'package:tickly/ticket_page.dart';
import 'package:tickly/tickets_page.dart';

/// Checks the accessibility rules every screen must meet: each tap target is at
/// least 48 dp, and no text is under 12 sp before the text scale is applied.
Future<void> expectReadable(WidgetTester tester) async {
  await expectLater(tester, meetsGuideline(androidTapTargetGuideline));

  for (final paragraph in tester.renderObjectList<RenderParagraph>(
    find.byType(RichText),
  )) {
    final size = paragraph.text.style?.fontSize;
    if (size == null) continue;
    expect(
      size,
      greaterThanOrEqualTo(12),
      reason: '"${paragraph.text.toPlainText()}" is under 12 sp',
    );
  }
}

/// An API with one open and one resolved ticket.
ApiClient apiWithTickets() => ApiClient(
  Uri.parse('https://api.test:8100'),
  token: 'req-token',
  client: MockClient(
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
        {
          'id': 2,
          'reference': 'TKT-0002',
          'subject': 'Cannot sign in',
          'status': 'resolved',
          'priority': 'medium',
          'team': 'Service desk',
          'created_at': '2026-11-24T10:00:00Z',
        },
      ]),
      200,
    ),
  ),
);

/// An API with one resolved ticket that has a resolution note.
ApiClient apiWithResolvedTicket() => ApiClient(
  Uri.parse('https://api.test:8100'),
  token: 'req-token',
  client: MockClient(
    (request) async => http.Response(
      jsonEncode({
        'id': 1,
        'reference': 'TKT-0001',
        'subject': 'Printer jams',
        'description':
            'Paper jams on every page, on level 2, since this morning.',
        'category': 'hardware',
        'priority': 'high',
        'status': 'resolved',
        'team': 'Field support',
        'created_at': '2026-11-24T09:00:00Z',
        'assignee_name': 'Demo staff',
        'resolution_note': 'Replaced the fuser.',
        'events': [
          {'status': 'submitted', 'at': '2026-11-24T09:00:00Z'},
          {'status': 'triaged', 'at': '2026-11-24T09:10:00Z'},
          {'status': 'resolved', 'at': '2026-11-24T10:00:00Z'},
        ],
      }),
      200,
    ),
  ),
);

void main() {
  testWidgets('home is readable at 130%', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: appTheme(Brightness.light),
        home: MediaQuery(
          data: MediaQueryData.fromView(tester.view)
              .copyWith(textScaler: TextScaler.linear(1.3)),
          child: TicketsPage(
            api: apiWithTickets(),
            now: () => DateTime.utc(2026, 11, 24, 11),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    await expectReadable(tester);
  });

  testWidgets('detail is readable at 130%', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: appTheme(Brightness.light),
        home: MediaQuery(
          data: MediaQueryData.fromView(tester.view)
              .copyWith(textScaler: TextScaler.linear(1.3)),
          child: TicketPage(api: apiWithResolvedTicket(), id: 1),
        ),
      ),
    );
    await tester.pumpAndSettle();

    await expectReadable(tester);
  });
}
