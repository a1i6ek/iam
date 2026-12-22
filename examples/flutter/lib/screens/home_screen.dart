import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../auth.dart';
import 'account_page.dart';
import 'notes_page.dart';
import 'profile_page.dart';

/// Signed in: who the person is, their notes, and their IAM account.
class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key, required this.auth, required this.api});
  final Auth auth;
  final Api api;

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  int _tab = 0;

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: const Text('Flutter example'),
      actions: [TextButton(onPressed: widget.auth.signOut, child: const Text('Sign out'))],
    ),
    body: switch (_tab) {
      0 => ProfilePage(auth: widget.auth, api: widget.api),
      1 => NotesPage(api: widget.api),
      _ => AccountPage(auth: widget.auth, api: widget.api),
    },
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
