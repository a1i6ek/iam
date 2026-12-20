# Flutter mobile app

A mobile app (Android and iOS) that signs people in with IAM through the
system browser and calls the protected API. It is a public client: no
secret, PKCE only. What to register is in [the examples'
README](../README.md).

| Package                                                                 | For                                                         |
| ----------------------------------------------------------------------- | ----------------------------------------------------------- |
| [`flutter_appauth`](https://pub.dev/packages/flutter_appauth)           | AppAuth for Android and iOS: discovery, the code flow with PKCE in the system browser, refresh, logout |
| [`flutter_secure_storage`](https://pub.dev/packages/flutter_secure_storage) | Keeping the tokens in the Keychain and the Android Keystore |
| [`http`](https://pub.dev/packages/http)                                 | Calling the API                                             |

## Run

```sh
cp config/example.json config/dev.json   # or: ../scripts/register-dev.sh
flutter pub get
flutter run --dart-define-from-file=config/dev.json
flutter analyze && flutter test
```

`localhost` on a phone is the phone. With IAM and the API on your computer:

- **Android emulator or a phone over USB:** forward the ports, and keep
  `localhost` in `config/dev.json`:
  `adb reverse tcp:5173 tcp:5173 && adb reverse tcp:8070 tcp:8070`.
- **iOS simulator:** it shares the Mac's `localhost`.

## Platform setup (already done here)

- **The redirect scheme** `com.example.iamexamples` (lower case, as AppAuth
  needs) is in `android/app/build.gradle.kts` (`appAuthRedirectScheme`) and
  `ios/Runner/Info.plist` (`CFBundleURLTypes`); the application in IAM has
  `com.example.iamexamples:/callback` as its callback and sign-out return.
- **No `android:taskAffinity=""`** on `MainActivity`: Flutter's template sets
  it, and AppAuth then cannot find the waiting sign-in when the browser comes
  back ("No stored state - unable to handle response").
- **Plain http** only for development: `usesCleartextTraffic` in the debug
  manifest only, `NSAllowsLocalNetworking` on iOS, and
  `allowInsecureConnections` only for an `http://` issuer.

## Where to look

- [`lib/auth.dart`](lib/auth.dart): signing in (`resource` asks for the API's
  token), the refresh 30 seconds before the access token runs out (IAM rotates
  the refresh token), and signing out at IAM.
- [`lib/api.dart`](lib/api.dart): the API called with the access token; a
  401 is tried once more with a refreshed one.
- [`lib/main.dart`](lib/main.dart): the profile, notes and account screens.
