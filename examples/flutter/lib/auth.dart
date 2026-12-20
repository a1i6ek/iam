import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:flutter_appauth/flutter_appauth.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'config.dart';

/// The tokens one sign-in holds.
class Tokens {
  Tokens({required this.accessToken, this.refreshToken, this.idToken, required this.expiresAt});

  final String accessToken;
  final String? refreshToken;

  /// Kept to name the session when signing out (id_token_hint).
  final String? idToken;
  final DateTime expiresAt;

  /// The ID token's claims: who signed in, for display. AppAuth checked its
  /// issuer, audience, expiry and nonce; nothing here trusts it further, and
  /// the API checks the access token itself.
  Map<String, dynamic> get claims {
    final parts = idToken?.split('.');
    if (parts == null || parts.length != 3) return {};
    return jsonDecode(utf8.decode(base64Url.decode(base64Url.normalize(parts[1])))) as Map<String, dynamic>;
  }

  Map<String, String> toJson() => {
    'access_token': accessToken,
    'refresh_token': ?refreshToken,
    'id_token': ?idToken,
    'expires_at': expiresAt.toIso8601String(),
  };

  static Tokens fromJson(Map<String, dynamic> json) => Tokens(
    accessToken: json['access_token'] as String,
    refreshToken: json['refresh_token'] as String?,
    idToken: json['id_token'] as String?,
    expiresAt: DateTime.parse(json['expires_at'] as String),
  );
}

/// Signs in with IAM through AppAuth: the system browser, the authorization
/// code flow and PKCE (AppAuth makes the verifier), and the endpoints from
/// IAM's discovery document. Tokens are kept in the platform's secure storage
/// (Keychain, Android Keystore).
class Auth extends ChangeNotifier {
  Auth({FlutterAppAuth? appAuth, FlutterSecureStorage? storage})
    : _appAuth = appAuth ?? const FlutterAppAuth(),
      _storage = storage ?? const FlutterSecureStorage();

  static const _key = 'iam_tokens';

  final FlutterAppAuth _appAuth;
  final FlutterSecureStorage _storage;

  Tokens? _tokens;
  Tokens? get tokens => _tokens;
  bool get signedIn => _tokens != null;

  /// Picks up the last sign-in, if the app was closed while signed in.
  Future<void> restore() async {
    final saved = await _storage.read(key: _key);
    if (saved != null) _tokens = Tokens.fromJson(jsonDecode(saved) as Map<String, dynamic>);
    notifyListeners();
  }

  Future<void> signIn() async {
    final answer = await _appAuth.authorizeAndExchangeCode(
      AuthorizationTokenRequest(
        Config.clientId,
        Config.redirectUri,
        issuer: Config.issuer,
        scopes: Config.scopes,
        // The token is for the API: its identifier as resource (RFC 8707).
        additionalParameters: {'resource': Config.apiAudience},
        allowInsecureConnections: Config.insecure,
      ),
    );
    await _keep(answer.accessToken, answer.refreshToken, answer.idToken, answer.accessTokenExpirationDateTime);
  }

  /// A fresh access token: the one held, or a new one from the refresh token
  /// once it is about to run out. IAM rotates the refresh token on every use.
  /// A refused refresh (signed out elsewhere, the session ended) signs out here.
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
      final answer = await _appAuth.token(
        TokenRequest(
          Config.clientId,
          Config.redirectUri,
          issuer: Config.issuer,
          refreshToken: tokens.refreshToken,
          grantType: GrantType.refreshToken,
          allowInsecureConnections: Config.insecure,
        ),
      );
      await _keep(
        answer.accessToken,
        answer.refreshToken ?? tokens.refreshToken,
        answer.idToken ?? tokens.idToken,
        answer.accessTokenExpirationDateTime,
      );
      return _tokens?.accessToken;
    } on FlutterAppAuthPlatformException {
      await _forget();
      return null;
    }
  }

  /// Signs out here and at IAM, whose logout ends the browser's session there
  /// and the refresh tokens issued in it.
  Future<void> signOut() async {
    final idToken = _tokens?.idToken;
    await _forget();
    if (idToken == null) return;
    try {
      await _appAuth.endSession(
        EndSessionRequest(
          idTokenHint: idToken,
          postLogoutRedirectUrl: Config.redirectUri,
          issuer: Config.issuer,
          allowInsecureConnections: Config.insecure,
        ),
      );
    } on FlutterAppAuthUserCancelledException {
      // Signed out here already; the browser was closed before IAM answered.
    }
  }

  Future<void> _keep(String? access, String? refresh, String? id, DateTime? expires) async {
    if (access == null) throw StateError('IAM answered without an access token');
    _tokens = Tokens(
      accessToken: access,
      refreshToken: refresh,
      idToken: id,
      expiresAt: expires ?? DateTime.now().add(const Duration(minutes: 5)),
    );
    await _storage.write(key: _key, value: jsonEncode(_tokens!.toJson()));
    notifyListeners();
  }

  Future<void> _forget() async {
    _tokens = null;
    await _storage.delete(key: _key);
    notifyListeners();
  }
}
