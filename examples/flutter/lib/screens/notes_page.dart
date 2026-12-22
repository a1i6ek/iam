import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../widgets.dart';

/// The person's notes, and everyone's for a moderator. The app shows what
/// the token allows, but the API decides: a button shown by mistake still
/// gets a 403.
class NotesPage extends StatefulWidget {
  const NotesPage({super.key, required this.api});
  final Api api;

  @override
  State<NotesPage> createState() => _NotesPageState();
}

class _NotesPageState extends State<NotesPage> {
  final _text = TextEditingController();
  late Future<_Notes> _notes = _load();
  String? _error;

  /// Everyone's notes where the token holds notes.manage, else one's own.
  Future<_Notes> _load() async {
    final me = await widget.api.get('/api/me');
    final scopes = [for (final scope in me['token']?['scopes'] as List? ?? []) '$scope'];
    final moderator = scopes.contains('notes.manage');
    final answer = await widget.api.get(moderator ? '/api/admin/notes' : '/api/notes');
    return _Notes(subject: '${me['token']?['sub']}', moderator: moderator, notes: answer['notes'] as List? ?? []);
  }

  Future<void> _run(Future<void> Function() work) async {
    try {
      await work();
      setState(() {
        _error = null;
        _notes = _load();
      });
    } on ApiException catch (e) {
      setState(() => _error = e.message);
    }
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Column(
    children: [
      Padding(
        padding: const EdgeInsets.all(16),
        child: Row(
          children: [
            Expanded(
              child: TextField(
                controller: _text,
                decoration: const InputDecoration(labelText: 'A note'),
              ),
            ),
            const SizedBox(width: 8),
            FilledButton(
              onPressed: () => _run(() async {
                if (_text.text.trim().isEmpty) return;
                await widget.api.post('/api/notes', {'text': _text.text.trim()});
                _text.clear();
              }),
              child: const Text('Add'),
            ),
          ],
        ),
      ),
      if (_error != null) Padding(padding: const EdgeInsets.symmetric(horizontal: 16), child: ErrorText(_error!)),
      Expanded(
        child: Loaded<_Notes>(
          future: _notes,
          builder: (page) => ListView(
            children: [
              if (page.moderator)
                const ListTile(
                  leading: Icon(Icons.shield_outlined),
                  title: Text('Everyone\'s notes'),
                  subtitle: Text('Your token holds notes.manage: you may delete any of them.'),
                ),
              if (page.notes.isEmpty) const ListTile(title: Text('No notes yet.')),
              for (final note in page.notes)
                ListTile(
                  title: Text('${note['text']}'),
                  subtitle: Text(note['owner'] == page.subject ? 'Yours' : 'By ${note['owner']}'),
                  trailing: note['owner'] == page.subject || page.moderator
                      ? IconButton(
                          tooltip: 'Delete',
                          icon: const Icon(Icons.delete_outline),
                          onPressed: () => _run(() => widget.api.delete('/api/notes/${note['id']}')),
                        )
                      : null,
                ),
            ],
          ),
        ),
      ),
    ],
  );
}

class _Notes {
  _Notes({required this.subject, required this.moderator, required this.notes});
  final String subject;
  final bool moderator;
  final List<dynamic> notes;
}
