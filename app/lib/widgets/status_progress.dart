import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../theme/app_theme.dart';

/// The five steps a ticket passes on its way to resolved. Closed counts as past
/// all of them.
const _steps = ['submitted', 'triaged', 'assigned', 'in_progress', 'resolved'];

/// Where a ticket is in its lifecycle: five dots joined by a line, with the
/// steps behind it filled, the current one ringed and the rest muted.
class StatusProgress extends StatelessWidget {
  const StatusProgress({super.key, required this.status});

  /// The API's status key.
  final String status;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.extension<TicklyColors>()!;
    final accent = colors.status(status);
    final closed = status == 'closed';
    final current = closed ? _steps.length : _steps.indexOf(status);

    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (var i = 0; i < _steps.length; i++)
          Expanded(
            child: _Step(
              name: statusNames[_steps[i]]!,
              done: closed || i < current,
              current: i == current,
              accent: accent,
              line: theme.colorScheme.outlineVariant,
              future: theme.colorScheme.onSurfaceVariant,
              first: i == 0,
              last: i == _steps.length - 1,
              leftFilled: closed || i <= current,
              rightFilled: closed || i < current,
            ),
          ),
      ],
    );
  }
}

/// One dot and its label, with the half-lines that join it to its neighbours.
class _Step extends StatelessWidget {
  const _Step({
    required this.name,
    required this.done,
    required this.current,
    required this.accent,
    required this.line,
    required this.future,
    required this.first,
    required this.last,
    required this.leftFilled,
    required this.rightFilled,
  });

  final String name;
  final bool done;
  final bool current;
  final Color accent;
  final Color line;
  final Color future;
  final bool first;
  final bool last;
  final bool leftFilled;
  final bool rightFilled;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final label = current
        ? '$name, current step'
        : done
        ? '$name, done'
        : name;

    return Column(
      children: [
        Row(
          children: [
            Expanded(child: _half(line, leftFilled, first)),
            Semantics(
              container: true,
              label: label,
              child: Container(
                width: 16,
                height: 16,
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: done ? accent : null,
                  border: Border.all(
                    color: done || current ? accent : future,
                    width: 2,
                  ),
                ),
              ),
            ),
            Expanded(child: _half(line, rightFilled, last)),
          ],
        ),
        const SizedBox(height: 8),
        Text(
          name,
          style: theme.textTheme.labelMedium?.copyWith(
            color: done || current
                ? theme.colorScheme.onSurface
                : theme.colorScheme.onSurfaceVariant,
          ),
          textAlign: TextAlign.center,
          maxLines: 2,
        ),
      ],
    );
  }

  /// Half of the line between two dots. The ends of the row have none.
  Widget _half(Color line, bool filled, bool end) {
    if (end) return const SizedBox.shrink();
    return Container(height: 2, color: filled ? accent : line);
  }
}
