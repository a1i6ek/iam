import 'dart:convert';

import 'package:http/http.dart' as http;

import 'config.dart';
import 'oauth.dart';

/// IAM's native sign-in API (`/api/v1/native`): the app draws its own
/// sign-in screens and IAM runs the same flow, throttles and rules as its
/// sign-in pages. It ends in an authorization code, bound to this app's PKCE
/// challenge, which the app exchanges at the token endpoint as after a
/// browser sign-in.
///
/// The application needs "Sign in from the app's own screens" turned on in
/// the admin panel (`native_sign_in`).
class NativeSignIn {
  NativeSignIn({http.Client? client, Pkce? pkce}) : _client = client ?? http.Client(), pkce = pkce ?? Pkce();

  final http.Client _client;

  /// What this sign-in is bound to: its code is exchanged with pkce.verifier.
  final Pkce pkce;

  /// The started sign-in: every later call names its handle.
  late Started started;

  /// Starts a sign-in: what the app's flow offers comes back.
  Future<Started> start({String? loginHint}) async {
    final answer = await _post('/start', {
      'client_id': Config.clientId,
      'redirect_uri': Config.redirectUri,
      'response_type': 'code',
      'scope': Config.scopes.join(' '),
      'resource': Config.apiAudience,
      'state': pkce.state,
      'nonce': pkce.nonce,
      'code_challenge': pkce.challenge,
      'code_challenge_method': 'S256',
      'login_hint': ?loginHint,
    });
    return started = Started.fromJson(answer);
  }

  String get _request => started.request;

  /// Sends a code to an address or a number, typed in one field: IAM decides
  /// which it is (an `@` makes it an address).
  Future<CodeSent> sendCode(String identifier) async =>
      CodeSent.fromJson(await _post('/login/start', {'request': _request, 'identifier': identifier.trim()}));

  Future<CodeSent> resendCode(CodeSent sent) async => sent.isPhone
      ? CodeSent.fromJson(await _post('/phone/resend', {'handle': sent.handle}))
      : CodeSent.fromJson(await _post('/email/resend', {'handle': sent.handle}));

  /// Checks the code. A new address or number makes an account, when the
  /// flow allows it; [acceptTerms] is the person's yes to the terms.
  Future<SignInStep> submitCode(CodeSent sent, String code, {bool acceptTerms = false}) async => SignInStep.fromJson(
    await _post(sent.isPhone ? '/phone/code' : '/email/code', {
      'handle': sent.handle,
      'code': code.trim(),
      'accept_terms': acceptTerms,
    }),
  );

  Future<SignInStep> password(String email, String password) async =>
      SignInStep.fromJson(await _post('/password', {'request': _request, 'email': email.trim(), 'password': password}));

  Future<SignInStep> register({
    required String email,
    required String password,
    String firstName = '',
    String lastName = '',
    bool acceptTerms = false,
  }) async => SignInStep.fromJson(
    await _post('/register', {
      'request': _request,
      'email': email.trim(),
      'password': password,
      'first_name': firstName.trim(),
      'last_name': lastName.trim(),
      'accept_terms': acceptTerms,
    }),
  );

  /// Emails a link to IAM's reset page. It answers the same whether the
  /// address has an account or not.
  Future<void> forgotPassword(String email, {String language = 'en'}) =>
      _post('/forgot-password', {'request': _request, 'email': email.trim(), 'language': language});

  /// The methods a sign-in waiting for its second factor may be answered
  /// with: totp, recovery_code, passkey.
  Future<List<String>> secondFactorMethods(SignInStep step) async {
    final answer = await _post('/second-factor/options', {'second_factor': step.secondFactor});
    return [for (final method in (answer['second_factor']?['methods'] as List? ?? [])) '$method'];
  }

  /// A code from the authenticator app, or a recovery code.
  Future<SignInStep> secondFactor(SignInStep step, String code) async =>
      SignInStep.fromJson(await _post('/second-factor', {'second_factor': step.secondFactor, 'code': code.trim()}));

  Future<SignInStep> agreements({required bool yes}) async =>
      SignInStep.fromJson(await _post('/agreements', {'request': _request, 'yes': yes}));

  Future<SignInStep> consent({required bool yes}) async =>
      SignInStep.fromJson(await _post('/consent', {'request': _request, 'yes': yes}));

  Future<Map<String, dynamic>> _post(String path, Map<String, Object?> body) async {
    final response = await _client
        .post(
          Uri.parse('${Config.issuer}/api/v1/native$path'),
          headers: {'Content-Type': 'application/json', 'Accept': 'application/json'},
          body: jsonEncode(body),
        )
        .timeout(const Duration(seconds: 15));
    final decoded = response.body.isEmpty ? <String, dynamic>{} : jsonDecode(response.body) as Map<String, dynamic>;
    if (response.statusCode >= 400) {
      // A problem (RFC 9457) carries detail; an OAuth error error_description.
      throw SignInException(
        '${decoded['detail'] ?? decoded['error_description'] ?? decoded['error'] ?? 'IAM answered ${response.statusCode}'}',
        code: decoded['code'] as String?,
      );
    }
    return decoded;
  }
}

/// A sign-in just started, and what its flow allows.
class Started {
  Started({
    required this.request,
    required this.applicationName,
    required this.steps,
    required this.allowRegistration,
    required this.allowPasswordReset,
    required this.providers,
  });

  factory Started.fromJson(Map<String, dynamic> json) {
    final login = json['login'] as Map<String, dynamic>? ?? {};
    return Started(
      request: json['request'] as String,
      applicationName: '${json['application']?['name'] ?? ''}',
      steps: [for (final step in login['steps'] as List? ?? []) '$step'],
      allowRegistration: login['allow_registration'] == true,
      allowPasswordReset: login['allow_password_reset'] == true,
      providers: [for (final p in json['providers'] as List? ?? []) Provider.fromJson(p as Map<String, dynamic>)],
    );
  }

  final String request;
  final String applicationName;

  /// The ways in the flow offers: email_code, phone_code, password, social.
  final List<String> steps;
  final bool allowRegistration;
  final bool allowPasswordReset;
  final List<Provider> providers;

  bool get offersCode => steps.contains('email_code') || steps.contains('phone_code');
  bool get offersPassword => steps.contains('password');
}

/// A social provider: [browserUrl] signs in with it in the system browser.
class Provider {
  Provider({required this.slug, required this.name, required this.browserUrl});
  factory Provider.fromJson(Map<String, dynamic> json) =>
      Provider(slug: json['slug'] as String, name: json['name'] as String, browserUrl: json['browser_url'] as String);
  final String slug;
  final String name;
  final String browserUrl;
}

/// A code sent to an address or a number: [sentTo] is masked.
class CodeSent {
  CodeSent({
    required this.isPhone,
    required this.handle,
    required this.sentTo,
    required this.resendAfter,
    required this.codeLength,
  });

  /// Reads /login/start's answer ({kind, code} or {kind, phone}) and the
  /// resends' ({code} or {phone}).
  factory CodeSent.fromJson(Map<String, dynamic> json) {
    final isPhone = json['phone'] != null;
    final challenge = (isPhone ? json['phone'] : json['code']) as Map<String, dynamic>;
    return CodeSent(
      isPhone: isPhone,
      handle: challenge['handle'] as String,
      sentTo: '${challenge[isPhone ? 'phone' : 'email']}',
      resendAfter: Duration(seconds: (challenge['resend_after'] as num?)?.toInt() ?? 0),
      codeLength: (challenge['code_length'] as num?)?.toInt() ?? 6,
    );
  }

  final bool isPhone;
  final String handle;
  final String sentTo;
  final Duration resendAfter;
  final int codeLength;
}

/// Where a sign-in stands after a call that may finish it.
class SignInStep {
  SignInStep({
    required this.status,
    this.code,
    this.state,
    this.secondFactor,
    this.termsUrl,
    this.privacyUrl,
    this.scopes = const [],
    this.error,
    this.recoveryCodes = const [],
  });

  factory SignInStep.fromJson(Map<String, dynamic> json) => SignInStep(
    status: json['status'] as String,
    code: json['code'] as String?,
    state: json['state'] as String?,
    secondFactor: json['second_factor'] as String?,
    termsUrl: json['agreements']?['terms_url'] as String?,
    privacyUrl: json['agreements']?['privacy_url'] as String?,
    scopes: [
      for (final scope in json['consent']?['scopes'] as List? ?? [])
        '${(scope['description'] as String?)?.isNotEmpty == true ? scope['description'] : scope['name']}',
    ],
    error: (json['error_description'] ?? json['error']) as String?,
    recoveryCodes: [for (final code in json['recovery_codes'] as List? ?? []) '$code'],
  );

  /// authorized, second_factor, agreements, consent, refused or
  /// password_change_required.
  final String status;

  /// authorized: the code to exchange, and the state it must carry.
  final String? code;
  final String? state;

  /// second_factor: the handle the second-factor calls name.
  final String? secondFactor;

  /// agreements: what the person agrees to.
  final String? termsUrl;
  final String? privacyUrl;

  /// consent: what the app asks for, in words.
  final List<String> scopes;

  /// refused: why.
  final String? error;

  /// Shown once, when a second factor was set up while signing in.
  final List<String> recoveryCodes;
}
