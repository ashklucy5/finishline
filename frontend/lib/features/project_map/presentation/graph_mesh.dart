import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../../design_system/tokens/map_tokens.dart';
import '../layout/graph_layout.dart';

class GraphMeshCache {
  Size? _size;

  Path? _fine;

  Path? _major;

  List<Offset> _points = const [];

  Path get fine => _fine!;

  Path get major => _major!;

  List<Offset> get points => _points;

  void prepare(Size size) {
    if (_size == size &&
        _fine != null &&
        _major != null) {
      return;
    }

    final fine = Path();
    final major = Path();
    final points = <Offset>[];

    final compact = size.width < 650;

    final spacing = compact ? 34.0 : 46.0;

    final columns = (size.width / spacing).ceil() + 14;

    final rows = (size.height / spacing).ceil() + 14;

    final center = size.center(Offset.zero);

    final halfWidth = math.max(
      size.width * .5,
      1.0,
    );

    final halfHeight = math.max(
      size.height * .5,
      1.0,
    );

    Offset project(double x, double y) {
      final normalizedX = x / halfWidth;
      final normalizedY = y / halfHeight;

      final perspective = 1.0 +
          normalizedY.clamp(-1.5, 1.5) * .105;

      final curvature = math.sin(
        normalizedX * 1.55,
      ) *
          spacing *
          .34;

      final wave = math.cos(
        normalizedY * 1.75,
      ) *
          spacing *
          .18;

      final depth = normalizedX *
          normalizedX *
          spacing *
          .105;

      return Offset(
        center.dx +
            x * perspective +
            wave,
        center.dy +
            y +
            curvature +
            depth,
      );
    }

    final columnStart = -(columns ~/ 2);
    final columnEnd = columns ~/ 2;

    final rowStart = -(rows ~/ 2);
    final rowEnd = rows ~/ 2;

    for (var column = columnStart;
        column <= columnEnd;
        column++) {
      final path = column % 4 == 0
          ? major
          : fine;

      final x = column * spacing;

      final first = project(
        x,
        rowStart * spacing,
      );

      path.moveTo(first.dx, first.dy);

      for (var row = rowStart;
          row < rowEnd;
          row++) {
        final current = project(
          x,
          row * spacing,
        );

        final middle = project(
          x,
          (row + .5) * spacing,
        );

        final end = project(
          x,
          (row + 1) * spacing,
        );

        final control = middle * 2 -
            (current + end) * .5;

        path.quadraticBezierTo(
          control.dx,
          control.dy,
          end.dx,
          end.dy,
        );
      }
    }

    for (var row = rowStart;
        row <= rowEnd;
        row++) {
      final path = row % 4 == 0
          ? major
          : fine;

      final y = row * spacing;

      final first = project(
        columnStart * spacing,
        y,
      );

      path.moveTo(first.dx, first.dy);

      for (var column = columnStart;
          column < columnEnd;
          column++) {
        final current = project(
          column * spacing,
          y,
        );

        final middle = project(
          (column + .5) * spacing,
          y,
        );

        final end = project(
          (column + 1) * spacing,
          y,
        );

        final control = middle * 2 -
            (current + end) * .5;

        path.quadraticBezierTo(
          control.dx,
          control.dy,
          end.dx,
          end.dy,
        );

        if (column.isEven && row.isEven) {
          points.add(current);
        }
      }
    }

    _size = size;
    _fine = fine;
    _major = major;
    _points = List.unmodifiable(points);
  }

  void clear() {
    _size = null;
    _fine = null;
    _major = null;
    _points = const [];
  }
}

class GraphMeshPainter extends CustomPainter {
  GraphMeshPainter({
    required this.camera,
    required this.dark,
    required this.conservative,
    required this.reduceTransparency,
    required this.cache,
  });

  final GraphCamera camera;

  final bool dark;

  final bool conservative;

  final bool reduceTransparency;

  final GraphMeshCache cache;

  MapPalette get palette {
    return dark
        ? MapPalette.dark
        : MapPalette.light;
  }

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty ||
        !size.width.isFinite ||
        !size.height.isFinite) {
      return;
    }

    final bounds = Offset.zero & size;

    canvas.save();

    canvas.clipRect(bounds);

    canvas.drawRect(
      bounds,
      Paint()..color = palette.canvas,
    );

    if (reduceTransparency || conservative) {
      canvas.restore();
      return;
    }

    _paintAtmosphere(canvas, size);

    cache.prepare(size);

    final center = size.center(Offset.zero);

    final horizontal = camera.offset.dx - center.dx;
    final vertical = camera.offset.dy - center.dy;

    final driftX = math.atan(
      horizontal / 700,
    ) *
        18;

    final driftY = math.atan(
      vertical / 700,
    ) *
        14;

    final zoom = 1.0 +
        math.atan(camera.scale - 1) * .035;

    canvas.save();

    canvas.translate(
      center.dx + driftX,
      center.dy + driftY,
    );

    canvas.scale(zoom);

    canvas.translate(
      -center.dx,
      -center.dy,
    );

    final meshColor = dark
        ? const Color(0xFFA8B9D7)
        : const Color(0xFF78889F);

    final shaderArea = Rect.fromCenter(
      center: center,
      width: size.width * 1.55,
      height: size.height * 1.55,
    );

    Shader meshShader(double strength) {
      return RadialGradient(
        center: const Alignment(0, -.06),
        radius: .76,
        colors: [
          meshColor.withValues(
            alpha: strength * .30,
          ),
          meshColor.withValues(
            alpha: strength * .64,
          ),
          meshColor.withValues(
            alpha: strength,
          ),
          meshColor.withValues(
            alpha: strength * .42,
          ),
          meshColor.withValues(alpha: 0),
        ],
        stops: const [
          0,
          .25,
          .57,
          .84,
          1,
        ],
      ).createShader(shaderArea);
    }

    final finePaint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = .65
      ..isAntiAlias = true
      ..shader = meshShader(
        dark ? .105 : .085,
      );

    final majorPaint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = .85
      ..isAntiAlias = true
      ..shader = meshShader(
        dark ? .16 : .125,
      );

    canvas.drawPath(
      cache.fine,
      finePaint,
    );

    canvas.drawPath(
      cache.major,
      majorPaint,
    );

    _paintIntersections(
      canvas,
      size,
      meshColor,
    );

    canvas.restore();

    _paintEdgeFade(
      canvas,
      size,
    );

    canvas.restore();
  }

  void _paintAtmosphere(
    Canvas canvas,
    Size size,
  ) {
    final center = Offset(
      size.width * .5,
      size.height * .48,
    );

    final radius = math.max(
      size.width,
      size.height,
    ) *
        .62;

    final paint = Paint()
      ..shader = RadialGradient(
        colors: [
          palette.selected.withValues(
            alpha: dark ? .035 : .025,
          ),
          palette.canvas.withValues(
            alpha: 0,
          ),
        ],
      ).createShader(
        Rect.fromCircle(
          center: center,
          radius: radius,
        ),
      );

    canvas.drawRect(
      Offset.zero & size,
      paint,
    );
  }

  void _paintIntersections(
    Canvas canvas,
    Size size,
    Color meshColor,
  ) {
    final center = size.center(Offset.zero);

    final bounds = (Offset.zero & size).inflate(80);

    final radius = math.max(
      math.min(size.width, size.height) * .85,
      1.0,
    );

    final pointPaint = Paint()
      ..isAntiAlias = true;

    final haloPaint = Paint()
      ..isAntiAlias = true;

    for (final point in cache.points) {
      if (!bounds.contains(point)) {
        continue;
      }

      final distance = (point - center).distance;

      final factor = (distance / radius)
          .clamp(0.0, 1.0)
          .toDouble();

      final strength = .42 +
          math.sin(factor * math.pi * .8) * .58;

      pointPaint.color = meshColor.withValues(
        alpha: (dark ? .27 : .20) * strength,
      );

      haloPaint.color = meshColor.withValues(
        alpha: (dark ? .055 : .035) * strength,
      );

      canvas.drawCircle(
        point,
        2.6,
        haloPaint,
      );

      canvas.drawCircle(
        point,
        dark ? 1.05 : .95,
        pointPaint,
      );
    }
  }

  void _paintEdgeFade(
    Canvas canvas,
    Size size,
  ) {
    final bounds = Offset.zero & size;

    final fadeColor = palette.canvas;

    final vertical = Paint()
      ..shader = LinearGradient(
        begin: Alignment.topCenter,
        end: Alignment.bottomCenter,
        colors: [
          fadeColor.withValues(alpha: .68),
          fadeColor.withValues(alpha: 0),
          fadeColor.withValues(alpha: 0),
          fadeColor.withValues(alpha: .72),
        ],
        stops: const [
          0,
          .17,
          .81,
          1,
        ],
      ).createShader(bounds);

    canvas.drawRect(bounds, vertical);

    final horizontal = Paint()
      ..shader = LinearGradient(
        colors: [
          fadeColor.withValues(alpha: .45),
          fadeColor.withValues(alpha: 0),
          fadeColor.withValues(alpha: 0),
          fadeColor.withValues(alpha: .45),
        ],
        stops: const [
          0,
          .12,
          .88,
          1,
        ],
      ).createShader(bounds);

    canvas.drawRect(bounds, horizontal);
  }

  @override
  bool shouldRepaint(
    covariant GraphMeshPainter oldDelegate,
  ) {
    return oldDelegate.camera.offset != camera.offset ||
        oldDelegate.camera.scale != camera.scale ||
        oldDelegate.dark != dark ||
        oldDelegate.conservative != conservative ||
        oldDelegate.reduceTransparency !=
            reduceTransparency ||
        oldDelegate.cache != cache;
  }
}
