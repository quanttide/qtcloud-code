// ignore_for_file: avoid_web_libraries_in_flutter
import 'dart:js_interop';
import 'dart:ui_web' as ui_web;

import 'package:flutter/widgets.dart';
import 'package:web/web.dart' as web;

int _nextViewId = 0;

/// 在 Web 上用 iframe 渲染 HTML 文本（`srcdoc`）。
///
/// iframe 只允许脚本执行，不与主页面同源，避免生成的页面读取本页凭据。
class HtmlFrame extends StatefulWidget {
  const HtmlFrame({super.key, required this.html, required this.title});

  final String html;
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
    if (oldWidget.html != widget.html || oldWidget.title != widget.title) {
      _registerView();
    }
  }

  void _registerView() {
    final type = 'qtcloud-code-html-frame-${_nextViewId++}';
    ui_web.platformViewRegistry.registerViewFactory(type, (int viewId) {
      final frame = web.HTMLIFrameElement();
      frame.setAttribute('sandbox', 'allow-scripts');
      frame.setAttribute('title', widget.title);
      frame.srcdoc = widget.html.toJS;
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
