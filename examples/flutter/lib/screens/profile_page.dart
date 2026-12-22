import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../auth.dart';
import '../widgets.dart';

/// Who signed in, as the app sees it (the ID token) and as the API sees it
/// (the access token, and IAM's userinfo): the scopes the token carries are
/// the person's permissions, the roles where they come from.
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
        final scopes = [for (final scope in me['token']?['scopes'] as List? ?? []) '$scope'];
        final roles = [for (final role in me['token']?['roles'] as List? ?? []) '$role'];
        return ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Section(
              title: 'From the ID token',
              children: [
                ListTile(title: const Text('Subject (sub)'), subtitle: Text('${claims['sub']}')),
                ListTile(title: const Text('Username'), subtitle: Text('${claims['preferred_username'] ?? ''}')),
              ],
            ),
            Section(
              title: 'What the API sees (GET /api/me)',
              children: [
                ListTile(
                  title: const Text('Email or phone, from IAM\'s userinfo'),
                  subtitle: Text('${userinfo['email'] ?? userinfo['phone_number'] ?? ''}'),
                ),
                ListTile(
                  title: const Text('Roles'),
                  subtitle: Text(roles.isEmpty ? 'None in the token' : roles.join(', ')),
                ),
              ],
            ),
            Section(
              title: 'Permissions (the token\'s scopes)',
              children: [
                for (final (scope, what) in const [
                  ('notes.read', 'See your notes'),
                  ('notes.write', 'Add and delete your notes'),
                  ('notes.manage', 'See and delete everyone\'s notes'),
                  ('my.read', 'See your account'),
                  ('my.write', 'Change your account'),
                ])
                  ListTile(
                    dense: true,
                    leading: Icon(
                      scopes.contains(scope) ? Icons.check_circle_outline : Icons.block,
                      color: scopes.contains(scope) ? Colors.green : Theme.of(context).disabledColor,
                    ),
                    title: Text(what),
                    subtitle: Text(scope),
                  ),
              ],
            ),
          ],
        );
      },
    );
  }
}
