import 'package:material_ui/material_ui.dart';

/// The shell every step of the new ticket flow shares: a close icon, the step
/// count, a progress bar, a scrolling body and the actions pinned below it,
/// above the keyboard.
class StepScaffold extends StatelessWidget {
  const StepScaffold({
    super.key,
    required this.step,
    required this.title,
    required this.helper,
    required this.body,
    required this.primary,
    required this.onClose,
    this.onBack,
    this.backEnabled = true,
  });

  /// Which step this is, from 1.
  final int step;

  /// How many steps the flow has.
  static const count = 3;

  /// The step's heading.
  final String title;

  /// One line under the heading that says what to do here.
  final String helper;

  /// The step's fields, which scroll.
  final Widget body;

  /// The full-width action at the bottom.
  final Widget primary;

  /// What the close icon does.
  final VoidCallback onClose;

  /// What Back does. Steps without it leave the button out.
  final VoidCallback? onBack;

  /// Whether Back responds. It stays on screen, disabled, while a send runs.
  final bool backEnabled;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final onBack = this.onBack;

    return Scaffold(
      appBar: AppBar(
        title: const Text('New ticket'),
        leading: IconButton(
          key: const Key('close-button'),
          icon: const Icon(Icons.close),
          tooltip: 'Close',
          onPressed: onClose,
        ),
      ),
      body: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Step $step of $count',
                  style: theme.textTheme.labelMedium,
                ),
                const SizedBox(height: 8),
                LinearProgressIndicator(value: step / count, minHeight: 4),
              ],
            ),
          ),
          Expanded(
            child: ListView(
              padding: const EdgeInsets.all(16),
              children: [
                Text(title, style: theme.textTheme.titleLarge),
                const SizedBox(height: 4),
                Text(
                  helper,
                  style: theme.textTheme.bodyMedium?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
                const SizedBox(height: 24),
                body,
              ],
            ),
          ),
        ],
      ),
      bottomNavigationBar: SafeArea(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Row(
            children: [
              if (onBack != null) ...[
                Expanded(
                  child: OutlinedButton(
                    key: const Key('back-button'),
                    onPressed: backEnabled ? onBack : null,
                    child: const Text('Back'),
                  ),
                ),
                const SizedBox(width: 12),
              ],
              Expanded(child: primary),
            ],
          ),
        ),
      ),
    );
  }
}
