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

class Codebase {
  Codebase.fromJson(Map<String, dynamic> json)
    : id = json['id'] as String? ?? '',
      name = json['name'] as String? ?? '',
      title = json['title'] as String? ?? '',
      description = json['description'] as String? ?? '',
      target = json['target'] as String? ?? '';

  final String id;
  final String name;
  final String title;
  final String description;
  final String target;
}

class Deliverable {
  Deliverable.fromJson(Map<String, dynamic> json)
    : id = json['id'] as String? ?? '',
      title = json['title'] as String? ?? '',
      summary = json['summary'] as String? ?? '',
      status = json['status'] as String? ?? '';

  final String id;
  final String title;
  final String summary;
  final String status;
}

class CodeFile {
  CodeFile.fromJson(Map<String, dynamic> json)
    : name = json['name'] as String? ?? '',
      size = (json['size'] as num?)?.toInt() ?? 0;

  final String name;
  final int size;

  bool get isHtml {
    final lower = name.toLowerCase();
    return lower.endsWith('.html') || lower.endsWith('.htm');
  }
}

abstract class CodeClient {
  Future<List<Codebase>> listCodebases();
  Future<List<Deliverable>> listDeliverables(String codebase);
  Future<List<CodeFile>> listFiles(String codebase, String deliverable);
  Future<String> fetchFileText(
    String codebase,
    String deliverable,
    String path,
  );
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

  Map<String, String> _headers([String accept = 'application/json']) => {
    'Accept': accept,
    if (token.trim().isNotEmpty) 'X-Qtcloud-Code-Token': token.trim(),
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

  @override
  Future<List<Codebase>> listCodebases() async {
    final response = await _client.get(
      Uri.parse(_url('/codebases')),
      headers: _headers(),
    );
    if (response.statusCode < 200 || response.statusCode >= 300) {
      _throwError(response.statusCode, response.body);
    }
    final data = jsonDecode(response.body) as Map<String, dynamic>;
    final list = data['codebases'] as List<dynamic>? ?? const [];
    return list
        .map((item) => Codebase.fromJson(item as Map<String, dynamic>))
        .toList();
  }

  @override
  Future<List<Deliverable>> listDeliverables(String codebase) async {
    final encoded = Uri.encodeComponent(codebase);
    final response = await _client.get(
      Uri.parse(_url('/codebases/$encoded/deliverables')),
      headers: _headers(),
    );
    if (response.statusCode < 200 || response.statusCode >= 300) {
      _throwError(response.statusCode, response.body);
    }
    final data = jsonDecode(response.body) as Map<String, dynamic>;
    final list = data['deliverables'] as List<dynamic>? ?? const [];
    return list
        .map((item) => Deliverable.fromJson(item as Map<String, dynamic>))
        .toList();
  }

  @override
  Future<List<CodeFile>> listFiles(String codebase, String deliverable) async {
    final encodedCodebase = Uri.encodeComponent(codebase);
    final encodedDeliverable = Uri.encodeComponent(deliverable);
    final response = await _client.get(
      Uri.parse(
        _url(
          '/codebases/$encodedCodebase/deliverables/$encodedDeliverable/files',
        ),
      ),
      headers: _headers(),
    );
    if (response.statusCode < 200 || response.statusCode >= 300) {
      _throwError(response.statusCode, response.body);
    }
    final data = jsonDecode(response.body) as Map<String, dynamic>;
    final list = data['files'] as List<dynamic>? ?? const [];
    return list
        .map((item) => CodeFile.fromJson(item as Map<String, dynamic>))
        .toList();
  }

  @override
  Future<String> fetchFileText(
    String codebase,
    String deliverable,
    String path,
  ) async {
    final encodedCodebase = Uri.encodeComponent(codebase);
    final encodedDeliverable = Uri.encodeComponent(deliverable);
    final encodedPath = path.split('/').map(Uri.encodeComponent).join('/');
    final response = await _client.get(
      Uri.parse(
        _url(
          '/codebases/$encodedCodebase/deliverables/$encodedDeliverable/files/$encodedPath',
        ),
      ),
      headers: _headers('text/html, text/plain;q=0.9, */*;q=0.8'),
    );
    if (response.statusCode < 200 || response.statusCode >= 300) {
      _throwError(response.statusCode, response.body);
    }
    return response.body;
  }

  @override
  void close() => _client.close();
}
