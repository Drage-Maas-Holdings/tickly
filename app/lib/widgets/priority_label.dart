import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../theme/app_theme.dart';

/// A priority as its signal-bars icon and the priority word.
///
/// The bars take the priority colour; the word keeps the theme's text colour so
/// it stays readable in both themes.
class PriorityLabel extends StatelessWidget {
  const PriorityLabel({super.key, required this.priority});

  /// The API's priority key.
  final String priority;

  static const _icons = <String, IconData>{
    'low': Icons.signal_cellular_alt_1_bar,
    'medium': Icons.signal_cellular_alt_2_bar,
    'high': Icons.signal_cellular_alt,
  };

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).extension<TicklyColors>()!;

    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(
          _icons[priority] ?? Icons.signal_cellular_alt_1_bar,
          size: 16,
          color: colors.priority(priority),
        ),
        const SizedBox(width: 4),
        Text(priorityNames[priority] ?? priority),
      ],
    );
  }
}
