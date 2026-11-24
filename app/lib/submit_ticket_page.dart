import 'package:material_ui/material_ui.dart';

import 'api.dart';

/// The form for a new ticket. On success it shows the reference and returns to the
/// list with `true` when the user is done.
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
  bool _sending = false;

  @override
  void dispose() {
    _subject.dispose();
    _description.dispose();
    super.dispose();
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
      if (mounted) setState(() => _reference = ticket.reference);
    } on ApiException catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(error.toString())));
      }
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final reference = _reference;
    if (reference != null) return _confirmation(reference);
    return Scaffold(
      appBar: AppBar(title: const Text('New ticket')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          TextField(
            key: const Key('subject-field'),
            controller: _subject,
            maxLength: 200,
            decoration: const InputDecoration(labelText: 'Subject'),
          ),
          const SizedBox(height: 8),
          TextField(
            key: const Key('description-field'),
            controller: _description,
            maxLines: 4,
            decoration: const InputDecoration(labelText: 'Description'),
          ),
          const SizedBox(height: 16),
          DropdownMenu<String>(
            key: const Key('category-field'),
            label: const Text('Category'),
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
            dropdownMenuEntries: [
              for (final priority in priorityNames.entries)
                DropdownMenuEntry(value: priority.key, label: priority.value),
            ],
            onSelected: (value) => setState(() => _priority = value),
          ),
          const SizedBox(height: 24),
          FilledButton(
            key: const Key('send-button'),
            onPressed: _sending ? null : _send,
            child: const Text('Send'),
          ),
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
