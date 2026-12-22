import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'auth.dart';
import 'config.dart';
import 'native_sign_in.dart';
import 'screens/home_screen.dart';
import 'screens/sign_in_screen.dart';

Future<void> main() async {
  // Secure storage is a platform channel: the binding comes first.
  WidgetsFlutterBinding.ensureInitialized();
  final auth = Auth();
  await auth.restore();
  runApp(ExampleApp(auth: auth));
}

/// Signed out: the sign-in screens. Signed in: the app. Auth says which.
class ExampleApp extends StatelessWidget {
  const ExampleApp({super.key, required this.auth, this.api, this.newSignIn = NativeSignIn.new});

  final Auth auth;
  final Api? api;
  final NativeSignIn Function() newSignIn;

  @override
  Widget build(BuildContext context) => MaterialApp(
    title: 'IAM · Flutter example',
    theme: ThemeData(colorSchemeSeed: const Color(0xFF2475D6), useMaterial3: true),
    home: ListenableBuilder(
      listenable: auth,
      builder: (context, _) {
        if (Config.missing.isNotEmpty) return MissingConfig(names: Config.missing);
        return auth.signedIn
            ? HomeScreen(auth: auth, api: api ?? Api(auth))
            : SignInScreen(auth: auth, newSignIn: newSignIn);
      },
    ),
  );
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
