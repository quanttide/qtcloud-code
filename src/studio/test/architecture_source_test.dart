import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_code_studio/architecture/architecture_data.dart';

/// 事实不改写：域名要在各仓 deploy workflow 里出现，接口路径与桶名要在
/// provider README 里出现。源仓工作副本不在时整组跳过。
void main() {
  final qtclassRoot = Directory(
    '../../../../../../defaults/quanttide-tech/apps/qtclass',
  );
  final qtcloudRoot = Directory(
    '../../../../../../defaults/quanttide-tech/apps/qtcloud',
  );
  final qtconsultRoot = Directory(
    '../../../../../../defaults/quanttide-tech/apps/qtconsult',
  );

  String readFrom(Directory root, String relative) =>
      File('${root.path}/$relative').readAsStringSync();

  group('系统构成与 qtclass 仓一致', () {
    final available = qtclassRoot.existsSync();

    test('端位域名、接口路径与桶名来自源仓', () {
      final workflows = available
          ? ['deploy-lite.yml', 'deploy-site.yml', 'deploy-studio.yml']
                .map((name) => readFrom(qtclassRoot, '.github/workflows/$name'))
                .join('\n')
          : '';
      final providerReadme = available
          ? readFrom(qtclassRoot, 'src/provider/README.md')
          : '';

      for (final domain in [
        'class.quanttide.com',
        'lite.class.quanttide.com',
        'studio.class.quanttide.com',
      ]) {
        expect(workflows.contains(domain), isTrue, reason: domain);
      }
      for (final path in [
        '/courses',
        '/cohorts',
        '/content',
        '/me',
        '/healthz',
      ]) {
        expect(providerReadme.contains(path), isTrue, reason: path);
      }
      expect(providerReadme.contains('qtclass-provider'), isTrue);
      expect(providerReadme.contains('content/'), isTrue);
      expect(providerReadme.contains('qtcloud-auth'), isTrue);

      final deployWorkflow = available
          ? readFrom(qtclassRoot, '.github/workflows/deploy-provider.yml')
          : '';
      for (final bucket in ['qtclass-site', 'qtclass-lite', 'qtclass-studio']) {
        expect(workflows.contains(bucket), isTrue, reason: bucket);
      }
      expect(deployWorkflow.contains('qtclass-provider'), isTrue);
      expect(deployWorkflow.contains('terraform'), isTrue);
    }, skip: available ? null : 'qtclass 仓工作副本不在');

    test('构成图里登记了四条产品线', () {
      final diagram = providerArchitecture.diagrams.first;
      expect(diagram.groups.map((group) => group.id), [
        'group-qtclass',
        'group-qtdata',
        'group-qtcloud',
        'group-qtconsult',
      ]);
    });
  });

  test('qtdata 侧的 provider 事实来自 qtcloud-data 仓', () {
    final readme = File(
      '../../../../../../domains/quanttide-data/apps/qtcloud-data/src/provider/README.md',
    );
    if (!readme.existsSync()) return;
    expect(readme.readAsStringSync().contains('/blueprints'), isTrue);
  });

  group('量潮云端位与 qtcloud 仓一致', () {
    final available = qtcloudRoot.existsSync();

    test('端位域名与服务端接口来自源仓', () {
      final workflows = available
          ? ['deploy-lite.yml', 'deploy-site.yml', 'deploy-studio.yml']
                .map((name) => readFrom(qtcloudRoot, '.github/workflows/$name'))
                .join('\n')
          : '';
      for (final domain in [
        'lite.cloud.quanttide.com',
        'cloud.quanttide.com',
        'studio.cloud.quanttide.com',
      ]) {
        expect(workflows.contains(domain), isTrue, reason: domain);
      }
      final readme = readFrom(qtcloudRoot, 'src/provider/README.md');
      expect(readme.contains('/healthz'), isTrue);
    }, skip: available ? null : 'qtcloud 仓工作副本不在');
  });

  group('量潮咨询端位与 qtconsult 仓一致', () {
    final available = qtconsultRoot.existsSync();

    test('端位域名与服务端接口来自源仓', () {
      final workflows = available
          ? ['deploy-lite.yml', 'deploy-site.yml']
                .map(
                  (name) => readFrom(qtconsultRoot, '.github/workflows/$name'),
                )
                .join('\n')
          : '';
      for (final domain in [
        'lite.consult.quanttide.com',
        'consult.quanttide.com',
      ]) {
        expect(workflows.contains(domain), isTrue, reason: domain);
      }
      final readme = readFrom(qtconsultRoot, 'src/provider/README.md');
      expect(readme.contains('/workspaces'), isTrue);
    }, skip: available ? null : 'qtconsult 仓工作副本不在');
  });
}
