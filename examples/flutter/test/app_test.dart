import 'package:flutter_test/flutter_test.dart';
import 'package:iam_examples/auth.dart';

void main() {
  test('the ID token\'s claims are read for display', () {
    // header.payload.signature, the payload {"sub":"ada","preferred_username":"ada"}.
    const idToken = 'eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiJhZGEiLCJwcmVmZXJyZWRfdXNlcm5hbWUiOiJhZGEifQ.c2ln';
    final tokens = Tokens(accessToken: 'a', idToken: idToken, expiresAt: DateTime.now());
    expect(tokens.claims['sub'], 'ada');
    expect(tokens.claims['preferred_username'], 'ada');
  });

  test('tokens survive being stored and read back', () {
    final tokens = Tokens(accessToken: 'a', refreshToken: 'r', idToken: 'i', expiresAt: DateTime.utc(2030));
    final back = Tokens.fromJson(tokens.toJson());
    expect((back.accessToken, back.refreshToken, back.idToken, back.expiresAt), ('a', 'r', 'i', DateTime.utc(2030)));
  });

  test('a token without an ID token has no claims', () {
    expect(Tokens(accessToken: 'a', expiresAt: DateTime.now()).claims, isEmpty);
  });
}
