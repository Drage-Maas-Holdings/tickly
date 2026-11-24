import 'package:material_ui/material_ui.dart';

import 'api.dart';

const _months = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
];

/// One event's time as local "24 November 2026, 09:00", in 24-hour form.
String _formatTime(DateTime at) {
  final local = at.toLocal();
  final hour = local.hour.toString().padLeft(2, '0');
  final minute = local.minute.toString().padLeft(2, '0');
  return '${local.day} ${_months[local.month - 1]} ${local.year}, $hour:$minute';
}

/// One ticket with its status, team, priority and timeline. It loads when it opens and
/// when the user pulls down.
class TicketPage extends StatefulWidget {
  const TicketPage({super.key, required this.api, required this.id});

  final ApiClient api;
  final int id;

  @override
  State<TicketPage> createState() => _TicketPageState();
}

class _TicketPageState extends State<TicketPage> {
  Ticket? _ticket;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final ticket = await widget.api.getTicket(widget.id);
      if (mounted) {
        setState(() {
          _ticket = ticket;
          _error = null;
        });
      }
    } on ApiException catch (error) {
      if (mounted) setState(() => _error = error.toString());
    }
  }

  @override
  Widget build(BuildContext context) {
    final ticket = _ticket;
    return Scaffold(
      appBar: AppBar(title: Text(ticket?.subject ?? 'Ticket')),
      body: RefreshIndicator(onRefresh: _load, child: _body(ticket)),
    );
  }

  Widget _body(Ticket? ticket) {
    if (_error != null) {
      return ListView(
        physics: const AlwaysScrollableScrollPhysics(),
        children: [
          Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              children: [
                Text(_error!, textAlign: TextAlign.center),
                const SizedBox(height: 16),
                FilledButton(onPressed: _load, child: const Text('Retry')),
              ],
            ),
          ),
        ],
      );
    }
    if (ticket == null) {
      return const Center(child: CircularProgressIndicator());
    }
    return ListView(
      key: const Key('ticket-view'),
      physics: const AlwaysScrollableScrollPhysics(),
      children: [
        ListTile(
          title: const Text('Status'),
          trailing: Text(
            statusNames[ticket.status] ?? ticket.status,
            key: const Key('ticket-status'),
          ),
        ),
        ListTile(title: const Text('Team'), trailing: Text(ticket.team)),
        ListTile(
          title: const Text('Priority'),
          trailing: Text(priorityNames[ticket.priority] ?? ticket.priority),
        ),
        ListTile(
          title: const Text('Reference'),
          trailing: Text(ticket.reference),
        ),
        ListTile(
          title: const Text('Description'),
          subtitle: Text(ticket.description),
        ),
        const Divider(),
        Column(
          key: const Key('timeline'),
          children: [
            for (final event in ticket.events)
              ListTile(
                key: Key('event-${event.status}'),
                title: Text(statusNames[event.status] ?? event.status),
                trailing: Text(_formatTime(event.at)),
              ),
          ],
        ),
      ],
    );
  }
}
