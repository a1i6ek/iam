import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../auth.dart';
import '../native_sign_in.dart';
import '../oauth.dart';
import '../widgets.dart';

/// Where the sign-in stands, one screen each.
enum _Stage { starting, identifier, code, password, register, forgot, secondFactor, agreements, consent }

/// The app's own sign-in screens, on IAM's native sign-in API. One field
/// takes an address or a number and a code comes to it (email or phone,
/// signing in or signing up); a password instead, registration and a reset
/// link where the flow allows them; social providers in the system browser;
/// then whatever IAM still asks: a second factor, the terms, consent.
///
/// IAM decides every rule (which ways in, throttles, who may register): the
/// screens only show what [Started] says the flow offers.
class SignInScreen extends StatefulWidget {
  const SignInScreen({super.key, required this.auth, this.newSignIn = NativeSignIn.new});

  final Auth auth;

  /// Makes the client for one sign-in; tests pass a fake.
  final NativeSignIn Function() newSignIn;

  @override
  State<SignInScreen> createState() => _SignInScreenState();
}

class _SignInScreenState extends State<SignInScreen> {
  late NativeSignIn _flow;
  Started? _started;
  _Stage _stage = _Stage.starting;
  CodeSent? _sent;
  SignInStep? _step;
  String? _error;
  String? _notice;
  bool _busy = false;

  final _identifier = TextEditingController();
  final _code = TextEditingController();
  final _email = TextEditingController();
  final _password = TextEditingController();
  final _firstName = TextEditingController();
  final _lastName = TextEditingController();

  @override
  void initState() {
    super.initState();
    _restart();
  }

  @override
  void dispose() {
    for (final field in [_identifier, _code, _email, _password, _firstName, _lastName]) {
      field.dispose();
    }
    super.dispose();
  }

  /// A sign-in lasts minutes at IAM: a refused or expired one starts over.
  Future<void> _restart() async {
    setState(() {
      _stage = _Stage.starting;
      _error = null;
    });
    await _run(_start);
  }

  Future<void> _start() async {
    _flow = widget.newSignIn();
    _code.clear();
    _started = await _flow.start();
    _stage = _Stage.identifier;
  }

  /// Runs one call, showing IAM's sentence when it refuses.
  Future<void> _run(Future<void> Function() work) async {
    setState(() {
      _busy = true;
      _notice = null;
    });
    try {
      await work();
      _error = null;
    } on SignInException catch (e) {
      _error = e.message;
    } on Exception catch (e) {
      _error = 'Could not reach IAM: $e';
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Goes where IAM's answer says the sign-in stands.
  Future<void> _follow(SignInStep step) async {
    _step = step;
    switch (step.status) {
      case 'authorized':
        // The state must be this sign-in's; the code is exchanged with its
        // verifier, so it is useless to anyone who saw only the code.
        if (step.state != _flow.pkce.state) throw SignInException('The sign-in came back for another request');
        if (step.recoveryCodes.isNotEmpty && mounted) await _showRecoveryCodes(step.recoveryCodes);
        await widget.auth.exchange(code: step.code!, pkce: _flow.pkce);
      case 'second_factor':
        _code.clear();
        _stage = _Stage.secondFactor;
      case 'agreements':
        _stage = _Stage.agreements;
      case 'consent':
        _stage = _Stage.consent;
      case 'password_change_required':
        _stage = _Stage.forgot;
        _notice = 'Your password has to be changed: we can email you a link to set a new one.';
      default: // refused: a new sign-in, and why this one ended
        await _start();
        throw SignInException(step.error ?? 'The sign-in was refused');
    }
  }

  Future<void> _sendCode() => _run(() async {
    _sent = await _flow.sendCode(_identifier.text);
    _code.clear();
    _stage = _Stage.code;
  });

  Future<void> _resendCode() => _run(() async {
    _sent = await _flow.resendCode(_sent!);
    _notice = 'Sent again.';
  });

  // accept_terms: the line under the button says pressing it accepts them,
  // as IAM's own pages do. IAM asks only a new account to accept.
  Future<void> _submitCode() =>
      _run(() async => _follow(await _flow.submitCode(_sent!, _code.text, acceptTerms: true)));

  Future<void> _signInWithPassword() => _run(() async => _follow(await _flow.password(_email.text, _password.text)));

  Future<void> _register() => _run(
    () async => _follow(
      await _flow.register(
        email: _email.text,
        password: _password.text,
        firstName: _firstName.text,
        lastName: _lastName.text,
        acceptTerms: true,
      ),
    ),
  );

  Future<void> _forgotPassword() => _run(() async {
    await _flow.forgotPassword(_email.text);
    _stage = _Stage.password;
    _notice = 'If that address has an account, a link to set a new password is on its way.';
  });

  Future<void> _secondFactor() => _run(() async => _follow(await _flow.secondFactor(_step!, _code.text)));

  Future<void> _agreements(bool yes) => _run(() async => _follow(await _flow.agreements(yes: yes)));

  Future<void> _consent(bool yes) => _run(() async => _follow(await _flow.consent(yes: yes)));

  /// A social provider signs in in the system browser, under this sign-in:
  /// it comes back to the redirect URI with a code for the same verifier.
  Future<void> _social(Provider provider) => _run(() async {
    try {
      await widget.auth.signInWithProvider(provider.browserUrl, _flow.pkce);
    } on PlatformException catch (e) {
      if (e.code != 'CANCELED') rethrow; // closing the browser is no error
    }
  });

  /// IAM's own pages instead of these screens: everything IAM offers,
  /// nothing to build.
  Future<void> _browser() => _run(() async {
    try {
      await widget.auth.signInWithBrowser();
    } on PlatformException catch (e) {
      if (e.code != 'CANCELED') rethrow;
    }
  });

  Future<void> _showRecoveryCodes(List<String> codes) => showDialog<void>(
    context: context,
    builder: (context) => AlertDialog(
      title: const Text('Your recovery codes'),
      content: SelectableText(
        'Keep these somewhere safe. Each one signs in once without your authenticator.\n\n'
        '${codes.join('\n')}',
      ),
      actions: [TextButton(onPressed: () => Navigator.pop(context), child: const Text('I have kept them'))],
    ),
  );

  void _go(_Stage stage) => setState(() {
    _stage = stage;
    _error = null;
    _notice = null;
  });

  @override
  Widget build(BuildContext context) {
    final started = _started;
    return Scaffold(
      appBar: _stage == _Stage.identifier || _stage == _Stage.starting
          ? null
          : AppBar(leading: BackButton(onPressed: _busy ? null : () => _restart())),
      body: SafeArea(
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 420),
            child: ListView(
              shrinkWrap: true,
              padding: const EdgeInsets.all(24),
              children: [
                if (started == null || _stage == _Stage.starting)
                  ..._starting()
                else
                  ...switch (_stage) {
                    _Stage.identifier => _identifierStage(started),
                    _Stage.code => _codeStage(),
                    _Stage.password => _passwordStage(started),
                    _Stage.register => _registerStage(),
                    _Stage.forgot => _forgotStage(),
                    _Stage.secondFactor => _secondFactorStage(),
                    _Stage.agreements => _agreementsStage(),
                    _Stage.consent => _consentStage(started),
                    _Stage.starting => const <Widget>[],
                  },
                if (_notice != null) Padding(padding: const EdgeInsets.only(top: 16), child: Text(_notice!)),
                if (_error != null) Padding(padding: const EdgeInsets.only(top: 16), child: ErrorText(_error!)),
              ],
            ),
          ),
        ),
      ),
    );
  }

  List<Widget> _starting() => [
    if (_error == null)
      const Center(child: CircularProgressIndicator())
    else ...[
      Text('Could not start signing in', style: Theme.of(context).textTheme.titleLarge),
      const SizedBox(height: 16),
      FilledButton(onPressed: _busy ? null : () => _restart(), child: const Text('Try again')),
    ],
  ];

  List<Widget> _identifierStage(Started started) => [
    Text('Sign in to ${started.applicationName}', style: Theme.of(context).textTheme.headlineSmall),
    const SizedBox(height: 24),
    if (started.offersCode) ...[
      TextField(
        controller: _identifier,
        keyboardType: TextInputType.emailAddress,
        autofillHints: const [AutofillHints.email, AutofillHints.telephoneNumber],
        decoration: const InputDecoration(labelText: 'Email or phone number', hintText: 'you@example.com or +996…'),
        onSubmitted: (_) => _sendCode(),
      ),
      const SizedBox(height: 16),
      FilledButton(onPressed: _busy ? null : _sendCode, child: const Text('Continue')),
      const SizedBox(height: 8),
      Text(
        'A code comes to your email or phone. New here? The code makes your account.\n'
        'By pressing Continue you accept the terms.',
        style: Theme.of(context).textTheme.bodySmall,
      ),
    ],
    if (started.offersPassword)
      TextButton(onPressed: _busy ? null : () => _go(_Stage.password), child: const Text('Sign in with a password')),
    if (started.providers.isNotEmpty) ...[
      const Divider(height: 32),
      for (final provider in started.providers)
        Padding(
          padding: const EdgeInsets.only(bottom: 8),
          child: OutlinedButton(
            onPressed: _busy ? null : () => _social(provider),
            child: Text('Continue with ${provider.name}'),
          ),
        ),
    ],
    const Divider(height: 32),
    TextButton(onPressed: _busy ? null : _browser, child: const Text('Use IAM\'s sign-in page instead')),
  ];

  List<Widget> _codeStage() => [
    Text('Enter the code', style: Theme.of(context).textTheme.headlineSmall),
    const SizedBox(height: 8),
    Text('We sent it to ${_sent!.sentTo}.'),
    const SizedBox(height: 16),
    TextField(
      controller: _code,
      autofocus: true,
      keyboardType: TextInputType.number,
      autofillHints: const [AutofillHints.oneTimeCode],
      maxLength: _sent!.codeLength,
      decoration: const InputDecoration(labelText: 'Code'),
      // The whole code is sent once its last digit is in.
      onChanged: (code) {
        if (code.length == _sent!.codeLength && !_busy) _submitCode();
      },
    ),
    FilledButton(onPressed: _busy ? null : _submitCode, child: const Text('Continue')),
    TextButton(onPressed: _busy ? null : _resendCode, child: const Text('Send another code')),
  ];

  List<Widget> _passwordStage(Started started) => [
    Text('Sign in with a password', style: Theme.of(context).textTheme.headlineSmall),
    const SizedBox(height: 16),
    _emailField(),
    _passwordField(onSubmitted: _signInWithPassword),
    const SizedBox(height: 16),
    FilledButton(onPressed: _busy ? null : _signInWithPassword, child: const Text('Sign in')),
    if (started.allowPasswordReset)
      TextButton(onPressed: _busy ? null : () => _go(_Stage.forgot), child: const Text('Forgot your password?')),
    if (started.allowRegistration)
      TextButton(onPressed: _busy ? null : () => _go(_Stage.register), child: const Text('Create an account')),
  ];

  List<Widget> _registerStage() => [
    Text('Create an account', style: Theme.of(context).textTheme.headlineSmall),
    const SizedBox(height: 16),
    TextField(
      controller: _firstName,
      decoration: const InputDecoration(labelText: 'First name'),
    ),
    TextField(
      controller: _lastName,
      decoration: const InputDecoration(labelText: 'Last name'),
    ),
    _emailField(),
    _passwordField(onSubmitted: _register, newPassword: true),
    const SizedBox(height: 16),
    FilledButton(onPressed: _busy ? null : _register, child: const Text('Create account')),
    const SizedBox(height: 8),
    Text('By creating an account you accept the terms.', style: Theme.of(context).textTheme.bodySmall),
  ];

  List<Widget> _forgotStage() => [
    Text('Forgot your password?', style: Theme.of(context).textTheme.headlineSmall),
    const SizedBox(height: 8),
    const Text('We email a link to set a new one. It opens IAM\'s page, then you sign in here again.'),
    const SizedBox(height: 16),
    _emailField(),
    const SizedBox(height: 16),
    FilledButton(onPressed: _busy ? null : _forgotPassword, child: const Text('Email me a link')),
  ];

  List<Widget> _secondFactorStage() => [
    Text('Two-step verification', style: Theme.of(context).textTheme.headlineSmall),
    const SizedBox(height: 8),
    const Text('Enter the code from your authenticator app, or one of your recovery codes.'),
    const SizedBox(height: 16),
    TextField(
      controller: _code,
      autofocus: true,
      autofillHints: const [AutofillHints.oneTimeCode],
      decoration: const InputDecoration(labelText: 'Code'),
      onSubmitted: (_) => _secondFactor(),
    ),
    const SizedBox(height: 16),
    FilledButton(onPressed: _busy ? null : _secondFactor, child: const Text('Verify')),
  ];

  List<Widget> _agreementsStage() => [
    Text('Terms', style: Theme.of(context).textTheme.headlineSmall),
    const SizedBox(height: 8),
    const Text('To go on, accept the terms of service and the privacy policy:'),
    if (_step?.termsUrl case final url? when url.isNotEmpty) SelectableText(url),
    if (_step?.privacyUrl case final url? when url.isNotEmpty) SelectableText(url),
    const SizedBox(height: 16),
    FilledButton(onPressed: _busy ? null : () => _agreements(true), child: const Text('Accept')),
    TextButton(onPressed: _busy ? null : () => _agreements(false), child: const Text('Decline')),
  ];

  List<Widget> _consentStage(Started started) => [
    Text('Allow ${started.applicationName}?', style: Theme.of(context).textTheme.headlineSmall),
    const SizedBox(height: 8),
    for (final scope in _step?.scopes ?? const <String>[])
      ListTile(dense: true, leading: const Icon(Icons.check), title: Text(scope)),
    const SizedBox(height: 16),
    FilledButton(onPressed: _busy ? null : () => _consent(true), child: const Text('Allow')),
    TextButton(onPressed: _busy ? null : () => _consent(false), child: const Text('Deny')),
  ];

  Widget _emailField() => TextField(
    controller: _email,
    keyboardType: TextInputType.emailAddress,
    autofillHints: const [AutofillHints.email],
    decoration: const InputDecoration(labelText: 'Email'),
  );

  Widget _passwordField({required VoidCallback onSubmitted, bool newPassword = false}) => TextField(
    controller: _password,
    obscureText: true,
    autofillHints: [newPassword ? AutofillHints.newPassword : AutofillHints.password],
    decoration: const InputDecoration(labelText: 'Password'),
    onSubmitted: (_) => onSubmitted(),
  );
}
