import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_web_auth_2/flutter_web_auth_2.dart';
import 'package:http/http.dart' as http;

import 'config.dart';
import 'oauth.dart';

/// The tokens one sign-in holds.
class Tokens {
  Tokens({required this.accessToken, this.refreshToken, this.idToken, required this.expiresAt, this.inBrowser = false});

  final String accessToken;
  final String? refreshToken;

  /// Kept to name the session when signing out (id_token_hint).
  final String? idToken;
  final DateTime expiresAt;

  /// Signed in through the system browser, which keeps a session at IAM of
  /// its own: signing out ends it there too.
  final bool inBrowser;

  /// The ID token's claims: who signed in, for display. It came straight
  /// from IAM's token endpoint over TLS, and [Auth.exchange] checked its
  /// issuer, audience and nonce; the API checks the access token itself.
  Map<String, dynamic> get claims => decodeClaims(idToken);

  Map<String, String> toJson() => {
    'access_token': accessToken,
    'refresh_token': ?refreshToken,
    'id_token': ?idToken,
    'expires_at': expiresAt.toIso8601String(),
    'in_browser': '$inBrowser',
  };

  static Tokens fromJson(Map<String, dynamic> json) => Tokens(
    accessToken: json['access_token'] as String,
    refreshToken: json['refresh_token'] as String?,
    idToken: json['id_token'] as String?,
    expiresAt: DateTime.parse(json['expires_at'] as String),
    inBrowser: json['in_browser'] == 'true',
  );
}

/// A JWT's payload, unchecked: for display, and for the checks [Auth.exchange]
/// makes on an ID token fresh from the token endpoint.
Map<String, dynamic> decodeClaims(String? jwt) {
  final parts = jwt?.split('.');
  if (parts == null || parts.length != 3) return {};
  return jsonDecode(utf8.decode(base64Url.decode(base64Url.normalize(parts[1])))) as Map<String, dynamic>;
}

/// Opens [url] in the system browser and answers the address it was sent
/// back to, once it reaches [callbackScheme].
typedef Browser = Future<String> Function(String url, String callbackScheme);

Future<String> _systemBrowser(String url, String callbackScheme) =>
    FlutterWebAuth2.authenticate(url: url, callbackUrlScheme: callbackScheme);

/// The person's sign-in: tokens from IAM, kept in the platform's secure
/// storage (Keychain, Android Keystore), refreshed as they run out.
///
/// Two ways in, both the authorization code flow with PKCE:
///  - [signInWithBrowser]: IAM's own sign-in pages in the system browser.
///    Nothing to build: every way in IAM offers is there.
///  - the app's own screens (sign_in_screen.dart) through IAM's native
///    sign-in API, ending in a code that [exchange] trades for tokens.
///
/// Every call is a plain HTTP request, so each step of OAuth is in sight.
class Auth extends ChangeNotifier {
  Auth({http.Client? client, FlutterSecureStorage? storage, Browser? browser})
    : _client = client ?? http.Client(),
      _storage = storage ?? const FlutterSecureStorage(),
      _browser = browser ?? _systemBrowser;

  static const _key = 'iam_tokens';

  final http.Client _client;
  final FlutterSecureStorage _storage;
  final Browser _browser;

  Tokens? _tokens;
  Tokens? get tokens => _tokens;
  bool get signedIn => _tokens != null;

  /// The redirect URI's scheme, which the browser returns to.
  static String get callbackScheme => Uri.parse(Config.redirectUri).scheme;

  /// Picks up the last sign-in, if the app was closed while signed in.
  Future<void> restore() async {
    final saved = await _storage.read(key: _key);
    if (saved != null) _tokens = Tokens.fromJson(jsonDecode(saved) as Map<String, dynamic>);
    notifyListeners();
  }

  /// Signs in on IAM's sign-in pages, in the system browser.
  Future<void> signInWithBrowser() async {
    final pkce = Pkce();
    final url = Uri.parse('${Config.issuer}/oauth2/authorize').replace(
      queryParameters: {
        'client_id': Config.clientId,
        'redirect_uri': Config.redirectUri,
        'response_type': 'code',
        'scope': Config.scopes.join(' '),
        // The token is for the API: its identifier as resource (RFC 8707).
        'resource': Config.apiAudience,
        'state': pkce.state,
        'nonce': pkce.nonce,
        'code_challenge': pkce.challenge,
        'code_challenge_method': 'S256',
      },
    );
    final redirect = await _browser(url.toString(), callbackScheme);
    await exchange(code: pkce.codeFrom(redirect), pkce: pkce, inBrowser: true);
  }

  /// Signs in with a social provider in the system browser, under a native
  /// sign-in: IAM's browser URL for the provider (from /native/start) ends at
  /// the redirect URI with a code for that sign-in's verifier.
  Future<void> signInWithProvider(String browserUrl, Pkce pkce) async {
    final redirect = await _browser(browserUrl, callbackScheme);
    await exchange(code: pkce.codeFrom(redirect), pkce: pkce, inBrowser: true);
  }

  /// Trades an authorization code for tokens, proving with the verifier of
  /// the sign-in it came from. A native sign-in ends here, and so does a
  /// social one through a provider's browser URL ([inBrowser]).
  Future<void> exchange({required String code, required Pkce pkce, bool inBrowser = false}) async {
    final answer = await _token({
      'grant_type': 'authorization_code',
      'code': code,
      'redirect_uri': Config.redirectUri,
      'code_verifier': pkce.verifier,
      'resource': Config.apiAudience,
    });
    final claims = decodeClaims(answer['id_token'] as String?);
    final audience = claims['aud'];
    if (claims['iss'] != Config.issuer ||
        !(audience == Config.clientId || (audience is List && audience.contains(Config.clientId))) ||
        claims['nonce'] != pkce.nonce) {
      throw SignInException('IAM answered with an ID token for another sign-in');
    }
    await _keep(answer, inBrowser: inBrowser);
  }

  /// A fresh access token: the one held, or a new one from the refresh token
  /// once it is about to run out. IAM rotates the refresh token on every use.
  /// A refused refresh (signed out elsewhere, the session ended, the account
  /// blocked) signs out here; no network leaves the tokens be.
  Future<String?> accessToken({bool force = false}) async {
    final tokens = _tokens;
    if (tokens == null) return null;
    final soon = DateTime.now().add(const Duration(seconds: 30));
    if (!force && tokens.expiresAt.isAfter(soon)) return tokens.accessToken;
    if (tokens.refreshToken == null) {
      await _forget();
      return null;
    }
    try {
      final answer = await _token({'grant_type': 'refresh_token', 'refresh_token': tokens.refreshToken!});
      await _keep({
        'refresh_token': tokens.refreshToken,
        'id_token': tokens.idToken,
        ...answer,
      }, inBrowser: tokens.inBrowser);
      return _tokens?.accessToken;
    } on SignInException catch (e) {
      if (e.code != 'invalid_grant' && e.code != 'invalid_client') rethrow;
      await _forget();
      return null;
    }
  }

  /// Signs out here and at IAM. The refresh token is revoked (RFC 7009),
  /// which ends its family; a browser sign-in also ends the browser's
  /// session at IAM, the ID token naming it.
  Future<void> signOut() async {
    final tokens = _tokens;
    await _forget();
    if (tokens == null) return;
    if (tokens.refreshToken != null) {
      try {
        await _client.post(
          Uri.parse('${Config.issuer}/oauth2/revoke'),
          body: {'token': tokens.refreshToken, 'token_type_hint': 'refresh_token', 'client_id': Config.clientId},
        );
      } on Exception {
        // Signed out here already; the token runs out on its own.
      }
    }
    if (!tokens.inBrowser || tokens.idToken == null) return;
    final url = Uri.parse('${Config.issuer}/oauth2/logout')
        .replace(queryParameters: {'id_token_hint': tokens.idToken, 'post_logout_redirect_uri': Config.redirectUri});
    try {
      await _browser(url.toString(), callbackScheme);
    } on Exception {
      // Signed out here already; the browser was closed before IAM answered.
    }
  }

  /// One call to the token endpoint, as this public client (no secret: the
  /// code's verifier, or the refresh token, is the proof).
  Future<Map<String, dynamic>> _token(Map<String, String> form) async {
    final response = await _client
        .post(Uri.parse('${Config.issuer}/oauth2/token'), body: {...form, 'client_id': Config.clientId})
        .timeout(const Duration(seconds: 15));
    final answer = response.body.isEmpty ? <String, dynamic>{} : jsonDecode(response.body) as Map<String, dynamic>;
    if (response.statusCode != 200) {
      throw SignInException(
        '${answer['error_description'] ?? answer['error'] ?? 'IAM answered ${response.statusCode}'}',
        code: answer['error'] as String?,
      );
    }
    return answer;
  }

  Future<void> _keep(Map<String, dynamic> answer, {required bool inBrowser}) async {
    final access = answer['access_token'] as String?;
    if (access == null) throw SignInException('IAM answered without an access token');
    _tokens = Tokens(
      accessToken: access,
      refreshToken: answer['refresh_token'] as String?,
      idToken: answer['id_token'] as String?,
      expiresAt: DateTime.now().add(Duration(seconds: (answer['expires_in'] as num?)?.toInt() ?? 300)),
      inBrowser: inBrowser,
    );
    await _storage.write(key: _key, value: jsonEncode(_tokens!.toJson()));
    notifyListeners();
  }

  /// Drops the tokens here, without calling IAM: for when IAM already ended
  /// them, as a new password does.
  Future<void> forget() => _forget();

  Future<void> _forget() async {
    _tokens = null;
    await _storage.delete(key: _key);
    notifyListeners();
  }
}
