import 'package:flutter/material.dart';

import 'pages/preview_page.dart';

void main() {
  runApp(const CodeStudioApp());
}

/// 量潮编程云工作台：选择代码库与交付物，通过 iframe 渲染代码生成的 HTML。
class CodeStudioApp extends StatelessWidget {
  const CodeStudioApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: '量潮编程云工作台',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.blue),
      ),
      home: const PreviewPage(),
    );
  }
}
