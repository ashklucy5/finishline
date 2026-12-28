import 'geometry.dart';

abstract final class GraphMetrics {
  static const double columnSpacing = 152;
  static const double rowSpacing = 132;

  // Detail-first camera; Fit graph remains a separate overview.
  static const double initialDetailZoom = 1.00;
  static const double readableZoom = 1.10;
  static const double labelBelowNode = AppSpace.xs;
  static const double labelHitHeight = AppSpace.section;
  static const double compactWorkspaceHeight = 340;
  static const double indicatorHeight = 3;
  static const double pathDotRadius = 3;
  static const double selectedLabelPadding = AppSpace.xxs;
  static const double gridSpacing = AppSpace.xxl;
  static const double gridDotRadius = AppStroke.hairline;
  static const double gridOpacity = 0.12;

  static const double canvasPadding = AppSpace.section;
  static const double labelWidth = 132;

  static const double minimumCanvasHeight = 280;

  static const double minimumZoom = 0.00001;
  static const double maximumZoom = 3.5;
  static const double preferredZoom = 1.0;

  static const double detailZoom = 0.65;
  static const double iconZoom = 0.35;
  static const double zoomStep = 1.2;
  static const double wheelSensitivity = 0.0015;
  static const double keyboardPan = AppSpace.section;

  static const double cullPadding = 96;
  static const double hitRadius = AppSize.minimumTouchTarget / 2;

  static const double haloRadius = AppSize.graphSelectedNode / 2 + AppSpace.lg;

  static const double arrowLength = AppSpace.xs;
  static const double arrowWidth = AppSpace.xxs;
  static const double edgeGlowWidth = AppStroke.focus * 3;
  static const double edgeGlowBlur = AppStroke.focus * 2;

  static const double dimmedPathOpacity = 0.28;
  static const double normalPathOpacity = 0.58;
  static const double haloPulseStrength = 0.25;

  static const double maximumSavedCoordinate = 1000000;

  static const int denseGraphThreshold = 1200;
  static const int projectPageSize = 30;

  static const double searchListHeight = 420;
}
