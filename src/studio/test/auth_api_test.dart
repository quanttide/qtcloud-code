import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:qtcloud_code_studio/auth/auth_api.dart';

void main() {
  test('账号密码登录拿到访问令牌', () async {
    late http.Request captured;
    final api = AuthApi(
      baseUrl: 'https://auth.example',
      client: MockClient((request) async {
        captured = request;
        return http.Response(
          jsonEncode({'access_token': 'jwt-token', 'token_type': 'Bearer'}),
          200,
          headers: {'Content-Type': 'application/json'},
        );
      }),
    );
    final session = await api.login('zhangguo', 'secret');
    expect(session.token, 'jwt-token');
    expect(session.username, 'zhangguo');
    expect(captured.url.toString(), 'https://auth.example/oauth/token');
    expect(captured.bodyFields['grant_type'], 'password');
    expect(captured.bodyFields['username'], 'zhangguo');
  });

  test('凭据不通过给出统一提示', () async {
    final api = AuthApi(
      baseUrl: 'https://auth.example',
      client: MockClient(
        (_) async => http.Response(
          jsonEncode({'error': 'invalid_grant'}),
          400,
          headers: {'Content-Type': 'application/json'},
        ),
      ),
    );
    await expectLater(
      api.login('zhangguo', 'wrong'),
      throwsA(
        isA<AuthException>().having(
          (error) => error.message,
          'message',
          '账号或密码错误',
        ),
      ),
    );
  });
}
