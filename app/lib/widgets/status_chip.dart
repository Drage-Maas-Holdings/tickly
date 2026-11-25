import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../theme/app_theme.dart';

/// How much room a [StatusChip] takes: small in lists, medium in a header.
enum StatusChipSize { small, medium }

/// A status as a tinted pill with the status colour and its name.
class StatusChip extends StatelessWidget {
  const StatusChip({
    super.key,
    required this.status,
    this.size = StatusChipSize.small,
    this.labelKey,
  });

  /// The API's status key.
  final String status;

  final StatusChipSize size;

  /// A key for the label, for tests that read the status text.
  final Key? labelKey;

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).extension<TicklyColors>()!;
    final textTheme = Theme.of(context).textTheme;
    final style =
        (size == StatusChipSize.medium
                ? textTheme.labelLarge
                : textTheme.labelMedium)!
            .copyWith(color: colors.status(status));

    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: 8,
        vertical: size == StatusChipSize.medium ? 4 : 2,
      ),
      decoration: BoxDecoration(
        color: colors.statusBackground(status),
        borderRadius: BorderRadius.circular(6),
      ),
      child: Text(statusNames[status] ?? status, key: labelKey, style: style),
    );
  }
}
