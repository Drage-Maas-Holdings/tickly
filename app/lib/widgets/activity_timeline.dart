import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../theme/app_theme.dart';
import '../ticket_time.dart';

/// A ticket's status changes, newest first: a coloured dot on a line, the
/// status name and when it happened in full.
class ActivityTimeline extends StatelessWidget {
  const ActivityTimeline({super.key, required this.events});

  final List<TicketEvent> events;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.extension<TicklyColors>()!;
    final ordered = events.reversed.toList();

    return Column(
      key: const Key('timeline'),
      children: [
        for (var i = 0; i < ordered.length; i++)
          IntrinsicHeight(
            child: Row(
              key: Key('event-${ordered[i].status}'),
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                SizedBox(
                  width: 16,
                  child: Column(
                    children: [
                      const SizedBox(height: 5),
                      Container(
                        width: 12,
                        height: 12,
                        decoration: BoxDecoration(
                          shape: BoxShape.circle,
                          color: colors.status(ordered[i].status),
                        ),
                      ),
                      if (i < ordered.length - 1)
                        Expanded(
                          child: Container(
                            width: 2,
                            color: theme.colorScheme.outlineVariant,
                          ),
                        ),
                    ],
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Padding(
                    padding: const EdgeInsets.only(bottom: 16),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          statusNames[ordered[i].status] ?? ordered[i].status,
                          style: theme.textTheme.bodyLarge,
                        ),
                        Text(
                          fullTime(ordered[i].at),
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: theme.colorScheme.onSurfaceVariant,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}
