import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../auth.dart';
import '../widgets.dart';

/// The person's IAM account, managed in the app. Every call goes to the
/// app's API (/api/account…), which calls IAM's My API for the person; IAM
/// decides what may change (a wrong password, a session that is not theirs).
class AccountPage extends StatefulWidget {
  const AccountPage({super.key, required this.auth, required this.api});
  final Auth auth;
  final Api api;

  @override
  State<AccountPage> createState() => _AccountPageState();
}

class _AccountPageState extends State<AccountPage> {
  final _firstName = TextEditingController();
  final _lastName = TextEditingController();
  late Future<_Account> _account = _load();
  String? _message;
  bool _failed = false;

  Future<_Account> _load() async {
    final answers = await Future.wait([
      widget.api.get('/api/account'),
      widget.api.get('/api/account/sessions'),
      widget.api.get('/api/account/connections'),
      widget.api.get('/api/account/applications'),
    ]);
    final user = answers[0]['user'] as Map<String, dynamic>;
    _firstName.text = '${user['first_name'] ?? ''}';
    _lastName.text = '${user['last_name'] ?? ''}';
    return _Account(
      user: user,
      sessions: answers[1]['sessions'] as List? ?? [],
      connections: answers[2]['connections'] as List? ?? [],
      applications: answers[3]['applications'] as List? ?? [],
    );
  }

  /// Runs a change, says how it went, and loads the account again.
  Future<void> _run(Future<void> Function() work, String done) async {
    try {
      await work();
      if (!mounted) return;
      setState(() {
        _message = done;
        _failed = false;
        _account = _load();
      });
    } on ApiException catch (e) {
      setState(() {
        _message = e.message;
        _failed = true;
      });
    }
  }

  @override
  void dispose() {
    _firstName.dispose();
    _lastName.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Loaded<_Account>(
    future: _account,
    builder: (account) {
      final user = account.user;
      return ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (_message != null) _failed ? ErrorText(_message!) : Text(_message!),
          Section(
            title: 'Profile',
            children: [
              Text('${user['email'] ?? ''} ${user['phone'] ?? ''} · @${user['username']}'.trim()),
              TextField(
                controller: _firstName,
                decoration: const InputDecoration(labelText: 'First name'),
              ),
              TextField(
                controller: _lastName,
                decoration: const InputDecoration(labelText: 'Last name'),
              ),
              const SizedBox(height: 8),
              Align(
                alignment: Alignment.centerLeft,
                child: FilledButton(
                  onPressed: () => _run(
                    () => widget.api.patch('/api/account', {
                      'first_name': _firstName.text.trim(),
                      'last_name': _lastName.text.trim(),
                    }),
                    'Saved.',
                  ),
                  child: const Text('Save'),
                ),
              ),
            ],
          ),
          // A password goes only with an address: an account that signs in
          // by codes or providers alone has none to change.
          if (user['has_password'] == true)
            Section(
              title: 'Password',
              children: [
                Align(
                  alignment: Alignment.centerLeft,
                  child: OutlinedButton(onPressed: _changePassword, child: const Text('Change password')),
                ),
              ],
            ),
          Section(
            title: 'Signed in with',
            children: [
              if (account.connections.isEmpty) const Text('No social accounts.'),
              for (final connection in account.connections)
                ListTile(
                  leading: const Icon(Icons.link),
                  title: Text('${connection['provider']}'),
                  subtitle: Text('${connection['email'] ?? ''}'),
                ),
            ],
          ),
          Section(
            title: 'Where you are signed in',
            children: [
              for (final session in account.sessions)
                ListTile(
                  title: Text('${session['user_agent']}', maxLines: 1, overflow: TextOverflow.ellipsis),
                  subtitle: Text('${session['ip']} · last used ${_date(session['last_used_at'])}'),
                  trailing: session['current'] == true
                      ? const Text('This one')
                      : TextButton(
                          onPressed: () => _run(
                            () => widget.api.delete('/api/account/sessions/${session['id']}'),
                            'Signed out there.',
                          ),
                          child: const Text('Sign out'),
                        ),
                ),
            ],
          ),
          Section(
            title: 'Apps with access',
            children: [
              if (account.applications.isEmpty) const Text('None.'),
              for (final app in account.applications)
                ListTile(
                  title: Text('${app['name']}'),
                  subtitle: Text((app['scopes'] as List? ?? []).join(' ')),
                  trailing: TextButton(
                    onPressed: () async {
                      if (!await confirm(context, 'Take away ${app['name']}\'s access?', yes: 'Remove')) return;
                      await _run(
                        () => widget.api.delete(
                          '/api/account/applications/${Uri.encodeComponent('${app['client_id']}')}',
                        ),
                        'Removed.',
                      );
                    },
                    child: const Text('Remove'),
                  ),
                ),
            ],
          ),
          Section(
            title: 'Delete account',
            children: [
              if (user['delete_after'] != null) ...[
                Text('Your account will be deleted on ${_date(user['delete_after'])}. Until then it works as before.'),
                const SizedBox(height: 8),
                Align(
                  alignment: Alignment.centerLeft,
                  child: FilledButton(
                    onPressed: () => _run(() => widget.api.delete('/api/account/deletion'), 'Your account stays.'),
                    child: const Text('Keep my account'),
                  ),
                ),
              ] else ...[
                const Text('Your account is deleted a week after you ask, and you can change your mind until then.'),
                const SizedBox(height: 8),
                Align(
                  alignment: Alignment.centerLeft,
                  child: OutlinedButton(
                    style: OutlinedButton.styleFrom(foregroundColor: Theme.of(context).colorScheme.error),
                    onPressed: () => _deleteAccount(hasPassword: user['has_password'] == true),
                    child: const Text('Delete my account'),
                  ),
                ),
              ],
            ],
          ),
        ],
      );
    },
  );

  Future<void> _changePassword() async {
    final current = TextEditingController();
    final next = TextEditingController();
    final yes = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Change password'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: current,
              obscureText: true,
              decoration: const InputDecoration(labelText: 'Current password'),
            ),
            TextField(
              controller: next,
              obscureText: true,
              decoration: const InputDecoration(labelText: 'New password'),
            ),
          ],
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Cancel')),
          FilledButton(onPressed: () => Navigator.pop(context, true), child: const Text('Change')),
        ],
      ),
    );
    if (yes != true) return;
    try {
      await widget.api.post('/api/account/password', {'current_password': current.text, 'new_password': next.text});
      // A new password ends every refresh token of the account, this app's
      // too: drop the tokens and sign in again.
      await widget.auth.forget();
    } on ApiException catch (e) {
      setState(() {
        _message = e.message;
        _failed = true;
      });
    }
  }

  Future<void> _deleteAccount({required bool hasPassword}) async {
    final password = TextEditingController();
    final yes = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Delete your account?'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Text('It is deleted in a week. We email you, and you can keep it until then.'),
            if (hasPassword)
              TextField(
                controller: password,
                obscureText: true,
                decoration: const InputDecoration(labelText: 'Your password'),
              ),
          ],
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Cancel')),
          FilledButton(onPressed: () => Navigator.pop(context, true), child: const Text('Delete in a week')),
        ],
      ),
    );
    if (yes != true) return;
    await _run(
      () => widget.api.delete('/api/account', hasPassword ? {'current_password': password.text} : null),
      'Your account will be deleted in a week.',
    );
  }

  static String _date(Object? iso) {
    final date = DateTime.tryParse('$iso')?.toLocal();
    if (date == null) return '';
    return '${date.year}-${_two(date.month)}-${_two(date.day)} ${_two(date.hour)}:${_two(date.minute)}';
  }

  static String _two(int n) => n.toString().padLeft(2, '0');
}

class _Account {
  _Account({required this.user, required this.sessions, required this.connections, required this.applications});
  final Map<String, dynamic> user;
  final List<dynamic> sessions;
  final List<dynamic> connections;
  final List<dynamic> applications;
}
