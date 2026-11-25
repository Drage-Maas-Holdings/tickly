import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'submit_ticket_page.dart';
import 'ticket_page.dart';
import 'widgets/empty_state.dart';
import 'widgets/ticket_card.dart';

/// The logo's purple, for the New ticket button.
const _brandPurple = Color(0xFF614FEA);

/// The two groups the home list is split into.
enum _Tab { open, resolved }

/// The statuses the Open tab holds. Resolved holds every other status.
const _openStatuses = {'submitted', 'triaged', 'assigned', 'in_progress'};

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
  final _scroll = ScrollController();
  List<TicketSummary>? _tickets;
  String? _error;
  _Tab _tab = _Tab.open;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _scroll.dispose();
    super.dispose();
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
      bottomNavigationBar: SafeArea(
        minimum: const EdgeInsets.all(16),
        child: FilledButton.icon(
          key: const Key('new-ticket-button'),
          style: FilledButton.styleFrom(
            backgroundColor: _brandPurple,
            foregroundColor: Colors.white,
            minimumSize: const Size.fromHeight(52),
          ),
          onPressed: _openSubmit,
          icon: const Icon(Icons.add),
          label: const Text('New ticket'),
        ),
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: CustomScrollView(
          controller: _scroll,
          physics: const AlwaysScrollableScrollPhysics(),
          slivers: [
            SliverAppBar(
              pinned: true,
              title: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Image.asset(
                    'assets/logo.png',
                    width: 32,
                    height: 32,
                    semanticLabel: 'Tickly',
                  ),
                  const SizedBox(width: 12),
                  const Text('My tickets'),
                ],
              ),
            ),
            ..._content(),
          ],
        ),
      ),
    );
  }

  List<Widget> _content() {
    if (_error case final error?) {
      return [
        SliverFillRemaining(
          hasScrollBody: false,
          child: EmptyState(
            icon: Icons.error_outline,
            title: 'Could not load your tickets',
            message: error,
            action: FilledButton(onPressed: _load, child: const Text('Retry')),
          ),
        ),
      ];
    }

    final tickets = _tickets;
    if (tickets == null) {
      return const [
        SliverFillRemaining(
          hasScrollBody: false,
          child: Center(child: CircularProgressIndicator()),
        ),
      ];
    }

    final open = [
      for (final ticket in tickets)
        if (_openStatuses.contains(ticket.status)) ticket,
    ];
    final resolved = [
      for (final ticket in tickets)
        if (!_openStatuses.contains(ticket.status)) ticket,
    ];
    final visible = _tab == _Tab.open ? open : resolved;

    return [
      SliverToBoxAdapter(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 8, 16, 8),
          child: SegmentedButton<_Tab>(
            segments: [
              ButtonSegment(
                value: _Tab.open,
                label: Text('Open ${open.length}'),
              ),
              ButtonSegment(
                value: _Tab.resolved,
                label: Text('Resolved ${resolved.length}'),
              ),
            ],
            selected: {_tab},
            onSelectionChanged: (selection) =>
                setState(() => _tab = selection.first),
          ),
        ),
      ),
      if (visible.isEmpty)
        SliverFillRemaining(
          hasScrollBody: false,
          child: _tab == _Tab.open
              ? EmptyState(
                  icon: Icons.inbox_outlined,
                  title: 'No open tickets',
                  message:
                      'Something not working? Log a ticket and the team will '
                      'pick it up.',
                  action: FilledButton(
                    key: const Key('empty-new-ticket-button'),
                    onPressed: _openSubmit,
                    child: const Text('New ticket'),
                  ),
                )
              : const EmptyState(
                  icon: Icons.inbox_outlined,
                  title: 'No resolved tickets',
                ),
        )
      else
        SliverPadding(
          padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
          sliver: SliverList.separated(
            itemCount: visible.length,
            separatorBuilder: (_, _) => const SizedBox(height: 8),
            itemBuilder: (context, index) {
              final ticket = visible[index];
              return TicketCard(
                ticket: ticket,
                now: widget.now,
                onTap: () => _openTicket(ticket),
              );
            },
          ),
        ),
    ];
  }
}
