// ignore_for_file: avoid_web_libraries_in_flutter
import 'dart:ui_web' as ui_web;

import 'package:flutter/widgets.dart';
import 'package:web/web.dart' as web;

int _nextViewId = 0;

/// 在 Web 上用 iframe 嵌入 Runner 的应用预览地址。
///
/// 沙箱允许脚本、表单与同源（iframe 自身同源 Runner，应用代码才能调用同源记录 API），
/// 但不同源主页面，读不到工作台的凭据。
class HtmlFrame extends StatefulWidget {
  const HtmlFrame({super.key, required this.url, required this.title});

  final String url;
  final String title;

  @override
  State<HtmlFrame> createState() => _HtmlFrameState();
}

class _HtmlFrameState extends State<HtmlFrame> {
  late String _viewType;

  @override
  void initState() {
    super.initState();
    _registerView();
  }

  @override
  void didUpdateWidget(covariant HtmlFrame oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.url != widget.url || oldWidget.title != widget.title) {
      _registerView();
    }
  }

  void _registerView() {
    final type = 'qtcloud-code-app-frame-${_nextViewId++}';
    ui_web.platformViewRegistry.registerViewFactory(type, (int viewId) {
      final frame = web.HTMLIFrameElement();
      frame.setAttribute(
        'sandbox',
        'allow-scripts allow-same-origin allow-forms',
      );
      frame.setAttribute('title', widget.title);
      frame.src = widget.url;
      frame.style.border = '0';
      frame.style.width = '100%';
      frame.style.height = '100%';
      return frame;
    });
    _viewType = type;
  }

  @override
  Widget build(BuildContext context) {
    return HtmlElementView(viewType: _viewType);
  }
}

/// 在 Web 上用新窗口打开外部链接。
void openUrlInNewWindow(String url) {
  if (url.trim().isEmpty) return;
  web.window.open(url, '_blank');
}
