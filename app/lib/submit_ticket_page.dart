import 'package:material_ui/material_ui.dart';

import 'api.dart';

/// The form for a new ticket, in three steps: the subject and description, the
/// category and priority, then a summary to send. On success it shows the
/// reference and returns to the list with `true` when the user is done.
class SubmitTicketPage extends StatefulWidget {
  const SubmitTicketPage({super.key, required this.api});

  final ApiClient api;

  @override
  State<SubmitTicketPage> createState() => _SubmitTicketPageState();
}

class _SubmitTicketPageState extends State<SubmitTicketPage> {
  final _subject = TextEditingController();
  final _description = TextEditingController();
  String? _category;
  String? _priority;
  String? _reference;
  String? _error;
  bool _sending = false;
  int _step = 0;

  @override
  void dispose() {
    _subject.dispose();
    _description.dispose();
    super.dispose();
  }

  bool get _canGoNext {
    if (_step == 0) return _subject.text.trim().isNotEmpty;
    return _category != null && _priority != null;
  }

  void _next() {
    if (!_canGoNext) return;
    setState(() {
      _step += 1;
      _error = null;
    });
  }

  void _back() {
    if (_step == 0) {
      Navigator.of(context).pop(false);
      return;
    }
    setState(() {
      _step -= 1;
      _error = null;
    });
  }

  Future<void> _send() async {
    final subject = _subject.text.trim();
    final category = _category;
    final priority = _priority;
    if (subject.isEmpty || category == null || priority == null || _sending) {
      return;
    }
    setState(() {
      _sending = true;
      _error = null;
    });
    try {
      final ticket = await widget.api.submitTicket(
        subject: subject,
        description: _description.text,
        category: category,
        priority: priority,
      );
      if (mounted) setState(() => _reference = ticket.reference);
    } on ApiException catch (error) {
      if (mounted) setState(() => _error = error.toString());
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final reference = _reference;
    if (reference != null) return _confirmation(reference);
    return PopScope(
      canPop: _step == 0,
      onPopInvokedWithResult: (didPop, result) {
        if (!didPop) setState(() => _step -= 1);
      },
      child: Scaffold(
        appBar: AppBar(title: const Text('New ticket')),
        body: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            switch (_step) {
              0 => _detailsStep(),
              1 => _categoryStep(),
              _ => _summaryStep(),
            },
            const SizedBox(height: 24),
            Row(
              children: [
                OutlinedButton(
                  key: const Key('back-button'),
                  onPressed: _back,
                  child: const Text('Back'),
                ),
                const Spacer(),
                if (_step == 2)
                  FilledButton(
                    key: const Key('send-button'),
                    onPressed: _sending ? null : _send,
                    child: const Text('Send'),
                  )
                else
                  FilledButton(
                    key: const Key('next-button'),
                    onPressed: _canGoNext ? _next : null,
                    child: const Text('Next'),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Widget _detailsStep() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        TextField(
          key: const Key('subject-field'),
          controller: _subject,
          maxLength: 200,
          onChanged: (_) => setState(() {}),
          decoration: const InputDecoration(labelText: 'Subject'),
        ),
        const SizedBox(height: 8),
        TextField(
          key: const Key('description-field'),
          controller: _description,
          maxLines: 4,
          decoration: const InputDecoration(labelText: 'Description'),
        ),
      ],
    );
  }

  Widget _categoryStep() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        DropdownMenu<String>(
          key: const Key('category-field'),
          label: const Text('Category'),
          initialSelection: _category,
          dropdownMenuEntries: [
            for (final category in categoryNames.entries)
              DropdownMenuEntry(value: category.key, label: category.value),
          ],
          onSelected: (value) => setState(() => _category = value),
        ),
        const SizedBox(height: 16),
        DropdownMenu<String>(
          key: const Key('priority-field'),
          label: const Text('Priority'),
          initialSelection: _priority,
          dropdownMenuEntries: [
            for (final priority in priorityNames.entries)
              DropdownMenuEntry(value: priority.key, label: priority.value),
          ],
          onSelected: (value) => setState(() => _priority = value),
        ),
      ],
    );
  }

  Widget _summaryStep() {
    final error = _error;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _summaryRow('Subject', _subject.text.trim()),
        _summaryRow('Description', _description.text),
        _summaryRow('Category', categoryNames[_category] ?? ''),
        _summaryRow('Priority', priorityNames[_priority] ?? ''),
        if (error != null)
          Text(
            error,
            style: TextStyle(color: Theme.of(context).colorScheme.error),
          ),
      ],
    );
  }

  Widget _summaryRow(String label, String value) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(label, style: Theme.of(context).textTheme.labelMedium),
          Text(value),
        ],
      ),
    );
  }

  Widget _confirmation(String reference) {
    return Scaffold(
      appBar: AppBar(title: const Text('Ticket sent')),
      body: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Text('Your ticket reference is'),
            Text(reference),
            const SizedBox(height: 16),
            FilledButton(
              key: const Key('done-button'),
              onPressed: () => Navigator.of(context).pop(true),
              child: const Text('Done'),
            ),
          ],
        ),
      ),
    );
  }
}
