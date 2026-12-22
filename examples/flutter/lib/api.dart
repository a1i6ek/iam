import 'dart:convert';

import 'package:http/http.dart' as http;

import 'auth.dart';
import 'config.dart';

/// A problem the API answered with.
class ApiException implements Exception {
  ApiException(this.status, this.message);
  final int status;
  final String message;
  @override
  String toString() => message;
}

/// Calls the app's own API (go-api or spring-boot-api) with the person's
/// access token. The app never calls IAM's My API itself: the API does, for
/// the person (token exchange), so the account screens call /api/account….
/// A 401 is tried once more with a refreshed token: the token may have been
/// revoked early.
class Api {
  Api(this.auth, {http.Client? client}) : _client = client ?? http.Client();

  final Auth auth;
  final http.Client _client;

  Future<dynamic> get(String path) => _send('GET', path);
  Future<dynamic> post(String path, Object body) => _send('POST', path, body);
  Future<dynamic> patch(String path, Object body) => _send('PATCH', path, body);
  Future<dynamic> delete(String path, [Object? body]) => _send('DELETE', path, body);

  Future<dynamic> _send(String method, String path, [Object? body, bool retried = false]) async {
    final token = await auth.accessToken(force: retried);
    if (token == null) throw ApiException(401, 'Sign in first');

    final request = http.Request(method, Uri.parse(Config.apiUrl).resolve(path))
      ..headers['Authorization'] = 'Bearer $token'
      ..headers['Accept'] = 'application/json';
    if (body != null) {
      request.headers['Content-Type'] = 'application/json';
      request.body = jsonEncode(body);
    }
    final response = await http.Response.fromStream(await _client.send(request).timeout(const Duration(seconds: 10)));

    if (response.statusCode == 401 && !retried) return _send(method, path, body, true);
    if (response.statusCode == 204) return null;
    final decoded = response.body.isEmpty ? null : jsonDecode(response.body);
    if (response.statusCode >= 400) {
      final detail = decoded is Map ? (decoded['detail'] ?? decoded['error']) : null;
      throw ApiException(response.statusCode, '${detail ?? 'The API answered ${response.statusCode}'}');
    }
    return decoded;
  }
}
