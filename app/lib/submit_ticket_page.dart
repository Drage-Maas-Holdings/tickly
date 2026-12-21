import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'ticket_page.dart';
import 'widgets/step_scaffold.dart';

/// The form for a new ticket, in three steps on [StepScaffold]: the subject and
/// description, the category and priority, then a review to send. A missing
/// field is reported when the person taps on, never by a disabled button.
class SubmitTicketPage extends StatefulWidget {
  const SubmitTicketPage({super.key, required this.api});

  final ApiClient api;

  @override
  State<SubmitTicketPage> createState() => _SubmitTicketPageState();
}

/// One icon per category, in the order [categoryNames] lists them.
const _categoryIcons = {
  'access': Icons.vpn_key_outlined,
  'hardware': Icons.build_outlined,
  'software': Icons.apps_outlined,
  'other': Icons.more_horiz,
};

/// The line under the priority choice that explains what each one means.
const _priorityHelpers = {
  'low': "It's a nuisance, but you can keep working.",
  'medium': "It slows you down, but there's a way around it for now.",
  'high': "You can't work, or several people are affected.",
};

class _SubmitTicketPageState extends State<SubmitTicketPage> {
  final _subject = TextEditingController();
  final _description = TextEditingController();
  final _subjectFocus = FocusNode();
  final _categoryAnchor = GlobalKey();
  final _priorityAnchor = GlobalKey();
  String? _category;
  String? _priority;
  String? _subjectError;
  String? _categoryError;
  String? _priorityError;
  Ticket? _sent;
  int _step = 0;
  bool _returnToReview = false;
  bool _sending = false;

  @override
  void initState() {
    super.initState();
    _subjectFocus.addListener(_onSubjectFocus);
  }

  @override
  void dispose() {
    _subjectFocus.removeListener(_onSubjectFocus);
    _subjectFocus.dispose();
    _subject.dispose();
    _description.dispose();
    super.dispose();
  }

  /// A subject error shows once the person leaves an empty field, not while
  /// they are still typing in it.
  void _onSubjectFocus() {
    if (_subjectFocus.hasFocus) return;
    final message = _subject.text.trim().isEmpty ? 'Enter a subject' : null;
    if (message != _subjectError) setState(() => _subjectError = message);
  }

  bool get _hasContent =>
      _subject.text.trim().isNotEmpty ||
      _description.text.trim().isNotEmpty ||
      _category != null ||
      _priority != null;

  /// Moves on, naming whatever is missing instead of disabling the button.
  void _next() {
    if (_step == 0) {
      if (_subject.text.trim().isEmpty) {
        setState(() => _subjectError = 'Enter a subject');
        _subjectFocus.requestFocus();
        return;
      }
      setState(() {
        _subjectError = null;
        _step = _returnToReview ? 2 : 1;
        _returnToReview = false;
      });
      return;
    }

    if (_returnToReview) {
      setState(() {
        _step = 2;
        _returnToReview = false;
      });
      return;
    }

    final missingCategory = _category == null;
    final missingPriority = _category != null && _priority == null;
    if (missingCategory || missingPriority) {
      setState(() {
        _categoryError = missingCategory ? 'Choose a category' : null;
        _priorityError = missingPriority ? 'Choose a priority' : null;
      });
      final anchor = missingCategory ? _categoryAnchor : _priorityAnchor;
      WidgetsBinding.instance.addPostFrameCallback((_) => _scrollTo(anchor));
      return;
    }

    setState(() {
      _categoryError = null;
      _priorityError = null;
      _step = 2;
    });
  }

  /// Brings a choice the person has to make into view.
  void _scrollTo(GlobalKey anchor) {
    final context = anchor.currentContext;
    if (context == null) return;
    Scrollable.ensureVisible(
      context,
      duration: const Duration(milliseconds: 200),
      alignment: 0.1,
    );
  }

  void _back() {
    setState(() {
      _step -= 1;
      _categoryError = null;
      _priorityError = null;
    });
  }

  /// Opens the step holding the reviewed values, with its action named
  /// "Back to review".
  void _edit(int step) {
    setState(() {
      _step = step;
      _returnToReview = true;
    });
  }

  Future<void> _close() async {
    if (!_hasContent) {
      Navigator.of(context).pop(false);
      return;
    }
    final discard = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Discard this ticket?'),
        content: const Text('What you entered will be lost.'),
        actions: [
          TextButton(
            key: const Key('keep-editing'),
            onPressed: () => Navigator.of(context).pop(false),
            child: const Text('Keep editing'),
          ),
          TextButton(
            key: const Key('discard-ticket'),
            onPressed: () => Navigator.of(context).pop(true),
            child: const Text('Discard'),
          ),
        ],
      ),
    );
    if ((discard ?? false) && mounted) Navigator.of(context).pop(false);
  }

  Future<void> _send() async {
    final subject = _subject.text.trim();
    final category = _category;
    final priority = _priority;
    if (subject.isEmpty || category == null || priority == null || _sending) {
      return;
    }

    setState(() => _sending = true);
    try {
      final ticket = await widget.api.submitTicket(
        subject: subject,
        description: _description.text,
        category: category,
        priority: priority,
      );
      if (mounted) setState(() => _sent = ticket);
    } on ApiException catch (error) {
      if (!mounted) return;
      final message = error.status == 0
          ? "Couldn't send. Check your connection and try again."
          : error.toString();
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(message),
          action: SnackBarAction(
            key: const Key('retry-send'),
            label: 'Retry',
            onPressed: _send,
          ),
        ),
      );
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final sent = _sent;
    if (sent != null) return _confirmation(sent);

    return PopScope(
      canPop: _step == 0,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop && _step > 0 && !_sending) _back();
      },
      child: StepScaffold(
        step: _step + 1,
        title: switch (_step) {
          0 => "What's the problem?",
          1 => 'Help us route it',
          _ => 'Check and send',
        },
        helper: switch (_step) {
          0 =>
            'A short subject and a few details help the team sort it faster.',
          1 => 'Pick the area it belongs to and how much it slows you down.',
          _ => 'Check the details, then send it to the team.',
        },
        onClose: _close,
        onBack: _step == 0 ? null : _back,
        backEnabled: !_sending,
        primary: _primaryAction(),
        body: switch (_step) {
          0 => _detailsStep(),
          1 => _categoryStep(),
          _ => _reviewStep(),
        },
      ),
    );
  }

  Widget _primaryAction() {
    if (_step == 2) {
      return FilledButton(
        key: const Key('send-button'),
        onPressed: _sending ? null : _send,
        child: _sending
            ? const SizedBox(
                width: 20,
                height: 20,
                child: CircularProgressIndicator(strokeWidth: 2),
              )
            : const Text('Send ticket'),
      );
    }
    return FilledButton(
      key: const Key('next-button'),
      onPressed: _sending ? null : _next,
      child: Text(_returnToReview ? 'Back to review' : 'Next'),
    );
  }

  Widget _detailsStep() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        TextField(
          key: const Key('subject-field'),
          controller: _subject,
          focusNode: _subjectFocus,
          maxLength: 200,
          textCapitalization: TextCapitalization.sentences,
          textInputAction: TextInputAction.next,
          onChanged: (value) {
            if (_subjectError != null && value.trim().isNotEmpty) {
              setState(() => _subjectError = null);
            }
          },
          decoration: InputDecoration(
            labelText: 'Subject',
            hintText: 'e.g. Printer on level 2 not printing',
            errorText: _subjectError,
          ),
        ),
        const SizedBox(height: 8),
        TextField(
          key: const Key('description-field'),
          controller: _description,
          minLines: 6,
          maxLines: 12,
          textCapitalization: TextCapitalization.sentences,
          decoration: const InputDecoration(
            labelText: 'Description',
            hintText: "What happened, where, and what you've already tried.",
            alignLabelWithHint: true,
          ),
        ),
      ],
    );
  }

  Widget _categoryStep() {
    final theme = Theme.of(context);
    final categoryError = _categoryError;
    final priority = _priority;
    final priorityError = _priorityError;
    // A grid stops working as a picker once there are more cards than a phone
    // shows at once, so a long list becomes a full-width dropdown.
    final manyCategories = categoryNames.length > 8;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text('Category', style: theme.textTheme.labelLarge),
        const SizedBox(height: 8),
        SizedBox(
          key: _categoryAnchor,
          child: manyCategories
              ? DropdownMenu<String>(
                  key: const Key('category-field'),
                  expandedInsets: EdgeInsets.zero,
                  initialSelection: _category,
                  label: const Text('Category'),
                  dropdownMenuEntries: [
                    for (final category in categoryNames.entries)
                      DropdownMenuEntry(
                        value: category.key,
                        label: category.value,
                      ),
                  ],
                  onSelected: (value) => setState(() {
                    _category = value;
                    _categoryError = null;
                  }),
                )
              : GridView.count(
                  key: const Key('category-field'),
                  shrinkWrap: true,
                  physics: const NeverScrollableScrollPhysics(),
                  crossAxisCount: 2,
                  mainAxisSpacing: 8,
                  crossAxisSpacing: 8,
                  childAspectRatio: 2.6,
                  children: [
                    for (final category in categoryNames.entries)
                      _categoryCard(category.key, category.value),
                  ],
                ),
        ),
        if (categoryError != null) _errorText(categoryError),
        const SizedBox(height: 24),
        Text('Priority', style: theme.textTheme.labelLarge),
        const SizedBox(height: 8),
        SizedBox(
          key: _priorityAnchor,
          child: SegmentedButton<String>(
            key: const Key('priority-field'),
            segments: [
              for (final entry in priorityNames.entries)
                ButtonSegment(value: entry.key, label: Text(entry.value)),
            ],
            selected: {?priority},
            emptySelectionAllowed: true,
            expandedInsets: EdgeInsets.zero,
            style: const ButtonStyle(
              minimumSize: WidgetStatePropertyAll(Size(0, 48)),
            ),
            onSelectionChanged: (selection) => setState(() {
              _priority = selection.isEmpty ? null : selection.first;
              _priorityError = null;
            }),
          ),
        ),
        if (priority != null)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Text(
              _priorityHelpers[priority]!,
              style: theme.textTheme.bodyMedium?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
          ),
        if (priorityError != null) _errorText(priorityError),
      ],
    );
  }

  Widget _categoryCard(String category, String name) {
    final theme = Theme.of(context);
    final selected = _category == category;

    return Card(
      margin: EdgeInsets.zero,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: BorderSide(
          color: selected
              ? theme.colorScheme.primary
              : theme.colorScheme.outlineVariant,
          width: selected ? 2 : 1,
        ),
      ),
      child: InkWell(
        key: Key('category-$category'),
        borderRadius: BorderRadius.circular(12),
        onTap: () => setState(() {
          _category = category;
          _categoryError = null;
        }),
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Row(
            children: [
              Icon(
                _categoryIcons[category] ?? Icons.category_outlined,
                size: 20,
                color: selected
                    ? theme.colorScheme.primary
                    : theme.colorScheme.onSurfaceVariant,
              ),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  name,
                  style: theme.textTheme.labelLarge,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              if (selected) ...[
                const SizedBox(width: 4),
                Icon(Icons.check, size: 20, color: theme.colorScheme.primary),
              ],
            ],
          ),
        ),
      ),
    );
  }

  Widget _reviewStep() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _reviewCard(
          title: 'Problem',
          onEdit: () => _edit(0),
          children: [
            _reviewRow('Subject', _subject.text.trim()),
            if (_description.text.trim().isNotEmpty)
              _reviewRow('Description', _description.text.trim()),
          ],
        ),
        const SizedBox(height: 12),
        _reviewCard(
          title: 'Routing',
          onEdit: () => _edit(1),
          children: [
            _reviewRow('Category', categoryNames[_category] ?? ''),
            _reviewRow('Priority', priorityNames[_priority] ?? ''),
          ],
        ),
      ],
    );
  }

  Widget _reviewCard({
    required String title,
    required VoidCallback onEdit,
    required List<Widget> children,
  }) {
    final theme = Theme.of(context);

    return Card(
      margin: EdgeInsets.zero,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 8, 16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(title, style: theme.textTheme.titleMedium),
                ),
                TextButton(
                  key: Key('edit-${title.toLowerCase()}'),
                  onPressed: onEdit,
                  style: TextButton.styleFrom(minimumSize: const Size(0, 48)),
                  child: const Text('Edit'),
                ),
              ],
            ),
            ...children,
          ],
        ),
      ),
    );
  }

  Widget _reviewRow(String label, String value) {
    final theme = Theme.of(context);

    return Padding(
      padding: const EdgeInsets.only(right: 8, bottom: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            label,
            style: theme.textTheme.labelMedium?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          Text(value, style: theme.textTheme.bodyLarge),
        ],
      ),
    );
  }

  Widget _errorText(String message) {
    return Padding(
      padding: const EdgeInsets.only(top: 8),
      child: Text(
        message,
        style: TextStyle(color: Theme.of(context).colorScheme.error),
      ),
    );
  }

  Widget _confirmation(Ticket ticket) {
    final theme = Theme.of(context);

    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) Navigator.of(context).pop(true);
      },
      child: Scaffold(
        body: SafeArea(
          child: Center(
            child: SingleChildScrollView(
              padding: const EdgeInsets.all(24),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(
                    Icons.check_circle_outline,
                    size: 64,
                    color: theme.colorScheme.primary,
                  ),
                  const SizedBox(height: 16),
                  Text('Ticket sent', style: theme.textTheme.headlineSmall),
                  const SizedBox(height: 8),
                  Text(ticket.reference, style: theme.textTheme.titleLarge),
                  const SizedBox(height: 32),
                  SizedBox(
                    width: double.infinity,
                    child: FilledButton(
                      key: const Key('view-ticket-button'),
                      onPressed: () => Navigator.of(context).pushReplacement(
                        MaterialPageRoute(
                          builder: (_) =>
                              TicketPage(api: widget.api, id: ticket.id),
                        ),
                        result: true,
                      ),
                      child: const Text('View ticket'),
                    ),
                  ),
                  const SizedBox(height: 12),
                  SizedBox(
                    width: double.infinity,
                    child: OutlinedButton(
                      key: const Key('done-button'),
                      onPressed: () => Navigator.of(context).pop(true),
                      child: const Text('Done'),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
