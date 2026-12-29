import 'package:flutter/material.dart';

import '../api/code_api.dart';
import '../auth/auth_api.dart';
import '../iframe/iframe_frame.dart';

/// 预览页：登录 → 列出应用 → 选择应用 → 打开 Runner 预览地址（只读）。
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

  List<Application> _applications = const [];
  String? _selectedApp;
  Application? _application;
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
      _applications = const [];
      _selectedApp = null;
      _application = null;
    });
    try {
      final applications = await _client!.listApplications();
      if (!mounted) return;
      setState(() => _applications = applications);
      if (applications.isNotEmpty) {
        await _selectApplication(applications.first.name);
      }
    } catch (error) {
      if (!mounted) return;
      setState(() => _error = _messageOf(error));
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _selectApplication(String name) async {
    if (_client == null) return;
    setState(() {
      _selectedApp = name;
      _application = null;
      _error = '';
    });
    try {
      final application = await _client!.getApplication(name);
      if (!mounted) return;
      setState(() => _application = application);
    } catch (error) {
      if (!mounted) return;
      setState(() => _error = _messageOf(error));
    }
  }

  String _messageOf(Object error) {
    if (error is ApiException) {
      switch (error.status) {
        case 401:
          return '登录已过期，请重新登录';
        case 403:
          return '没有权限执行该操作';
        case 404:
          return '目标不存在或已下线';
        case 409:
          return '操作冲突，请稍后重试';
        default:
          return error.message;
      }
    }
    return '加载失败，请稍后重试';
  }

  @override
  Widget build(BuildContext context) {
    final application = _application;
    final previewUrl = application?.previewUrl ?? '';
    final accessUrl = application?.effectiveAccessUrl ?? '';

    return Scaffold(
      appBar: AppBar(title: const Text('量潮编程云工作台 · 应用预览')),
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
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                SizedBox(
                  width: 280,
                  child: DropdownButtonFormField<String>(
                    initialValue:
                        _applications.any((item) => item.name == _selectedApp)
                        ? _selectedApp
                        : null,
                    isExpanded: true,
                    decoration: const InputDecoration(
                      labelText: '应用',
                      border: OutlineInputBorder(),
                      isDense: true,
                    ),
                    items: [
                      for (final item in _applications)
                        DropdownMenuItem(
                          value: item.name,
                          child: Text('${item.displayTitle}（${item.name}）'),
                        ),
                    ],
                    onChanged: _loading
                        ? null
                        : (value) {
                            if (value != null) _selectApplication(value);
                          },
                  ),
                ),
                if (application != null) ...[
                  Text('状态：${application.statusLabel}'),
                  if (accessUrl.isNotEmpty)
                    TextButton(
                      onPressed: () => openUrlInNewWindow(accessUrl),
                      child: const Text('在新窗口打开访问链接'),
                    ),
                ],
                if (previewUrl.isNotEmpty)
                  TextButton(
                    onPressed: () => openUrlInNewWindow(previewUrl),
                    child: const Text('在新窗口打开预览'),
                  ),
              ],
            ),
            if (application != null && accessUrl.isNotEmpty) ...[
              const SizedBox(height: 8),
              SelectableText('访问链接：$accessUrl'),
            ],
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
              child: _applications.isEmpty
                  ? Center(child: Text(_loading ? '加载中…' : '连接并加载应用后在此预览。'))
                  : application == null
                  ? const Center(child: Text('选择应用后在此预览。'))
                  : previewUrl.isEmpty
                  ? const Center(child: Text('该应用尚未运行预览，请在 Lite 或 CLI 运行后查看。'))
                  : DecoratedBox(
                      decoration: BoxDecoration(
                        border: Border.all(
                          color: Theme.of(context).colorScheme.outlineVariant,
                        ),
                        borderRadius: BorderRadius.circular(8),
                      ),
                      child: HtmlFrame(
                        url: previewUrl,
                        title: application.displayTitle,
                      ),
                    ),
            ),
          ],
        ),
      ),
    );
  }
}
