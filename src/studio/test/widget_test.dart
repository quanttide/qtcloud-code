import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_code_studio/api/code_api.dart';
import 'package:qtcloud_code_studio/main.dart';
import 'package:qtcloud_code_studio/pages/preview_page.dart';

class FakeCodeClient implements CodeClient {
  @override
  Future<List<Codebase>> listCodebases() async => [
    Codebase.fromJson({'id': '1', 'name': 'web', 'title': '网页生成'}),
  ];

  @override
  Future<List<Deliverable>> listDeliverables(String codebase) async => [
    Deliverable.fromJson({'id': 'dl-1', 'title': '落地页', 'status': 'draft'}),
  ];

  @override
  Future<List<CodeFile>> listFiles(String codebase, String deliverable) async =>
      [
        CodeFile.fromJson({'name': 'index.html', 'size': 12}),
        CodeFile.fromJson({'name': 'main.js', 'size': 3}),
      ];

  @override
  Future<String> fetchFileText(
    String codebase,
    String deliverable,
    String path,
  ) async => '<h1>预览</h1>';

  @override
  void close() {}
}

void main() {
  testWidgets('工作台首页有侧边导航，默认展示预览页', (tester) async {
    await tester.pumpWidget(const CodeStudioApp());
    expect(find.text('编程云工作台'), findsOneWidget);
    expect(find.text('预览'), findsOneWidget);
    expect(find.text('架构'), findsOneWidget);
    expect(find.text('量潮编程云工作台 · HTML 预览'), findsOneWidget);
    expect(find.text('连接并加载'), findsOneWidget);
  });

  testWidgets('侧边导航切到架构页，展示架构图节点', (tester) async {
    await tester.pumpWidget(const CodeStudioApp());
    await tester.tap(find.text('架构'));
    await tester.pumpAndSettle();

    expect(find.text('量潮课堂小程序'), findsOneWidget);
    expect(find.text('公共 API 网关'), findsOneWidget);
    expect(find.text('连接并加载'), findsNothing);
  });

  testWidgets('连接后加载代码库、交付物与 HTML 文件并展示预览', (tester) async {
    await tester.pumpWidget(
      MaterialApp(home: PreviewPage(injectedClient: FakeCodeClient())),
    );
    await tester.tap(find.text('连接并加载'));
    await tester.pumpAndSettle();
    expect(find.text('HTML 预览：index.html'), findsOneWidget);
    expect(find.text('落地页（draft）'), findsOneWidget);
  });
}
