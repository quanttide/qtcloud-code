import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_code_studio/api/code_api.dart';
import 'package:qtcloud_code_studio/main.dart';
import 'package:qtcloud_code_studio/pages/preview_page.dart';

class FakeCodeClient implements CodeClient {
  FakeCodeClient({this.previewUrl = '', this.accessUrl = ''});

  final String previewUrl;
  final String accessUrl;

  Application _application() => Application.fromJson({
    'name': 'class-manager',
    'title': '班级管理',
    'description': '管理班级、登记学员、查询记录',
    'codebase': 'class-manager',
    'status': 'published',
    'preview_url': previewUrl,
    'access_url': accessUrl,
    'updated_at': '2026-12-29T10:00:00Z',
    if (accessUrl.isNotEmpty)
      'published': {
        'version': 'v1',
        'published_at': '2026-12-29T10:00:00Z',
        'url': accessUrl,
      },
  });

  @override
  Future<List<Application>> listApplications() async => [_application()];

  @override
  Future<Application> getApplication(String name) async => _application();

  @override
  void close() {}
}

void main() {
  testWidgets('工作台首页有侧边导航，默认展示应用预览页', (tester) async {
    await tester.pumpWidget(const CodeStudioApp());
    expect(find.text('编程云工作台'), findsOneWidget);
    expect(find.text('预览'), findsOneWidget);
    expect(find.text('架构'), findsOneWidget);
    expect(find.text('量潮编程云工作台 · 应用预览'), findsOneWidget);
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

  testWidgets('连接后选择应用并展示 Runner 预览地址与访问链接', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: PreviewPage(
          injectedClient: FakeCodeClient(
            previewUrl: 'https://apps.example/preview/class-manager/',
            accessUrl: 'https://apps.example/a/class-manager/',
          ),
        ),
      ),
    );
    await tester.tap(find.text('连接并加载'));
    await tester.pumpAndSettle();

    expect(find.text('班级管理（class-manager）'), findsOneWidget);
    expect(find.text('状态：已发布'), findsOneWidget);
    expect(find.textContaining('应用预览：班级管理'), findsOneWidget);
    expect(
      find.textContaining('https://apps.example/preview/class-manager/'),
      findsOneWidget,
    );
    expect(
      find.textContaining('https://apps.example/a/class-manager/'),
      findsOneWidget,
    );
    expect(find.text('在新窗口打开预览'), findsOneWidget);
  });

  testWidgets('应用尚未运行预览时给出提示', (tester) async {
    await tester.pumpWidget(
      MaterialApp(home: PreviewPage(injectedClient: FakeCodeClient())),
    );
    await tester.tap(find.text('连接并加载'));
    await tester.pumpAndSettle();

    expect(find.text('状态：已发布'), findsOneWidget);
    expect(find.text('该应用尚未运行预览，请在 Lite 或 CLI 运行后查看。'), findsOneWidget);
  });
}
