import 'dart:convert';

import 'package:http/http.dart' as http;

/// 身份云基址；构建时可用 --dart-define=QTCLOUD_AUTH_BASE 覆盖。
const String defaultAuthBase = String.fromEnvironment(
  'QTCLOUD_AUTH_BASE',
  defaultValue: 'https://api.quanttide.com/qtcloud-auth',
);

class AuthException implements Exception {
  AuthException(this.message);

  final String message;

  @override
  String toString() => message;
}

class AuthSession {
  AuthSession({required this.token, required this.username});

  final String token;
  final String username;
}

/// 身份云账号密码登录（POST /oauth/token，grant_type=password）。
/// 令牌只存在内存（当前会话），不落本地存储。
class AuthApi {
  AuthApi({String? baseUrl, http.Client? client})
    : _base = (baseUrl ?? defaultAuthBase).replaceAll(RegExp(r'/+$'), ''),
      _client = client ?? http.Client();

  final String _base;
  final http.Client _client;

  Future<AuthSession> login(String username, String password) async {
    final resp = await _client.post(
      Uri.parse('$_base/oauth/token'),
      headers: {'Content-Type': 'application/x-www-form-urlencoded'},
      body: {
        'grant_type': 'password',
        'username': username.trim(),
        'password': password,
      },
    );
    if (resp.statusCode == 502 ||
        resp.statusCode == 503 ||
        resp.statusCode == 504) {
      throw AuthException('认证服务正在唤醒（首次访问约 1 分钟），请稍后重试');
    }
    if (resp.statusCode != 200) {
      throw AuthException(_loginError(resp.body));
    }
    final parsed = jsonDecode(resp.body) as Map<String, dynamic>;
    final token = parsed['access_token'] as String? ?? '';
    if (token.isEmpty) {
      throw AuthException('登录失败：响应缺少访问令牌');
    }
    return AuthSession(token: token, username: username.trim());
  }

  String _loginError(String body) {
    try {
      final parsed = jsonDecode(body) as Map<String, dynamic>;
      final code = parsed['error'] as String? ?? '';
      if (code == 'invalid_grant' || code == 'invalid_request') {
        return '账号或密码错误';
      }
      if (code == 'account_disabled') {
        return '账号已停用，请联系管理员';
      }
    } catch (_) {
      // 非 JSON 响应按通用失败提示
    }
    return '登录失败，请稍后重试';
  }

  void close() => _client.close();
}
