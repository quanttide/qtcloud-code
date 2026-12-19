import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_code_studio/architecture/architecture_data.dart';
import 'package:qtcloud_code_studio/architecture/architecture_layout.dart';

void main() {
  final diagram = providerArchitecture.diagrams.first;

  test('架构图契约：四层、四组业务线，节点都登记在列里', () {
    expect(providerArchitecture.diagrams.map((item) => item.id), ['provider']);
    expect(diagram.columns.map((column) => column.key), [
      'clients',
      'entry',
      'core',
      'platform',
    ]);
    expect(diagram.groups.map((group) => group.id), [
      'group-qtclass',
      'group-qtdata',
      'group-qtcloud',
      'group-qtconsult',
    ]);

    final ids = diagram.nodes.map((node) => node.id).toList();
    expect(ids.toSet().length, ids.length);
    final columnKeys = diagram.columns.map((column) => column.key).toSet();
    for (final node in diagram.nodes) {
      expect(columnKeys.contains(node.column), isTrue);
      expect(node.detail.trim().isNotEmpty, isTrue, reason: '${node.id} 缺通俗解释');
      expect(node.name.contains('qtcloud-x-provider'), isFalse);
    }
    for (final group in diagram.groups) {
      expect(group.members.isNotEmpty, isTrue);
      for (final id in group.members) {
        final node = diagram.nodes.firstWhere(
          (candidate) => candidate.id == id,
        );
        expect(node.column, 'clients');
      }
    }
    expect(diagram.nodesIn('core').map((node) => node.id), [
      'class-provider',
      'data-provider',
      'cloud-provider',
      'consult-provider',
    ]);
    expect(diagram.nodesIn('platform').map((node) => node.id), [
      'platform-auth',
    ]);
    expect(
      diagram.nodes.map((node) => node.name).join(' ').contains('OSS'),
      isFalse,
    );
  });

  test('排版：四个产品线组同一行，组内端位同一行，服务端同一行', () {
    final layout = layoutDiagram(diagram);
    expect(layout.nodes.length, diagram.nodes.length);
    expect(layout.groups.length, 4);

    final groupTops = layout.groups.map((group) => group.rect.top).toSet();
    expect(groupTops.length, 1);
    final groupLefts = layout.groups.map((group) => group.rect.left).toSet();
    expect(groupLefts.length, 4);

    final rectById = {
      for (final placement in layout.nodes) placement.node.id: placement.rect,
    };
    for (final group in diagram.groups) {
      final tops = group.members.map((id) => rectById[id]!.top).toSet();
      expect(tops.length, 1, reason: '${group.label} 组内端位应同一行');
    }
    final coreTops = [
      'class-provider',
      'data-provider',
      'cloud-provider',
      'consult-provider',
    ].map((id) => rectById[id]!.top).toSet();
    expect(coreTops.length, 1);
  });
}
