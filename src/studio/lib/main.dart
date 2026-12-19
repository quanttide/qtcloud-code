import 'package:flutter/material.dart';

import 'api/code_api.dart';
import 'pages/studio_shell.dart';

void main() {
  runApp(const CodeStudioApp());
}

/// 量潮编程云工作台：侧边导航切换 HTML 预览与系统架构。
class CodeStudioApp extends StatelessWidget {
  const CodeStudioApp({super.key, this.injectedClient});

  final CodeClient? injectedClient;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: '量潮编程云工作台',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.blue),
      ),
      home: StudioShell(injectedClient: injectedClient),
    );
  }
}
