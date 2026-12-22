import 'dart:convert';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:iam_examples/auth.dart';
import 'package:iam_examples/native_sign_in.dart';
import 'package:iam_examples/oauth.dart';
import 'package:iam_examples/screens/sign_in_screen.dart';
import 'package:material_ui/material_ui.dart' show MaterialApp, TextField;

/// One request IAM received, its body decoded.
typedef Received = ({String path, Map<String, dynamic> body});

/// A stand-in for IAM's native API: [answers] by path, each a status and a
/// body; everything sent is kept in [received].
MockClient fakeIam(Map<String, (int, Map<String, dynamic>)> answers, List<Received> received) =>
    MockClient((request) async {
      final path = request.url.path;
      received.add((path: path, body: jsonDecode(request.body) as Map<String, dynamic>));
      final (status, body) = answers[path] ?? (404, {'detail': 'no such call'});
      return http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});
    });

const started = {
  'request': 'req-1',
  'application': {'name': 'Notes'},
  'login': {
    'steps': ['identifier', 'email_code', 'phone_code', 'password', 'social'],
    'allow_registration': true,
    'allow_password_reset': true,
  },
  'providers': [
    {'slug': 'google', 'name': 'Google', 'kind': 'google', 'browser_url': 'https://iam/oauth2/social/google/start'},
  ],
};

void main() {
  group('PKCE', () {
    test('the challenge is S256: the RFC\'s own example (RFC 7636, appendix B)', () {
      expect(
        Pkce.challengeOf('dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk'),
        'E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM',
      );
    });

    test('each sign-in gets its own secrets', () {
      final (one, two) = (Pkce(), Pkce());
      expect(one.verifier, hasLength(64));
      expect(one.verifier, isNot(two.verifier));
      expect(one.state, isNot(two.state));
    });

    test('a redirect is taken only with this sign-in\'s state', () {
      final pkce = Pkce();
      expect(pkce.codeFrom('com.example.iamexamples:/callback?code=c1&state=${pkce.state}'), 'c1');
      for (final (name, redirect) in [
        ('another state', 'com.example.iamexamples:/callback?code=c1&state=other'),
        ('no code', 'com.example.iamexamples:/callback?state=${pkce.state}'),
        ('an error', 'com.example.iamexamples:/callback?error=access_denied&state=${pkce.state}'),
      ]) {
        expect(() => pkce.codeFrom(redirect), throwsA(isA<SignInException>()), reason: name);
      }
    });
  });

  group('native sign-in', () {
    test('start sends the authorization request with the PKCE challenge, never the verifier', () async {
      final received = <Received>[];
      final flow = NativeSignIn(client: fakeIam({'/api/v1/native/start': (201, started)}, received));
      final answer = await flow.start();

      final body = received.single.body;
      expect(body['code_challenge'], flow.pkce.challenge);
      expect(body['code_challenge_method'], 'S256');
      expect(body['response_type'], 'code');
      expect(body['state'], flow.pkce.state);
      expect(body.values, isNot(contains(flow.pkce.verifier)));
      expect(body.containsKey('login_hint'), isFalse);

      expect(answer.applicationName, 'Notes');
      expect((answer.offersCode, answer.offersPassword, answer.allowRegistration), (true, true, true));
      expect(answer.providers.single.name, 'Google');
    });

    test('a code goes to an address or a number, and comes back to its own call', () async {
      for (final (identifier, sent, checkedAt) in [
        (
          'ada@example.com',
          {
            'kind': 'email',
            'code': {'handle': 'h1', 'email': 'a***@example.com', 'resend_after': 60, 'code_length': 6},
          },
          '/api/v1/native/email/code',
        ),
        (
          '+996700000000',
          {
            'kind': 'phone',
            'phone': {'handle': 'h1', 'phone': '+996 *** 00', 'channel': 'telegram', 'code_length': 6},
          },
          '/api/v1/native/phone/code',
        ),
      ]) {
        final received = <Received>[];
        final flow = NativeSignIn(
          client: fakeIam({
            '/api/v1/native/start': (201, started),
            '/api/v1/native/login/start': (200, sent),
            checkedAt: (200, {'status': 'authorized', 'code': 'c1', 'state': 'st'}),
          }, received),
        );
        await flow.start();
        final code = await flow.sendCode(' $identifier ');
        final step = await flow.submitCode(code, '000000', acceptTerms: true);

        expect(received[1].body, {'request': 'req-1', 'identifier': identifier});
        expect(received[2].path, checkedAt);
        expect(received[2].body, {'handle': 'h1', 'code': '000000', 'accept_terms': true});
        expect((step.status, step.code), ('authorized', 'c1'));
      }
    });

    test('IAM\'s refusal comes back in its own sentence', () async {
      final flow = NativeSignIn(
        client: fakeIam({
          '/api/v1/native/start': (201, started),
          '/api/v1/native/password': (401, {'code': 'invalid_credentials', 'detail': 'Wrong email or password.'}),
        }, []),
      );
      await flow.start();
      await expectLater(
        flow.password('ada@example.com', 'wrong'),
        throwsA(isA<SignInException>().having((e) => e.message, 'message', 'Wrong email or password.')),
      );
    });

    test('every step IAM may answer is read', () {
      final secondFactor = SignInStep.fromJson({'status': 'second_factor', 'second_factor': 'sf'});
      final consent = SignInStep.fromJson({
        'status': 'consent',
        'consent': {
          'scopes': [
            {'name': 'notes.read', 'description': 'Read your notes'},
            {'name': 'phone', 'description': ''},
          ],
        },
      });
      final refused = SignInStep.fromJson({'status': 'refused', 'error': 'access_denied', 'error_description': 'No'});
      expect(secondFactor.secondFactor, 'sf');
      expect(consent.scopes, ['Read your notes', 'phone']);
      expect(refused.error, 'No');
    });
  });

  group('tokens', () {
    test('the ID token\'s claims are read for display', () {
      // header.payload.signature, the payload {"sub":"ada","preferred_username":"ada"}.
      const idToken = 'eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiJhZGEiLCJwcmVmZXJyZWRfdXNlcm5hbWUiOiJhZGEifQ.c2ln';
      final tokens = Tokens(accessToken: 'a', idToken: idToken, expiresAt: DateTime.now());
      expect(tokens.claims['sub'], 'ada');
      expect(tokens.claims['preferred_username'], 'ada');
    });

    test('tokens survive being stored and read back', () {
      final tokens = Tokens(
        accessToken: 'a',
        refreshToken: 'r',
        idToken: 'i',
        expiresAt: DateTime.utc(2030),
        inBrowser: true,
      );
      final back = Tokens.fromJson(tokens.toJson());
      expect(
        (back.accessToken, back.refreshToken, back.idToken, back.expiresAt, back.inBrowser),
        ('a', 'r', 'i', DateTime.utc(2030), true),
      );
    });

    test('a token without an ID token has no claims', () {
      expect(Tokens(accessToken: 'a', expiresAt: DateTime.now()).claims, isEmpty);
    });
  });

  group('the token exchange', () {
    setUp(() => FlutterSecureStorage.setMockInitialValues({}));

    // An ID token as IAM's token endpoint answers it; the tests run without
    // config, so the issuer and client ID are empty.
    String idToken(Map<String, Object> claims) =>
        'h.${base64Url.encode(utf8.encode(jsonEncode({'iss': '', 'aud': '', 'sub': 'ada', ...claims}))).replaceAll('=', '')}.s';

    test('trades the code with the verifier, and keeps the tokens', () async {
      final pkce = Pkce();
      Map<String, String>? form;
      final auth = Auth(
        client: MockClient((request) async {
          form = request.bodyFields;
          return http.Response(
            jsonEncode({
              'access_token': 'at',
              'refresh_token': 'rt',
              'expires_in': 900,
              'id_token': idToken({'nonce': pkce.nonce}),
            }),
            200,
          );
        }),
      );
      await auth.exchange(code: 'c1', pkce: pkce);

      expect(form?['grant_type'], 'authorization_code');
      expect(form?['code'], 'c1');
      expect(form?['code_verifier'], pkce.verifier);
      expect((auth.signedIn, auth.tokens?.accessToken, auth.tokens?.claims['sub']), (true, 'at', 'ada'));
    });

    test('refuses an ID token from another sign-in', () async {
      final auth = Auth(
        client: MockClient(
          (_) async => http.Response(
            jsonEncode({
              'access_token': 'at',
              'id_token': idToken({'nonce': 'other'}),
            }),
            200,
          ),
        ),
      );
      await expectLater(auth.exchange(code: 'c1', pkce: Pkce()), throwsA(isA<SignInException>()));
      expect(auth.signedIn, isFalse);
    });

    test('a refused refresh signs out; an unreachable IAM does not', () async {
      final expired = Tokens(accessToken: 'old', refreshToken: 'rt', expiresAt: DateTime(2000));
      FlutterSecureStorage.setMockInitialValues({'iam_tokens': jsonEncode(expired.toJson())});

      final refused = Auth(client: MockClient((_) async => http.Response(jsonEncode({'error': 'invalid_grant'}), 400)));
      await refused.restore();
      expect(await refused.accessToken(), isNull);
      expect(refused.signedIn, isFalse);

      FlutterSecureStorage.setMockInitialValues({'iam_tokens': jsonEncode(expired.toJson())});
      final offline = Auth(client: MockClient((_) async => throw http.ClientException('offline')));
      await offline.restore();
      await expectLater(offline.accessToken(), throwsA(isA<http.ClientException>()));
      expect(offline.signedIn, isTrue);
    });
  });

  testWidgets('the sign-in screens follow what the flow offers, from one field to the code', (tester) async {
    FlutterSecureStorage.setMockInitialValues({});
    final received = <Received>[];
    final client = fakeIam({
      '/api/v1/native/start': (201, started),
      '/api/v1/native/login/start': (
        200,
        {
          'kind': 'email',
          'code': {'handle': 'h1', 'email': 'a***@example.com', 'code_length': 6},
        },
      ),
      '/api/v1/native/email/code': (400, {'code': 'invalid_code', 'detail': 'That code is wrong.'}),
    }, received);

    await tester.pumpWidget(
      MaterialApp(
        home: SignInScreen(
          auth: Auth(client: client),
          newSignIn: () => NativeSignIn(client: client),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Sign in to Notes'), findsOneWidget);
    expect(find.text('Continue with Google'), findsOneWidget);
    expect(find.text('Sign in with a password'), findsOneWidget);

    await tester.enterText(find.byType(TextField), 'ada@example.com');
    await tester.tap(find.text('Continue'));
    await tester.pumpAndSettle();
    expect(find.text('We sent it to a***@example.com.'), findsOneWidget);

    // The whole code goes once its last digit is in.
    await tester.enterText(find.byType(TextField), '123456');
    await tester.pumpAndSettle();
    expect(received.last.path, '/api/v1/native/email/code');
    expect(find.text('That code is wrong.'), findsOneWidget);
  });

  testWidgets('a refused sign-in starts over and says why', (tester) async {
    FlutterSecureStorage.setMockInitialValues({});
    final received = <Received>[];
    final client = fakeIam({
      '/api/v1/native/start': (201, started),
      '/api/v1/native/login/start': (
        200,
        {
          'kind': 'email',
          'code': {'handle': 'h1', 'email': 'a***@example.com', 'code_length': 6},
        },
      ),
      '/api/v1/native/email/code': (
        200,
        {'status': 'refused', 'error': 'access_denied', 'error_description': 'This account cannot sign in here.'},
      ),
    }, received);

    await tester.pumpWidget(
      MaterialApp(
        home: SignInScreen(
          auth: Auth(client: client),
          newSignIn: () => NativeSignIn(client: client),
        ),
      ),
    );
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), 'ada@example.com');
    await tester.tap(find.text('Continue'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), '000000');
    await tester.pumpAndSettle();

    expect(received.where((r) => r.path == '/api/v1/native/start'), hasLength(2));
    expect(find.text('Sign in to Notes'), findsOneWidget);
    expect(find.text('This account cannot sign in here.'), findsOneWidget);
  });
}
