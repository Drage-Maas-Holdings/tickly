import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'submit_ticket_page.dart';
import 'ticket_page.dart';

/// The requester's tickets. It loads them when it opens, when the user pulls down and
/// after a ticket is submitted.
class TicketsPage extends StatefulWidget {
  const TicketsPage({super.key, required this.api, required this.now});

  final ApiClient api;

  /// The clock the screen reads for relative times.
  final DateTime Function() now;

  @override
  State<TicketsPage> createState() => _TicketsPageState();
}

class _TicketsPageState extends State<TicketsPage> {
  List<TicketSummary>? _tickets;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final tickets = await widget.api.listTickets();
      if (mounted) {
        setState(() {
          _tickets = tickets;
          _error = null;
        });
      }
    } on ApiException catch (error) {
      if (mounted) setState(() => _error = error.toString());
    }
  }

  Future<void> _openSubmit() async {
    final submitted = await Navigator.of(context).push<bool>(
      MaterialPageRoute(builder: (_) => SubmitTicketPage(api: widget.api)),
    );
    if (submitted ?? false) await _load();
  }

  Future<void> _openTicket(TicketSummary ticket) async {
    await Navigator.of(context).push<void>(
      MaterialPageRoute(
        builder: (_) => TicketPage(api: widget.api, id: ticket.id),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Tickets')),
      floatingActionButton: FloatingActionButton.extended(
        key: const Key('new-ticket-button'),
        onPressed: _openSubmit,
        icon: const Icon(Icons.add),
        label: const Text('New ticket'),
      ),
      body: RefreshIndicator(onRefresh: _load, child: _body()),
    );
  }

  Widget _body() {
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
    final tickets = _tickets;
    if (tickets == null) {
      return const Center(child: CircularProgressIndicator());
    }
    return ListView(
      key: const Key('tickets-list'),
      physics: const AlwaysScrollableScrollPhysics(),
      children: [
        if (tickets.isEmpty)
          const ListTile(title: Text('No tickets yet'))
        else
          for (final ticket in tickets)
            ListTile(
              title: Text(ticket.subject),
              subtitle: Text(ticket.reference),
              trailing: Text(
                statusNames[ticket.status] ?? ticket.status,
                key: Key('status-${ticket.id}'),
              ),
              onTap: () => _openTicket(ticket),
            ),
      ],
    );
  }
}
