import 'package:flutter_appauth/flutter_appauth.dart';
import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'auth.dart';
import 'config.dart';

Future<void> main() async {
  // Secure storage is a platform channel: the binding comes first.
  WidgetsFlutterBinding.ensureInitialized();
  final auth = Auth();
  await auth.restore();
  runApp(ExampleApp(auth: auth));
}

class ExampleApp extends StatelessWidget {
  const ExampleApp({super.key, required this.auth, this.api});

  final Auth auth;
  final Api? api;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'IAM · Flutter example',
      theme: ThemeData(colorSchemeSeed: const Color(0xFF2475D6), useMaterial3: true),
      home: ListenableBuilder(
        listenable: auth,
        builder: (context, _) {
          if (Config.missing.isNotEmpty) return MissingConfig(names: Config.missing);
          return auth.signedIn ? Home(auth: auth, api: api ?? Api(auth)) : SignIn(auth: auth);
        },
      ),
    );
  }
}

class MissingConfig extends StatelessWidget {
  const MissingConfig({super.key, required this.names});
  final List<String> names;

  @override
  Widget build(BuildContext context) => Scaffold(
    body: Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Text('Run with --dart-define-from-file=config/dev.json. Missing: ${names.join(', ')}'),
      ),
    ),
  );
}

class SignIn extends StatefulWidget {
  const SignIn({super.key, required this.auth});
  final Auth auth;

  @override
  State<SignIn> createState() => _SignInState();
}

class _SignInState extends State<SignIn> {
  String? _error;
  bool _busy = false;

  Future<void> _signIn() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await widget.auth.signIn();
    } on FlutterAppAuthUserCancelledException {
      // The person closed the browser: nothing went wrong.
    } on FlutterAppAuthPlatformException catch (e) {
      if (mounted) setState(() => _error = e.platformErrorDetails.errorDescription ?? e.message);
    } on Exception catch (e) {
      if (mounted) setState(() => _error = '$e');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    body: Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text('Sign in with IAM', style: Theme.of(context).textTheme.headlineSmall),
            const SizedBox(height: 8),
            const Text(
              'The system browser opens IAM\'s sign-in pages; the app gets the tokens back.',
              textAlign: TextAlign.center,
            ),
            const SizedBox(height: 24),
            FilledButton(onPressed: _busy ? null : _signIn, child: const Text('Sign in')),
            if (_error != null) ...[
              const SizedBox(height: 16),
              Text(_error!, style: TextStyle(color: Theme.of(context).colorScheme.error)),
            ],
          ],
        ),
      ),
    ),
  );
}

class Home extends StatefulWidget {
  const Home({super.key, required this.auth, required this.api});
  final Auth auth;
  final Api api;

  @override
  State<Home> createState() => _HomeState();
}

class _HomeState extends State<Home> {
  int _tab = 0;

  @override
  Widget build(BuildContext context) {
    final pages = [
      ProfilePage(auth: widget.auth, api: widget.api),
      NotesPage(api: widget.api),
      AccountPage(api: widget.api),
    ];
    return Scaffold(
      appBar: AppBar(
        title: const Text('Flutter example'),
        actions: [TextButton(onPressed: widget.auth.signOut, child: const Text('Sign out'))],
      ),
      body: pages[_tab],
      bottomNavigationBar: NavigationBar(
        selectedIndex: _tab,
        onDestinationSelected: (tab) => setState(() => _tab = tab),
        destinations: const [
          NavigationDestination(icon: Icon(Icons.person_outline), label: 'Profile'),
          NavigationDestination(icon: Icon(Icons.notes), label: 'Notes'),
          NavigationDestination(icon: Icon(Icons.manage_accounts_outlined), label: 'Account'),
        ],
      ),
    );
  }
}

/// Shows a future's answer, its error, or that it is loading.
class Loaded<T> extends StatelessWidget {
  const Loaded({super.key, required this.future, required this.builder});
  final Future<T> future;
  final Widget Function(T value) builder;

  @override
  Widget build(BuildContext context) => FutureBuilder<T>(
    future: future,
    builder: (context, snapshot) {
      if (snapshot.hasError) {
        return Center(
          child: Text('${snapshot.error}', style: TextStyle(color: Theme.of(context).colorScheme.error)),
        );
      }
      if (!snapshot.hasData) return const Center(child: CircularProgressIndicator());
      return builder(snapshot.data as T);
    },
  );
}

class ProfilePage extends StatelessWidget {
  const ProfilePage({super.key, required this.auth, required this.api});
  final Auth auth;
  final Api api;

  @override
  Widget build(BuildContext context) {
    final claims = auth.tokens?.claims ?? {};
    return Loaded<dynamic>(
      future: api.get('/api/me'),
      builder: (me) {
        final userinfo = (me['userinfo'] as Map?) ?? {};
        final scopes = ((me['token']?['scopes'] as List?) ?? []).join(' ');
        return ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Text('From the ID token', style: Theme.of(context).textTheme.titleMedium),
            ListTile(title: const Text('Subject'), subtitle: Text('${claims['sub']}')),
            ListTile(title: const Text('Username'), subtitle: Text('${claims['preferred_username'] ?? ''}')),
            const Divider(),
            Text('What the API sees (GET /api/me)', style: Theme.of(context).textTheme.titleMedium),
            ListTile(title: const Text('Email, from IAM\'s userinfo'), subtitle: Text('${userinfo['email'] ?? ''}')),
            ListTile(title: const Text('Scopes'), subtitle: Text(scopes)),
          ],
        );
      },
    );
  }
}

class NotesPage extends StatefulWidget {
  const NotesPage({super.key, required this.api});
  final Api api;

  @override
  State<NotesPage> createState() => _NotesPageState();
}

class _NotesPageState extends State<NotesPage> {
  final _text = TextEditingController();
  late Future<dynamic> _notes = widget.api.get('/api/notes');
  String? _error;

  Future<void> _add() async {
    final text = _text.text.trim();
    if (text.isEmpty) return;
    try {
      await widget.api.post('/api/notes', {'text': text});
      _text.clear();
      setState(() {
        _error = null;
        _notes = widget.api.get('/api/notes');
      });
    } on ApiException catch (e) {
      setState(() => _error = e.message);
    }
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
            FilledButton(onPressed: _add, child: const Text('Add')),
          ],
        ),
      ),
      if (_error != null) Text(_error!, style: TextStyle(color: Theme.of(context).colorScheme.error)),
      Expanded(
        child: Loaded<dynamic>(
          future: _notes,
          builder: (answer) {
            final notes = (answer['notes'] as List?) ?? [];
            if (notes.isEmpty) return const Center(child: Text('No notes yet.'));
            return ListView(children: [for (final note in notes) ListTile(title: Text('${note['text']}'))]);
          },
        ),
      ),
    ],
  );
}

class AccountPage extends StatefulWidget {
  const AccountPage({super.key, required this.api});
  final Api api;

  @override
  State<AccountPage> createState() => _AccountPageState();
}

class _AccountPageState extends State<AccountPage> {
  final _first = TextEditingController();
  final _last = TextEditingController();
  late Future<List<dynamic>> _account = _load();
  String? _message;

  Future<List<dynamic>> _load() async {
    final answers = await Future.wait([widget.api.get('/api/account'), widget.api.get('/api/account/sessions')]);
    final user = answers[0]['user'];
    _first.text = '${user['first_name'] ?? ''}';
    _last.text = '${user['last_name'] ?? ''}';
    return answers;
  }

  Future<void> _run(Future<void> Function() work, String done) async {
    try {
      await work();
      setState(() {
        _message = done;
        _account = _load();
      });
    } on ApiException catch (e) {
      setState(() => _message = e.message);
    }
  }

  @override
  Widget build(BuildContext context) => Loaded<List<dynamic>>(
    future: _account,
    builder: (answers) {
      final user = answers[0]['user'];
      final sessions = (answers[1]['sessions'] as List?) ?? [];
      return ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text('${user['email'] ?? user['phone']} · @${user['username']}'),
          TextField(
            controller: _first,
            decoration: const InputDecoration(labelText: 'First name'),
          ),
          TextField(
            controller: _last,
            decoration: const InputDecoration(labelText: 'Last name'),
          ),
          const SizedBox(height: 8),
          Align(
            alignment: Alignment.centerLeft,
            child: FilledButton(
              onPressed: () => _run(
                () => widget.api.patch('/api/account', {'first_name': _first.text, 'last_name': _last.text}),
                'Saved',
              ),
              child: const Text('Save'),
            ),
          ),
          if (_message != null) Padding(padding: const EdgeInsets.only(top: 8), child: Text(_message!)),
          const Divider(height: 32),
          Text('Where you are signed in', style: Theme.of(context).textTheme.titleMedium),
          for (final session in sessions)
            ListTile(
              title: Text('${session['user_agent']}', maxLines: 1, overflow: TextOverflow.ellipsis),
              subtitle: Text('${session['ip']} · last used ${session['last_used_at']}'),
              trailing: TextButton(
                onPressed: () =>
                    _run(() => widget.api.delete('/api/account/sessions/${session['id']}'), 'Signed out there'),
                child: const Text('Sign out'),
              ),
            ),
        ],
      );
    },
  );
}
