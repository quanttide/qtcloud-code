import 'package:flutter/widgets.dart';

/// 非 Web 平台的占位实现；页面在 Web 上使用 iframe 渲染 Runner 预览地址。
class HtmlFrame extends StatelessWidget {
  const HtmlFrame({super.key, required this.url, required this.title});

  final String url;
  final String title;

  @override
  Widget build(BuildContext context) {
    return Center(child: Text('应用预览：$title\n$url'));
  }
}

/// 非 Web 平台的新窗口打开占位实现。
void openUrlInNewWindow(String url) {}
