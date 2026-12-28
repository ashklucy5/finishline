import 'package:flutter/material.dart';

import '../tokens/colors.dart';
import '../tokens/geometry.dart';
import '../tokens/typography.dart';

class AppBrand extends StatelessWidget {
  const AppBrand({super.key});

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);

    return Semantics(
      label: 'FINISHLINE',
      child: ExcludeSemantics(
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            CustomPaint(
              size: const Size.square(AppSize.iconLarge),
              painter: BrandMarkPainter(color: colors.focus),
            ),

            const SizedBox(width: AppSpace.xs),

            Flexible(
              child: Text(
                'FINISHLINE',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.labelLarge?.copyWith(
                  letterSpacing: AppTypography.brandTracking,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Shared FINISHLINE mark.
///
/// Used by the live application and launcher-asset tooling
/// so the two cannot develop different flag designs.
class BrandMarkPainter extends CustomPainter {
  const BrandMarkPainter({required this.color});

  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final width = size.width;
    final height = size.height;

    final flag = Path()
      ..moveTo(width * 0.28, height * 0.16)
      ..cubicTo(
        width * 0.54,
        height * 0.03,
        width * 0.65,
        height * 0.37,
        width * 0.91,
        height * 0.22,
      )
      ..lineTo(width * 0.79, height * 0.57)
      ..cubicTo(
        width * 0.53,
        height * 0.70,
        width * 0.40,
        height * 0.36,
        width * 0.15,
        height * 0.51,
      )
      ..close();

    canvas.drawPath(
      flag,
      Paint()
        ..color = color
        ..style = PaintingStyle.fill,
    );

    canvas.drawLine(
      Offset(width * 0.30, height * 0.15),
      Offset(width * 0.07, height * 0.88),
      Paint()
        ..color = color
        ..strokeWidth = AppStroke.focus
        ..strokeCap = StrokeCap.round,
    );
  }

  @override
  bool shouldRepaint(covariant BrandMarkPainter oldDelegate) {
    return color != oldDelegate.color;
  }
}
