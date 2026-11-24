import 'package:material_ui/material_ui.dart';

import 'api.dart';

/// The list of items, with a field to add one. It loads the list when it opens.
class ItemsPage extends StatefulWidget {
  const ItemsPage({super.key, required this.api});

  final ApiClient api;

  @override
  State<ItemsPage> createState() => _ItemsPageState();
}

class _ItemsPageState extends State<ItemsPage> {
  final _name = TextEditingController();
  List<Item>? _items;
  String? _error;
  bool _saving = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final items = await widget.api.listItems();
      if (mounted) setState(() => _items = items);
    } on ApiException catch (error) {
      if (mounted) setState(() => _error = error.toString());
    }
  }

  Future<void> _add() async {
    final name = _name.text.trim();
    if (name.isEmpty || _saving) return;
    setState(() => _saving = true);
    try {
      final item = await widget.api.createItem(name);
      if (!mounted) return;
      setState(() => _items = [...?_items, item]);
      _name.clear();
    } on ApiException catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(error.toString())));
      }
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Items')),
      body: Column(
        children: [
          Expanded(child: _list()),
          SafeArea(
            child: Padding(
              padding: const EdgeInsets.all(8),
              child: Row(
                children: [
                  Expanded(
                    child: TextField(
                      key: const Key('name-field'),
                      controller: _name,
                      decoration: const InputDecoration(labelText: 'New item'),
                      onSubmitted: (_) => _add(),
                    ),
                  ),
                  IconButton(
                    key: const Key('add-button'),
                    tooltip: 'Add',
                    icon: const Icon(Icons.add),
                    onPressed: _saving ? null : _add,
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _list() {
    if (_error != null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Padding(
              padding: const EdgeInsets.all(16),
              child: Text(_error!, textAlign: TextAlign.center),
            ),
            FilledButton(onPressed: _load, child: const Text('Retry')),
          ],
        ),
      );
    }
    final items = _items;
    if (items == null) return const Center(child: CircularProgressIndicator());
    if (items.isEmpty) return const Center(child: Text('No items yet'));
    return ListView(
      children: [for (final item in items) ListTile(title: Text(item.name))],
    );
  }
}
