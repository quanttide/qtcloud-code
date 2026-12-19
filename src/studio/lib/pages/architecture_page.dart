import 'package:flutter/material.dart';

import '../architecture/architecture_data.dart';
import '../architecture/architecture_layout.dart';

const Color _ink = Color(0xFF1F2328);
const Color _inkSoft = Color(0xFF59636E);
const Color _line = Color(0xFFD8DEE4);
const Color _card = Color(0xFFFFFFFF);
const Color _bg = Color(0xFFF6F8FA);
const Color _accent = Color(0xFF0969DA);

/// Studio 的「架构」页：只靠分层表达的四层系统架构图。
class ArchitecturePage extends StatelessWidget {
  const ArchitecturePage({super.key, this.architecture = providerArchitecture});

  final Architecture architecture;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: _bg,
      appBar: AppBar(title: const Text('架构')),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final diagram in architecture.diagrams)
              _DiagramView(diagram: diagram),
          ],
        ),
      ),
    );
  }
}

class _DiagramView extends StatelessWidget {
  const _DiagramView({required this.diagram});

  final ArchitectureDiagram diagram;

  @override
  Widget build(BuildContext context) {
    final layout = layoutDiagram(diagram);
    return Container(
      margin: const EdgeInsets.only(bottom: 10),
      padding: const EdgeInsets.all(6),
      decoration: BoxDecoration(
        color: _card,
        border: Border.all(color: _line),
        borderRadius: BorderRadius.circular(10),
      ),
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        child: SizedBox(
          width: layout.width,
          height: layout.height,
          child: Stack(
            children: [
              Positioned.fill(
                child: CustomPaint(painter: _DiagramBackgroundPainter(layout)),
              ),
              for (final placement in layout.nodes)
                Positioned(
                  left: placement.rect.left,
                  top: placement.rect.top,
                  width: placement.rect.width,
                  height: placement.rect.height,
                  child: placement.node.meta == null
                      ? _NodeCard(node: placement.node)
                      : Tooltip(
                          message: placement.node.meta!,
                          child: _NodeCard(node: placement.node),
                        ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class _NodeCard extends StatelessWidget {
  const _NodeCard({required this.node});

  final ArchitectureNode node;

  @override
  Widget build(BuildContext context) {
    final cut = node.name.indexOf('（');
    final name = cut > 0 ? node.name.substring(0, cut) : node.name;
    final realName = cut > 0 ? node.name.substring(cut) : null;

    final Color borderColor;
    final double borderWidth;
    switch (node.style) {
      case NodeStyle.solid:
        borderColor = _line;
        borderWidth = 1.5;
      case NodeStyle.accent:
        borderColor = _accent;
        borderWidth = 2.5;
      case NodeStyle.dashed:
        borderColor = _inkSoft;
        borderWidth = 1;
    }

    return Container(
      decoration: BoxDecoration(
        color: _card,
        border: Border.all(color: borderColor, width: borderWidth),
        borderRadius: BorderRadius.circular(13),
      ),
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 4),
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          _FittedLine(
            text: name,
            style: const TextStyle(
              fontSize: 16,
              fontWeight: FontWeight.w600,
              color: _ink,
              height: 1.15,
            ),
          ),
          if (realName != null)
            _FittedLine(
              text: realName,
              style: const TextStyle(
                fontSize: 11,
                fontFamily: 'monospace',
                color: _inkSoft,
                height: 1.15,
              ),
            ),
          if (node.detail.isNotEmpty)
            _FittedLine(
              text: node.detail,
              style: const TextStyle(
                fontSize: 11.5,
                color: _inkSoft,
                height: 1.15,
              ),
            ),
        ],
      ),
    );
  }
}

class _FittedLine extends StatelessWidget {
  const _FittedLine({required this.text, required this.style});

  final String text;
  final TextStyle style;

  @override
  Widget build(BuildContext context) {
    return FittedBox(
      fit: BoxFit.scaleDown,
      child: Text(text, maxLines: 1, style: style),
    );
  }
}

class _DiagramBackgroundPainter extends CustomPainter {
  const _DiagramBackgroundPainter(this.layout);

  final DiagramLayout layout;

  @override
  void paint(Canvas canvas, Size size) {
    _paintText(
      canvas,
      layout.title,
      const Offset(canvasPad, 4),
      const TextStyle(
        fontSize: 17,
        fontWeight: FontWeight.w700,
        color: _ink,
        letterSpacing: 0.7,
      ),
    );

    for (final label in layout.bandLabels) {
      _paintText(
        canvas,
        label.text,
        Offset(label.x, label.y - 12),
        const TextStyle(fontSize: 12, color: _inkSoft, letterSpacing: 1.4),
      );
    }

    final borderPaint = Paint()
      ..style = PaintingStyle.stroke
      ..color = _inkSoft.withValues(alpha: 0.75)
      ..strokeWidth = 1;
    for (final group in layout.groups) {
      final rrect = RRect.fromRectAndRadius(
        group.rect,
        const Radius.circular(16),
      );
      _drawDashedRoundedRect(canvas, rrect, borderPaint);
      _paintText(
        canvas,
        group.label,
        Offset(group.rect.left + groupPad, group.rect.top + 5),
        const TextStyle(
          fontSize: 12,
          fontWeight: FontWeight.w600,
          color: _inkSoft,
          letterSpacing: 0.5,
        ),
      );
    }
  }

  void _drawDashedRoundedRect(Canvas canvas, RRect rrect, Paint paint) {
    final path = Path()..addRRect(rrect);
    for (final metric in path.computeMetrics()) {
      var distance = 0.0;
      while (distance < metric.length) {
        final end = (distance + 6).clamp(0.0, metric.length);
        canvas.drawPath(metric.extractPath(distance, end), paint);
        distance += 10;
      }
    }
  }

  void _paintText(Canvas canvas, String text, Offset offset, TextStyle style) {
    final painter = TextPainter(
      text: TextSpan(text: text, style: style),
      textDirection: TextDirection.ltr,
      maxLines: 1,
    )..layout();
    painter.paint(canvas, offset);
  }

  @override
  bool shouldRepaint(covariant _DiagramBackgroundPainter oldDelegate) =>
      oldDelegate.layout != layout;
}
