import 'package:flutter/material.dart';

import '../api/code_api.dart';
import '../auth/auth_api.dart';
import '../iframe/iframe_frame.dart';

class PreviewPage extends StatefulWidget {
  const PreviewPage({super.key, this.injectedClient});

  final CodeClient? injectedClient;

  @override
  State<PreviewPage> createState() => _PreviewPageState();
}

class _PreviewPageState extends State<PreviewPage> {
  late final TextEditingController _baseController;
  late final TextEditingController _accountController;
  late final TextEditingController _passwordController;
  CodeClient? _client;
  AuthSession? _session;
  String _authError = '';
  bool _loggingIn = false;

  List<Codebase> _codebases = const [];
  List<Deliverable> _deliverables = const [];
  List<CodeFile> _files = const [];
  String? _codebase;
  String? _deliverable;
  String? _htmlFile;
  String _html = '';
  String _error = '';
  bool _loading = false;

  @override
  void initState() {
    super.initState();
    _baseController = TextEditingController(text: defaultApiBase);
    _accountController = TextEditingController();
    _passwordController = TextEditingController();
  }

  @override
  void dispose() {
    _baseController.dispose();
    _accountController.dispose();
    _passwordController.dispose();
    _client?.close();
    super.dispose();
  }

  Future<void> _login() async {
    setState(() {
      _authError = '';
      _loggingIn = true;
    });
    final api = AuthApi();
    try {
      final session = await api.login(
        _accountController.text,
        _passwordController.text,
      );
      if (!mounted) return;
      setState(() {
        _session = session;
        _passwordController.clear();
      });
    } catch (error) {
      if (!mounted) return;
      setState(
        () =>
            _authError = error is AuthException ? error.message : '登录失败，请稍后重试',
      );
    } finally {
      api.close();
      if (mounted) setState(() => _loggingIn = false);
    }
  }

  void _setClient(CodeClient client) {
    _client?.close();
    _client = client;
  }

  Future<void> _connect() async {
    final injected = widget.injectedClient;
    if (injected == null && _session == null) {
      setState(() => _error = '请先用身份云账号登录');
      return;
    }
    final client =
        injected ??
        HttpCodeClient(baseUrl: _baseController.text, token: _session!.token);
    _setClient(client);
    setState(() {
      _error = '';
      _loading = true;
      _codebases = const [];
      _deliverables = const [];
      _files = const [];
      _codebase = null;
      _deliverable = null;
      _htmlFile = null;
      _html = '';
    });
    try {
      final codebases = await _client!.listCodebases();
      if (!mounted) return;
      setState(() => _codebases = codebases);
      if (codebases.isNotEmpty) {
        await _selectCodebase(codebases.first.name);
      }
    } catch (error) {
      if (!mounted) return;
      setState(() => _error = _messageOf(error));
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _selectCodebase(String name) async {
    if (_client == null) return;
    setState(() {
      _codebase = name;
      _deliverable = null;
      _files = const [];
      _htmlFile = null;
      _html = '';
      _error = '';
    });
    try {
      final deliverables = await _client!.listDeliverables(name);
      if (!mounted) return;
      setState(() => _deliverables = deliverables);
      if (deliverables.isNotEmpty) {
        await _selectDeliverable(deliverables.first.id);
      }
    } catch (error) {
      if (!mounted) return;
      setState(() => _error = _messageOf(error));
    }
  }

  Future<void> _selectDeliverable(String id) async {
    final codebase = _codebase;
    if (_client == null || codebase == null) return;
    setState(() {
      _deliverable = id;
      _files = const [];
      _htmlFile = null;
      _html = '';
      _error = '';
    });
    try {
      final files = await _client!.listFiles(codebase, id);
      final htmlFiles = files.where((file) => file.isHtml).toList();
      if (!mounted) return;
      setState(() => _files = htmlFiles);
      if (htmlFiles.isNotEmpty) {
        await _selectHtml(htmlFiles.first.name);
      }
    } catch (error) {
      if (!mounted) return;
      setState(() => _error = _messageOf(error));
    }
  }

  Future<void> _selectHtml(String path) async {
    final codebase = _codebase;
    final deliverable = _deliverable;
    if (_client == null || codebase == null || deliverable == null) return;
    setState(() {
      _htmlFile = path;
      _html = '';
      _error = '';
    });
    try {
      final html = await _client!.fetchFileText(codebase, deliverable, path);
      if (!mounted) return;
      setState(() => _html = html);
    } catch (error) {
      if (!mounted) return;
      setState(() => _error = _messageOf(error));
    }
  }

  String _messageOf(Object error) =>
      error is ApiException ? error.message : '加载失败：$error';

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('量潮编程云工作台 · HTML 预览')),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Wrap(
              spacing: 12,
              runSpacing: 12,
              children: [
                SizedBox(
                  width: 320,
                  child: TextField(
                    controller: _baseController,
                    decoration: const InputDecoration(
                      labelText: '服务地址',
                      border: OutlineInputBorder(),
                      isDense: true,
                    ),
                  ),
                ),
                if (_session == null) ...[
                  SizedBox(
                    width: 220,
                    child: TextField(
                      controller: _accountController,
                      decoration: const InputDecoration(
                        labelText: '身份云账号',
                        border: OutlineInputBorder(),
                        isDense: true,
                      ),
                    ),
                  ),
                  SizedBox(
                    width: 220,
                    child: TextField(
                      controller: _passwordController,
                      obscureText: true,
                      decoration: const InputDecoration(
                        labelText: '身份云密码',
                        border: OutlineInputBorder(),
                        isDense: true,
                      ),
                    ),
                  ),
                  FilledButton(
                    onPressed: _loggingIn ? null : _login,
                    child: Text(_loggingIn ? '登录中…' : '登录'),
                  ),
                ] else ...[
                  Center(child: Text('已登录身份云：${_session!.username}')),
                  TextButton(
                    onPressed: () => setState(() => _session = null),
                    child: const Text('退出登录'),
                  ),
                ],
                FilledButton(
                  onPressed: _loading ? null : _connect,
                  child: Text(_loading ? '加载中…' : '连接并加载'),
                ),
              ],
            ),
            const SizedBox(height: 12),
            Wrap(
              spacing: 12,
              runSpacing: 12,
              children: [
                _selector<Codebase>(
                  label: '代码库',
                  value: _codebase,
                  items: _codebases,
                  idOf: (item) => item.name,
                  labelOf: (item) => '${item.title}（${item.name}）',
                  onChanged: _loading
                      ? null
                      : (value) {
                          if (value != null) _selectCodebase(value);
                        },
                ),
                _selector<Deliverable>(
                  label: '交付物',
                  value: _deliverable,
                  items: _deliverables,
                  idOf: (item) => item.id,
                  labelOf: (item) => '${item.title}（${item.status}）',
                  onChanged: _loading
                      ? null
                      : (value) {
                          if (value != null) _selectDeliverable(value);
                        },
                ),
                _selector<CodeFile>(
                  label: 'HTML 文件',
                  value: _htmlFile,
                  items: _files,
                  idOf: (item) => item.name,
                  labelOf: (item) => item.name,
                  onChanged: _loading
                      ? null
                      : (value) {
                          if (value != null) _selectHtml(value);
                        },
                ),
              ],
            ),
            if (_error.isNotEmpty) ...[
              const SizedBox(height: 12),
              Text(
                _error,
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            ],
            if (_authError.isNotEmpty) ...[
              const SizedBox(height: 12),
              Text(
                _authError,
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            ],
            const SizedBox(height: 12),
            Expanded(
              child: _html.isEmpty
                  ? const Center(child: Text('选择交付物中的 HTML 文件后在此渲染。'))
                  : DecoratedBox(
                      decoration: BoxDecoration(
                        border: Border.all(
                          color: Theme.of(context).colorScheme.outlineVariant,
                        ),
                        borderRadius: BorderRadius.circular(8),
                      ),
                      child: HtmlFrame(
                        html: _html,
                        title: _htmlFile ?? 'HTML 预览',
                      ),
                    ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _selector<T>({
    required String label,
    required String? value,
    required List<T> items,
    required String Function(T item) idOf,
    required String Function(T item) labelOf,
    required void Function(String? value)? onChanged,
  }) {
    final current = items.any((item) => idOf(item) == value) ? value : null;
    return SizedBox(
      width: 240,
      child: DropdownButtonFormField<String>(
        initialValue: current,
        decoration: InputDecoration(
          labelText: label,
          border: const OutlineInputBorder(),
          isDense: true,
        ),
        items: [
          for (final item in items)
            DropdownMenuItem(value: idOf(item), child: Text(labelOf(item))),
        ],
        onChanged: onChanged,
      ),
    );
  }
}
