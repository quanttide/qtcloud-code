import 'dart:math' as math;
import 'dart:ui';

import 'architecture_data.dart';

/// 架构图的排版常量与 Lite 版保持同一口径。
const double nodeWidth = 210;
const double nodeHeight = 92;
const double nodeGap = 26;
const double groupPad = 14;
const double groupLabelHeight = 24;
const double bandLabelHeight = 24;
const double bandGap = 42;
const double titleHeight = 34;
const double canvasPad = 16;
const double blockGap = 32;

class NodePlacement {
  const NodePlacement({required this.node, required this.rect});

  final ArchitectureNode node;
  final Rect rect;
}

class GroupPlacement {
  const GroupPlacement({required this.label, required this.rect});

  final String label;
  final Rect rect;
}

class LabelPlacement {
  const LabelPlacement({required this.text, required this.x, required this.y});

  final String text;
  final double x;
  final double y;
}

class DiagramLayout {
  const DiagramLayout({
    required this.width,
    required this.height,
    required this.title,
    required this.bandLabels,
    required this.groups,
    required this.nodes,
  });

  final double width;
  final double height;
  final String title;
  final List<LabelPlacement> bandLabels;
  final List<GroupPlacement> groups;
  final List<NodePlacement> nodes;
}

class _Block {
  const _Block({required this.nodes, required this.grouped, this.label});

  final List<ArchitectureNode> nodes;
  final bool grouped;
  final String? label;

  double get width {
    final rowWidth =
        nodes.length * nodeWidth + math.max(0, nodes.length - 1) * nodeGap;
    return rowWidth + (grouped ? groupPad * 2 : 0);
  }

  double get height =>
      nodeHeight + (grouped ? groupPad * 2 + groupLabelHeight : 0);
}

List<_Block> _blocksOf(ArchitectureDiagram diagram, String columnKey) {
  final bandNodes = diagram.nodesIn(columnKey);
  final groups = diagram.groups
      .where(
        (group) =>
            group.members.any((id) => bandNodes.any((node) => node.id == id)),
      )
      .toList(growable: false);
  final byId = {for (final node in bandNodes) node.id: node};

  final blocks = <_Block>[
    for (final group in groups)
      _Block(
        label: group.label,
        grouped: true,
        nodes: [
          for (final id in group.members)
            if (byId[id] != null) byId[id]!,
        ],
      ),
  ];

  final groupedIds = groups.expand((group) => group.members).toSet();
  final rest = bandNodes
      .where((node) => !groupedIds.contains(node.id))
      .toList(growable: false);
  if (rest.isNotEmpty) {
    blocks.add(_Block(nodes: rest, grouped: false));
  }
  return blocks;
}

double _rowWidth(List<_Block> blocks) {
  if (blocks.isEmpty) return 0;
  return blocks.fold<double>(0, (sum, block) => sum + block.width) +
      (blocks.length - 1) * blockGap;
}

DiagramLayout layoutDiagram(ArchitectureDiagram diagram) {
  final bands = diagram.columns
      .where((column) => diagram.nodesIn(column.key).isNotEmpty)
      .toList(growable: false);
  final bandBlocks = [
    for (final band in bands) (band, _blocksOf(diagram, band.key)),
  ];

  final maxRowWidth = bandBlocks.fold<double>(
    0,
    (widest, entry) => math.max(widest, _rowWidth(entry.$2)),
  );
  final width = maxRowWidth + canvasPad * 2;

  var cursorY = titleHeight + 6;
  final bandLabels = <LabelPlacement>[];
  final groups = <GroupPlacement>[];
  final nodes = <NodePlacement>[];

  for (final (band, blocks) in bandBlocks) {
    bandLabels.add(
      LabelPlacement(text: band.label, x: canvasPad, y: cursorY + 14),
    );
    cursorY += bandLabelHeight;

    var x = (width - _rowWidth(blocks)) / 2;
    final top = cursorY;
    var rowHeight = 0.0;
    for (final block in blocks) {
      final left = x;
      final blockWidth = block.width;
      final blockHeight = block.height;
      rowHeight = math.max(rowHeight, blockHeight);

      if (block.grouped) {
        groups.add(
          GroupPlacement(
            label: block.label ?? '',
            rect: Rect.fromLTWH(left, top, blockWidth, blockHeight),
          ),
        );
      }

      final rowWidth =
          block.nodes.length * nodeWidth +
          math.max(0, block.nodes.length - 1) * nodeGap;
      final startX = left + (blockWidth - rowWidth) / 2;
      final innerTop = top + (block.grouped ? groupPad + groupLabelHeight : 0);
      for (var index = 0; index < block.nodes.length; index++) {
        nodes.add(
          NodePlacement(
            node: block.nodes[index],
            rect: Rect.fromLTWH(
              startX + index * (nodeWidth + nodeGap),
              innerTop,
              nodeWidth,
              nodeHeight,
            ),
          ),
        );
      }

      x += blockWidth + blockGap;
    }

    cursorY += rowHeight + 12;
    cursorY += bandGap - 12;
  }

  final height = cursorY - bandGap + canvasPad;
  return DiagramLayout(
    width: width,
    height: height,
    title: diagram.title,
    bandLabels: bandLabels,
    groups: groups,
    nodes: nodes,
  );
}
