import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'widgets/activity_timeline.dart';
import 'widgets/priority_label.dart';
import 'widgets/status_chip.dart';
import 'widgets/status_progress.dart';

/// One ticket with its status, progress, details and history. It loads when it
/// opens and when the user pulls down.
class TicketPage extends StatefulWidget {
  const TicketPage({super.key, required this.api, required this.id});

  final ApiClient api;
  final int id;

  @override
  State<TicketPage> createState() => _TicketPageState();
}

class _TicketPageState extends State<TicketPage> {
  final _scroll = ScrollController();
  final _header = GlobalKey();
  Ticket? _ticket;
  String? _error;
  bool _headerGone = false;
  double? _headerHeight;

  @override
  void initState() {
    super.initState();
    _scroll.addListener(_onScroll);
    _load();
  }

  @override
  void dispose() {
    _scroll.removeListener(_onScroll);
    _scroll.dispose();
    super.dispose();
  }

  /// The bar names the ticket once its header has scrolled out of sight. The
  /// list unmounts the header past its cache extent, so keep its last height.
  void _onScroll() {
    final header = _header.currentContext?.findRenderObject() as RenderBox?;
    if (header != null) _headerHeight = header.size.height;
    final height = _headerHeight;
    if (height == null || !_scroll.hasClients) return;
    final gone = _scroll.offset >= height;
    if (gone != _headerGone) setState(() => _headerGone = gone);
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

  Future<void> _copyReference() async {
    final ticket = _ticket;
    if (ticket == null) return;
    await Clipboard.setData(ClipboardData(text: ticket.reference));
    if (!mounted) return;
    ScaffoldMessenger.of(context)
        .showSnackBar(const SnackBar(content: Text('Copied')));
  }

  Future<void> _confirmClose() async {
    final ticket = _ticket;
    if (ticket == null) return;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text('Close ${ticket.reference}?'),
        content: const Text('You cannot reopen it.'),
        actions: [
          TextButton(
            key: const Key('cancel-close'),
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            key: const Key('confirm-close'),
            onPressed: () => Navigator.pop(context, true),
            child: const Text('Close'),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    try {
      final closed = await widget.api.closeTicket(widget.id);
      if (mounted) {
        setState(() {
          _ticket = closed;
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
      appBar: AppBar(
        title: ticket != null && _headerGone ? Text(ticket.reference) : null,
      ),
      body: RefreshIndicator(onRefresh: _load, child: _body(ticket)),
      bottomNavigationBar: ticket?.status == 'resolved' ? _closeAction() : null,
    );
  }

  /// The Close ticket button, pinned above the bottom edge for a resolved
  /// ticket.
  Widget _closeAction() {
    return SafeArea(
      minimum: const EdgeInsets.fromLTRB(16, 0, 16, 16),
      child: FilledButton(
        key: const Key('close-ticket'),
        style: FilledButton.styleFrom(minimumSize: const Size.fromHeight(52)),
        onPressed: _confirmClose,
        child: const Text('Close ticket'),
      ),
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
                FilledButton(
                  key: const Key('retry-ticket'),
                  onPressed: _load,
                  child: const Text('Retry'),
                ),
              ],
            ),
          ),
        ],
      );
    }
    if (ticket == null) {
      return const Center(child: CircularProgressIndicator());
    }
    return CustomScrollView(
      key: const Key('ticket-view'),
      controller: _scroll,
      physics: const AlwaysScrollableScrollPhysics(),
      slivers: [
        SliverPadding(
          padding: const EdgeInsets.all(16),
          sliver: SliverList.list(
            children: [
              _headerSection(ticket),
              const SizedBox(height: 24),
              StatusProgress(status: ticket.status),
              const SizedBox(height: 24),
              _details(ticket),
              const SizedBox(height: 24),
              _card('Description', Text(ticket.description)),
              if (ticket.resolutionNote case final note?
                  when note.isNotEmpty) ...[
                const SizedBox(height: 24),
                _card(
                  'Resolution',
                  Text(note),
                  key: const Key('ticket-resolution'),
                ),
              ],
              const SizedBox(height: 24),
              ActivityTimeline(events: ticket.events),
            ],
          ),
        ),
      ],
    );
  }

  /// The subject, then the reference the user can copy and the status.
  Widget _headerSection(Ticket ticket) {
    final theme = Theme.of(context);

    return Column(
      key: _header,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(ticket.subject, style: theme.textTheme.headlineSmall),
        const SizedBox(height: 8),
        Row(
          children: [
            InkWell(
              key: const Key('copy-reference'),
              onTap: _copyReference,
              borderRadius: BorderRadius.circular(6),
              child: Container(
                constraints: const BoxConstraints(minHeight: 48, minWidth: 48),
                alignment: Alignment.centerLeft,
                child: Text(
                  ticket.reference,
                  style: theme.textTheme.bodyLarge?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
              ),
            ),
            const SizedBox(width: 12),
            StatusChip(
              status: ticket.status,
              size: StatusChipSize.medium,
              labelKey: const Key('ticket-status'),
            ),
          ],
        ),
      ],
    );
  }

  /// Team, priority, category and assignee, each label above its value.
  Widget _details(Ticket ticket) {
    return Card(
      margin: EdgeInsets.zero,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: _fact('Team', Text(ticket.team))),
                const SizedBox(width: 12),
                Expanded(
                  child: _fact(
                    'Priority',
                    PriorityLabel(priority: ticket.priority),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 12),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: _fact(
                    'Category',
                    Text(categoryNames[ticket.category] ?? ticket.category),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: _fact(
                    'Assigned to',
                    Text(ticket.assigneeName ?? 'Not yet assigned'),
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  /// One label and its value in the details card.
  Widget _fact(String label, Widget value) {
    final theme = Theme.of(context);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          label,
          style: theme.textTheme.labelMedium?.copyWith(
            color: theme.colorScheme.onSurfaceVariant,
          ),
        ),
        const SizedBox(height: 4),
        DefaultTextStyle.merge(style: _valueStyle(context), child: value),
      ],
    );
  }

  /// A card with a small heading and its text.
  Widget _card(String title, Widget child, {Key? key}) {
    final theme = Theme.of(context);

    return Card(
      key: key,
      margin: EdgeInsets.zero,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              title,
              style: theme.textTheme.labelMedium?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
            const SizedBox(height: 8),
            DefaultTextStyle.merge(style: _valueStyle(context), child: child),
          ],
        ),
      ),
    );
  }

  TextStyle? _valueStyle(BuildContext context) =>
      Theme.of(context).textTheme.bodyLarge;
}
