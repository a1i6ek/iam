import 'dart:convert';
import 'dart:math';

import 'package:crypto/crypto.dart';

/// What IAM refused, in its own sentence; [code] names the problem
/// (`invalid_code`, `rate_limited`, `terms_required`, …) where it has one.
class SignInException implements Exception {
  SignInException(this.message, {this.code});
  final String message;
  final String? code;
  @override
  String toString() => message;
}

/// The secrets one sign-in is bound to, made on the device and never sent
/// before their time: PKCE's verifier (RFC 7636) only to the token endpoint,
/// the state checked on the way back, the nonce checked in the ID token.
class Pkce {
  Pkce({Random? random}) : _random = random ?? Random.secure() {
    verifier = _randomString(64);
    state = _randomString(32);
    nonce = _randomString(32);
  }

  final Random _random;
  late final String verifier;
  late final String state;
  late final String nonce;

  /// S256: the verifier's SHA-256, base64url without padding. Every IAM
  /// client uses it, confidential ones too.
  String get challenge => challengeOf(verifier);

  static String challengeOf(String verifier) =>
      base64UrlEncode(sha256.convert(ascii.encode(verifier)).bytes).replaceAll('=', '');

  /// The code a browser sign-in came back with, at the app's redirect URI,
  /// once its state is this sign-in's.
  String codeFrom(String redirect) {
    final query = Uri.parse(redirect).queryParameters;
    if (query['error'] != null) {
      throw SignInException(query['error_description'] ?? query['error']!, code: query['error']);
    }
    if (query['state'] != state) throw SignInException('The sign-in came back for another request');
    final code = query['code'];
    if (code == null || code.isEmpty) throw SignInException('The sign-in came back without a code');
    return code;
  }

  String _randomString(int length) {
    const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~';
    return List.generate(length, (_) => alphabet[_random.nextInt(alphabet.length)]).join();
  }
}
