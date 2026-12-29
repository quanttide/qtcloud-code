import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:qtcloud_code_studio/api/code_api.dart';

void main() {
  test('列出应用带 Bearer 令牌并容错解析', () async {
    late http.Request captured;
    final client = HttpCodeClient(
      baseUrl: 'https://api.example.com/qtcloud-code/',
      token: 'jwt-token',
      client: MockClient((request) async {
        captured = request;
        return http.Response.bytes(
          utf8.encode(
            jsonEncode({
              'applications': [
                {
                  'name': 'class-manager',
                  'title': '班级管理',
                  'codebase': 'class-manager',
                  'status': 'published',
                  'preview_url': 'https://apps.example/preview/class-manager/',
                  'access_url': 'https://apps.example/a/class-manager/',
                  'published': {
                    'version': 'v1',
                    'published_at': '2026-12-29T10:00:00Z',
                    'url': 'https://apps.example/a/class-manager/',
                  },
                },
                'ignored',
              ],
            }),
          ),
          200,
          headers: {'Content-Type': 'application/json; charset=utf-8'},
        );
      }),
    );

    final applications = await client.listApplications();
    expect(
      captured.url.toString(),
      'https://api.example.com/qtcloud-code/applications',
    );
    expect(captured.headers['Authorization'], 'Bearer jwt-token');
    expect(captured.headers.containsKey('X-Qtcloud-Code-Token'), isFalse);
    expect(applications, hasLength(1));
    final app = applications.first;
    expect(app.name, 'class-manager');
    expect(app.displayTitle, '班级管理');
    expect(app.statusLabel, '已发布');
    expect(app.previewUrl, 'https://apps.example/preview/class-manager/');
    expect(app.effectiveAccessUrl, 'https://apps.example/a/class-manager/');
    expect(app.published?.version, 'v1');
  });

  test('读取应用与错误映射', () async {
    final client = HttpCodeClient(
      baseUrl: 'https://api.example.com/qtcloud-code',
      token: 'jwt-token',
      client: MockClient((request) async {
        if (request.url.path.endsWith('/applications/missing')) {
          return http.Response.bytes(
            utf8.encode(
              jsonEncode({
                'error': {'code': 'not_found', 'message': '应用不存在'},
              }),
            ),
            404,
            headers: {'Content-Type': 'application/json; charset=utf-8'},
          );
        }
        return http.Response.bytes(
          utf8.encode(jsonEncode({'name': 'class-manager', 'title': '班级管理'})),
          200,
          headers: {'Content-Type': 'application/json; charset=utf-8'},
        );
      }),
    );

    final app = await client.getApplication('class-manager');
    expect(app.name, 'class-manager');
    expect(app.statusLabel, '草稿');
    expect(app.effectiveAccessUrl, '');

    await expectLater(
      client.getApplication('missing'),
      throwsA(
        isA<ApiException>()
            .having((error) => error.status, 'status', 404)
            .having((error) => error.code, 'code', 'not_found')
            .having((error) => error.message, 'message', '应用不存在'),
      ),
    );
  });
}
