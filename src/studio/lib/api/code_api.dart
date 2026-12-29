import 'dart:convert';

import 'package:http/http.dart' as http;

const String defaultApiBase = String.fromEnvironment(
  'QTCLOUD_CODE_API_BASE',
  defaultValue: 'https://api.quanttide.com/qtcloud-code',
);

class ApiException implements Exception {
  ApiException(this.status, this.code, this.message);

  final int status;
  final String code;
  final String message;

  @override
  String toString() => message;
}

class Published {
  Published.fromJson(Map<String, dynamic> json)
    : version = json['version'] as String? ?? '',
      publishedAt = json['published_at'] as String? ?? '',
      url = json['url'] as String? ?? '';

  final String version;
  final String publishedAt;
  final String url;
}

class Application {
  Application.fromJson(Map<String, dynamic> json)
    : name = json['name'] as String? ?? '',
      title = json['title'] as String? ?? '',
      description = json['description'] as String? ?? '',
      codebase = json['codebase'] as String? ?? '',
      status = json['status'] as String? ?? 'draft',
      previewUrl = json['preview_url'] as String? ?? '',
      accessUrl = json['access_url'] as String? ?? '',
      updatedAt = json['updated_at'] as String? ?? '',
      published = json['published'] is Map<String, dynamic>
          ? Published.fromJson(json['published'] as Map<String, dynamic>)
          : null;

  final String name;
  final String title;
  final String description;
  final String codebase;
  final String status;
  final String previewUrl;
  final String accessUrl;
  final String updatedAt;
  final Published? published;

  String get displayTitle => title.isEmpty ? name : title;

  String get statusLabel {
    if (status == 'published') return '已发布';
    if (status == 'draft') return '草稿';
    return status.isEmpty ? '草稿' : status;
  }

  String get effectiveAccessUrl =>
      (published?.url ?? '').isNotEmpty ? published!.url : accessUrl;
}

abstract class CodeClient {
  Future<List<Application>> listApplications();
  Future<Application> getApplication(String name);
  void close();
}

class HttpCodeClient implements CodeClient {
  HttpCodeClient({
    required this.baseUrl,
    required this.token,
    http.Client? client,
  }) : _client = client ?? http.Client();

  final String baseUrl;
  final String token;
  final http.Client _client;

  String _url(String path) {
    final base = baseUrl.trim().isEmpty ? defaultApiBase : baseUrl.trim();
    return '${base.replaceAll(RegExp(r'/+$'), '')}$path';
  }

  Map<String, String> _headers() => {
    'Accept': 'application/json',
    if (token.trim().isNotEmpty) 'Authorization': 'Bearer ${token.trim()}',
  };

  Never _throwError(int status, String body) {
    String code = 'request_failed';
    String message = '';
    if (body.isNotEmpty) {
      try {
        final parsed = jsonDecode(body) as Map<String, dynamic>;
        final error = parsed['error'] as Map<String, dynamic>?;
        if (error != null) {
          code = error['code'] as String? ?? code;
          message = error['message'] as String? ?? '';
        }
      } catch (_) {
        message = body;
      }
    }
    throw ApiException(
      status,
      code,
      message.isEmpty ? '请求失败（$status）' : message,
    );
  }

  Future<Map<String, dynamic>> _getJson(String path) async {
    final response = await _client.get(
      Uri.parse(_url(path)),
      headers: _headers(),
    );
    final body = utf8.decode(response.bodyBytes);
    if (response.statusCode < 200 || response.statusCode >= 300) {
      _throwError(response.statusCode, body);
    }
    final decoded = jsonDecode(body);
    if (decoded is Map<String, dynamic>) return decoded;
    throw ApiException(response.statusCode, 'invalid_response', '响应格式不正确');
  }

  @override
  Future<List<Application>> listApplications() async {
    final data = await _getJson('/applications');
    final list = data['applications'];
    if (list is! List) return const [];
    return list
        .whereType<Map<String, dynamic>>()
        .map(Application.fromJson)
        .toList();
  }

  @override
  Future<Application> getApplication(String name) async {
    final encoded = Uri.encodeComponent(name);
    final data = await _getJson('/applications/$encoded');
    return Application.fromJson(data);
  }

  @override
  void close() => _client.close();
}
