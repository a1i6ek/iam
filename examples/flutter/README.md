# Flutter mobile app

A mobile app (Android and iOS) with its own sign-in screens, on IAM's native
sign-in API, that calls the protected API for everything else: notes, and
the person's IAM account. It is a public client: no secret, PKCE only. What
to register is in [the examples' README](../README.md).

```
app ──sign in (native API, or the browser)──► IAM
app ──Bearer access token───────────────────► the API (go-api, spring-boot-api)
                                                └─ account calls ──► IAM's My API
```

The app never calls IAM's My API: the API does, for the person.

| Package                                                                     | For                                                                 |
| --------------------------------------------------------------------------- | ------------------------------------------------------------------- |
| [`http`](https://pub.dev/packages/http)                                     | The native sign-in API, the token endpoint, and the API             |
| [`flutter_web_auth_2`](https://pub.dev/packages/flutter_web_auth_2)         | The system browser, for social providers and IAM's own sign-in page |
| [`flutter_secure_storage`](https://pub.dev/packages/flutter_secure_storage) | Keeping the tokens in the Keychain and the Android Keystore         |
| [`crypto`](https://pub.dev/packages/crypto)                                 | PKCE's SHA-256                                                      |

## What it shows

- **Signing in on the app's own screens** (`/api/v1/native`): one field for
  an address or a number, and a code to it by email, WhatsApp or Telegram,
  which also makes a new account; a password, registration, and "forgot
  password" (IAM emails a link to its reset page); social providers in the
  system browser; then a second factor, the terms and consent, when IAM asks.
  The screens show only what the flow offers (`login.steps`,
  `allow_registration`, `allow_password_reset`, `providers`): IAM decides
  every rule.
- **Or IAM's sign-in page** in the system browser ("Use IAM's sign-in page
  instead"), as the web examples do.
- **Permissions**: the profile lists the token's scopes and the roles that
  grant them; the notes show everyone's notes, with delete, to a token holding
  `notes.manage`, and only one's own to others. The API checks either way.
- **The account**, through the API: the name, the password, social
  connections, sessions, apps with access, and deleting the account in a
  week (or keeping it).

## Run

```sh
cp config/example.json config/dev.json   # or: ../scripts/register-dev.sh
flutter pub get
flutter run --dart-define-from-file=config/dev.json
flutter analyze && flutter test          # without IAM
make -C ../.. test-examples part=flutter # these screens on a real IAM and API
```

The application in IAM needs **Sign in from the app's own screens** on
(`native_sign_in`); the script turns it on. In development mode every code
is `000000`.

`localhost` on a phone is the phone. With IAM and the API on your computer:

- **Android emulator or a phone over USB:** forward the ports, and keep
  `localhost` in `config/dev.json`:
  `adb reverse tcp:5173 tcp:5173 && adb reverse tcp:8070 tcp:8070`.
- **iOS simulator:** it shares the Mac's `localhost`.

## Platform setup (already done here)

- **The redirect scheme** `com.example.iamexamples` (lower case) is the one
  in `IAM_REDIRECT_URI`; the application in IAM has
  `com.example.iamexamples:/callback` as its callback and sign-out return.
  On Android, `flutter_web_auth_2`'s `CallbackActivity` catches it
  (`AndroidManifest.xml`); iOS's `ASWebAuthenticationSession` needs nothing
  more. One receiver only: a second app or library catching the same scheme
  makes Android ask which app to open.
- **Plain http** only for development: `usesCleartextTraffic` in the debug
  manifest only, `NSAllowsLocalNetworking` on iOS.

## Where to look

- [`lib/native_sign_in.dart`](lib/native_sign_in.dart): every native sign-in
  call, and what IAM answers (`Started`, `CodeSent`, `SignInStep`).
- [`lib/screens/sign_in_screen.dart`](lib/screens/sign_in_screen.dart): the
  screens, and `_follow`, which goes where IAM's answer says the sign-in
  stands (`authorized`, `second_factor`, `agreements`, `consent`, `refused`).
- [`lib/oauth.dart`](lib/oauth.dart): PKCE's verifier, state and nonce, and
  reading the browser's redirect.
- [`lib/auth.dart`](lib/auth.dart): the code exchanged for tokens (the ID
  token's issuer, audience and nonce checked), the refresh 30 seconds before
  the access token runs out (IAM rotates the refresh token; a refused one
  signs out, no network does not), and signing out (the refresh token
  revoked, and IAM's browser session ended where there is one).
- [`lib/api.dart`](lib/api.dart): the API called with the access token; a
  401 is tried once more with a refreshed one.
- [`lib/screens/`](lib/screens): the profile (permissions), notes and account
  screens.

## Going further

- **A provider's own SDK** (Sign in with Apple, Google's): where IAM lists a
  provider with `app_tokens`, send the SDK's ID token to
  `POST /api/v1/native/social/{slug}` with `app_nonce` as its nonce, instead
  of the browser.
- **App attestation** (App Attest, Play Integrity): when the application
  requires it, `POST /api/v1/native/challenge` and send the attested challenge
  with `/start`.
