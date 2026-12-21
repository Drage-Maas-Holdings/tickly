import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../ticket_time.dart';
import 'priority_label.dart';
import 'status_chip.dart';

/// One ticket in the home list: its subject and status, then its reference and
/// age, then its priority and team. The whole card opens the ticket.
class TicketCard extends StatelessWidget {
  const TicketCard({
    super.key,
    required this.ticket,
    required this.now,
    required this.onTap,
  });

  final TicketSummary ticket;

  /// The clock the card reads for the relative time.
  final DateTime Function() now;

  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final muted = theme.colorScheme.onSurfaceVariant;

    return Card(
      margin: EdgeInsets.zero,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        key: Key('ticket-${ticket.id}'),
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Text(
                      ticket.subject,
                      style: theme.textTheme.titleMedium,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  const SizedBox(width: 8),
                  StatusChip(
                    key: Key('status-${ticket.id}'),
                    status: ticket.status,
                  ),
                ],
              ),
              const SizedBox(height: 8),
              Text(
                '${ticket.reference} · '
                '${relativeTime(ticket.createdAt, now())}',
                style: theme.textTheme.bodySmall?.copyWith(color: muted),
              ),
              const SizedBox(height: 8),
              Row(
                children: [
                  PriorityLabel(priority: ticket.priority),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Text(
                      ticket.team,
                      style: theme.textTheme.bodyMedium?.copyWith(color: muted),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
