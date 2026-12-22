import 'package:material_ui/material_ui.dart';

/// Shows a future's answer, its error, or that it is loading.
class Loaded<T> extends StatelessWidget {
  const Loaded({super.key, required this.future, required this.builder});
  final Future<T> future;
  final Widget Function(T value) builder;

  @override
  Widget build(BuildContext context) => FutureBuilder<T>(
    future: future,
    builder: (context, snapshot) {
      if (snapshot.hasError) {
        return Center(
          child: Padding(padding: const EdgeInsets.all(24), child: ErrorText('${snapshot.error}')),
        );
      }
      if (snapshot.connectionState != ConnectionState.done) return const Center(child: CircularProgressIndicator());
      return builder(snapshot.data as T);
    },
  );
}

class ErrorText extends StatelessWidget {
  const ErrorText(this.message, {super.key});
  final String message;

  @override
  Widget build(BuildContext context) => Text(message, style: TextStyle(color: Theme.of(context).colorScheme.error));
}

/// A titled group on a page.
class Section extends StatelessWidget {
  const Section({super.key, required this.title, required this.children});
  final String title;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 24),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(title, style: Theme.of(context).textTheme.titleMedium),
        const SizedBox(height: 8),
        ...children,
      ],
    ),
  );
}

/// Asks before something that cannot be taken back; true for yes.
Future<bool> confirm(BuildContext context, String question, {String yes = 'Yes'}) async =>
    await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        content: Text(question),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Cancel')),
          FilledButton(onPressed: () => Navigator.pop(context, true), child: Text(yes)),
        ],
      ),
    ) ??
    false;
