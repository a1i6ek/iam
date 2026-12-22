/// What the app is told at build time: `--dart-define-from-file=config/dev.json`
/// (copy config/example.json). A mobile app holds no secret: its client in IAM
/// is a "Mobile app" (public, PKCE only).
class Config {
  /// The sign-in pages' address: IAM's issuer, as its discovery document names it.
  static const issuer = String.fromEnvironment('IAM_ISSUER');

  /// This app's client ID in IAM.
  static const clientId = String.fromEnvironment('IAM_CLIENT_ID');

  /// Registered in IAM as the application's callback URL (and its sign-out
  /// return); its scheme is the one in android/app/build.gradle.kts and
  /// ios/Runner/Info.plist.
  static const redirectUri = String.fromEnvironment('IAM_REDIRECT_URI');

  /// The protected API the app calls (go-api or spring-boot-api).
  static const apiUrl = String.fromEnvironment('API_URL');

  /// That API's identifier in IAM: asked for as resource, it is the token's aud.
  static const apiAudience = String.fromEnvironment('API_AUDIENCE');

  /// Who the person is (openid, profile, email, phone), their roles (roles),
  /// and the API's permissions. The API enforces roles, so a token carries
  /// only those of these the person's roles grant: asking is not getting.
  static const scopes = [
    'openid',
    'profile',
    'email',
    'phone',
    'roles',
    'notes.read',
    'notes.write',
    'notes.manage',
    'my.read',
    'my.write',
  ];

  /// Plain http, for IAM on a development machine only.
  static bool get insecure => issuer.startsWith('http://');

  static List<String> get missing => {
    'IAM_ISSUER': issuer,
    'IAM_CLIENT_ID': clientId,
    'IAM_REDIRECT_URI': redirectUri,
    'API_URL': apiUrl,
    'API_AUDIENCE': apiAudience,
  }.entries.where((e) => e.value.isEmpty).map((e) => e.key).toList();
}
