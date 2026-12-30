import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:iam_examples/api.dart';
import 'package:iam_examples/auth.dart';
import 'package:iam_examples/config.dart';
import 'package:iam_examples/main.dart';
import 'package:iam_examples/native_sign_in.dart';
import 'package:iam_examples/oauth.dart';
import 'package:material_ui/material_ui.dart';

// The real app against a real IAM and a real API: every screen, every request.
// Run by examples/e2e/run.sh, which starts both. Only the phone itself is
// stood in for: its secure storage and its browser.

/// In development mode IAM sends nothing, and every sign-in code is this.
const code = '000000';

String newEmail(String name) => '$name-${Random.secure().nextInt(1 << 32).toRadixString(16)}@example.com';

/// Real HTTP, each connection closed once used: one kept open holds a timer,
/// which a widget test takes for something the app forgot.
class RealRequests extends HttpOverrides {
  @override
  HttpClient createHttpClient(SecurityContext? context) => super.createHttpClient(context)..idleTimeout = Duration.zero;
}

void main() {
  setUp(() {
    // flutter_test answers every HTTP call 400 unless told otherwise.
    HttpOverrides.global = RealRequests();
    // ignore: invalid_use_of_visible_for_testing_member, this is a test
    FlutterSecureStorage.setMockInitialValues({});
  });

  /// Lets the app's real requests finish, until [finder] is on the screen.
  Future<void> waitFor(WidgetTester tester, Finder finder) async {
    for (var tries = 0; tries < 100; tries++) {
      await tester.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
      await tester.pump(const Duration(milliseconds: 100));
      if (finder.evaluate().isNotEmpty) return;
    }
    final seen = [for (final text in tester.widgetList<Text>(find.byType(Text))) text.data].nonNulls;
    fail('$finder never came. On the screen: ${seen.join(' | ')}');
  }

  Future<void> tap(WidgetTester tester, Finder finder) async {
    // To the middle of the screen, clear of the bars over it.
    await Scrollable.maybeOf(tester.element(finder))?.position
        .ensureVisible(tester.renderObject(finder), alignment: 0.5);
    await tester.pump(const Duration(milliseconds: 300));
    await tester.tap(finder);
    await tester.pump();
  }

  Future<Auth> openApp(WidgetTester tester) async {
    tester.view.physicalSize = const Size(1080, 2400);
    addTearDown(tester.view.reset);
    final auth = (await tester.runAsync(() async => Auth()))!;
    await tester.pumpWidget(ExampleApp(auth: auth));
    await waitFor(tester, find.text('Sign in to Examples Flutter'));
    return auth;
  }

  Future<void> signIn(WidgetTester tester, String email) async {
    await tester.enterText(find.widgetWithText(TextField, 'Email or phone number'), email);
    await tap(tester, find.widgetWithText(FilledButton, 'Continue'));
    await waitFor(tester, find.text('Enter the code'));
    await tester.enterText(find.widgetWithText(TextField, 'Code'), code);
    await tap(tester, find.widgetWithText(FilledButton, 'Continue'));
    // The profile, answered: IAM's roles, through the API.
    await waitFor(tester, find.text('notes-user'));
  }

  testWidgets('a new person signs in on the app\'s own screens, keeps notes, and signs out', (tester) async {
    final email = newEmail('ada');
    final auth = await openApp(tester);
    await signIn(tester, email);

    expect(find.text(email), findsWidgets);

    await tap(tester, find.text('Notes'));
    await waitFor(tester, find.text('No notes yet.'));
    await tester.enterText(find.widgetWithText(TextField, 'A note'), 'Buy milk');
    await tap(tester, find.widgetWithText(FilledButton, 'Add'));
    await waitFor(tester, find.text('Yours'));
    expect(find.widgetWithText(ListTile, 'Buy milk'), findsOneWidget);
    await tap(tester, find.byTooltip('Delete'));
    await waitFor(tester, find.text('No notes yet.'));

    final refreshToken = auth.tokens!.refreshToken!;
    await tap(tester, find.text('Sign out'));
    await waitFor(tester, find.text('Sign in to Examples Flutter'));
    expect(auth.signedIn, isFalse);

    // Signed out at IAM too: the refresh token is dead.
    final answer = await tester.runAsync(
      () => http.post(
        Uri.parse('${Config.issuer}/oauth2/token'),
        body: {'grant_type': 'refresh_token', 'refresh_token': refreshToken, 'client_id': Config.clientId},
      ),
    );
    expect((answer!.statusCode, jsonDecode(answer.body)['error']), (400, 'invalid_grant'));
  });

  testWidgets('a wrong code is refused in IAM\'s own words, and the right one still works', (tester) async {
    await openApp(tester);
    await tester.enterText(find.widgetWithText(TextField, 'Email or phone number'), newEmail('grace'));
    await tap(tester, find.widgetWithText(FilledButton, 'Continue'));
    await waitFor(tester, find.text('Enter the code'));
    await tester.enterText(find.widgetWithText(TextField, 'Code'), '123456');
    await tap(tester, find.widgetWithText(FilledButton, 'Continue'));
    await waitFor(tester, find.textContaining('not the one we sent'));
    expect(find.text('Flutter example'), findsNothing);

    await tester.enterText(find.widgetWithText(TextField, 'Code'), code);
    await tap(tester, find.widgetWithText(FilledButton, 'Continue'));
    // The profile, answered: IAM's roles, through the API.
    await waitFor(tester, find.text('notes-user'));
  });

  testWidgets('the account screen changes the name in IAM', (tester) async {
    await openApp(tester);
    await signIn(tester, newEmail('ada'));
    await tap(tester, find.text('Account'));
    await waitFor(tester, find.widgetWithText(TextField, 'First name'));
    await tester.enterText(find.widgetWithText(TextField, 'First name'), 'Ada');
    await tester.enterText(find.widgetWithText(TextField, 'Last name'), 'Lovelace');
    await tap(tester, find.widgetWithText(FilledButton, 'Save'));
    await waitFor(tester, find.text('Saved.'));
    await waitFor(tester, find.text('This one'));
  });

  test('a sign-in is kept while the app is closed, and its token refreshed', () async {
    final flow = NativeSignIn();
    await flow.start();
    final step = await flow.submitCode(await flow.sendCode(newEmail('ada')), code, acceptTerms: true);
    final auth = Auth();
    await auth.exchange(code: step.code!, pkce: flow.pkce);

    final reopened = Auth();
    await reopened.restore();
    final before = reopened.tokens!;
    expect(before.accessToken, auth.tokens!.accessToken);

    final fresh = await reopened.accessToken(force: true);
    expect(fresh, isNot(before.accessToken));
    expect(reopened.tokens!.refreshToken, isNot(before.refreshToken));
    final me = await Api(reopened).get('/api/me') as Map<String, dynamic>;
    expect(me['token']['sub'], before.claims['sub']);
    expect(me['token']['scopes'], contains('notes.read'));
    expect(me['token']['scopes'], isNot(contains('notes.manage')));
  });

  test('a code is worth nothing without the verifier that began the sign-in', () async {
    final flow = NativeSignIn();
    await flow.start();
    final step = await flow.submitCode(await flow.sendCode(newEmail('ada')), code, acceptTerms: true);
    await expectLater(Auth().exchange(code: step.code!, pkce: Pkce()), throwsA(isA<SignInException>()));
  });
}
