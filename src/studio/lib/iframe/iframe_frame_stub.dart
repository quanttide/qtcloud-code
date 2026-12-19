import 'package:flutter/widgets.dart';

/// 非 Web 平台的占位实现；页面在 Web 上使用 iframe 渲染 HTML。
class HtmlFrame extends StatelessWidget {
  const HtmlFrame({super.key, required this.html, required this.title});

  final String html;
  final String title;

  @override
  Widget build(BuildContext context) {
    return Center(child: Text('HTML 预览：$title'));
  }
}
