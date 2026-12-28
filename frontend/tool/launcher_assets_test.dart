import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:finishline/design_system/components/brand.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/geometry.dart';
import 'package:flutter_test/flutter_test.dart';

const _generate = bool.fromEnvironment(
  'FINISHLINE_GENERATE_LAUNCHER_ASSETS',
  defaultValue: false,
);

const _palette = AppPalettes.champagneDark;

Future<Uint8List> _render(int pixels, {bool foregroundOnly = false}) async {
  final side = pixels.toDouble();

  final recorder = ui.PictureRecorder();

  final canvas = ui.Canvas(recorder);

  if (!foregroundOnly) {
    final bounds = ui.Rect.fromLTWH(0, 0, side, side);

    canvas.drawRRect(
      ui.RRect.fromRectAndRadius(bounds, ui.Radius.circular(side * 0.20)),
      ui.Paint()..color = _palette.canvas,
    );
  }

  final markSide = side * (foregroundOnly ? 0.52 : 0.64);

  final offset = (side - markSide) / 2;

  canvas.save();

  canvas.translate(offset, offset);

  canvas.scale(markSide / AppSize.iconLarge);

  BrandMarkPainter(
    color: _palette.focus,
  ).paint(canvas, const ui.Size.square(AppSize.iconLarge));

  canvas.restore();

  final picture = recorder.endRecording();

  try {
    final image = await picture.toImage(pixels, pixels);

    try {
      final data = await image.toByteData(format: ui.ImageByteFormat.png);

      if (data == null) {
        throw StateError('PNG encoding failed.');
      }

      return Uint8List.fromList(
        data.buffer.asUint8List(data.offsetInBytes, data.lengthInBytes),
      );
    } finally {
      image.dispose();
    }
  } finally {
    picture.dispose();
  }
}

Future<void> _write(String path, List<int> bytes) async {
  final file = File(path);

  await file.parent.create(recursive: true);

  await file.writeAsBytes(bytes, flush: true);
}

Future<void> _windowsIcon() async {
  const sizes = [16, 24, 32, 48, 64, 128, 256];

  final images = <Uint8List>[];

  for (final size in sizes) {
    images.add(await _render(size));
  }

  const headerSize = 6;
  const entrySize = 16;

  final directorySize = headerSize + sizes.length * entrySize;

  final header = ByteData(directorySize);

  header.setUint16(0, 0, Endian.little);
  header.setUint16(2, 1, Endian.little);

  header.setUint16(4, sizes.length, Endian.little);

  var imageOffset = directorySize;

  for (var index = 0; index < sizes.length; index++) {
    final entry = headerSize + index * entrySize;

    final size = sizes[index];

    final encodedSize = size == 256 ? 0 : size;

    header.setUint8(entry, encodedSize);
    header.setUint8(entry + 1, encodedSize);

    header.setUint8(entry + 2, 0);
    header.setUint8(entry + 3, 0);

    header.setUint16(entry + 4, 1, Endian.little);

    header.setUint16(entry + 6, 32, Endian.little);

    header.setUint32(entry + 8, images[index].length, Endian.little);

    header.setUint32(entry + 12, imageOffset, Endian.little);

    imageOffset += images[index].length;
  }

  final bytes = BytesBuilder()..add(header.buffer.asUint8List());

  for (final image in images) {
    bytes.add(image);
  }

  await _write('windows/runner/resources/app_icon.ico', bytes.takeBytes());
}

Future<void> _androidIcons() async {
  const densities = {
    'mdpi': 48,
    'hdpi': 72,
    'xhdpi': 96,
    'xxhdpi': 144,
    'xxxhdpi': 192,
  };

  for (final density in densities.entries) {
    await _write(
      'android/app/src/main/res/'
      'mipmap-${density.key}/ic_launcher.png',
      await _render(density.value),
    );
  }

  await _write(
    'android/app/src/main/res/drawable-xxxhdpi/'
    'finishline_launcher_foreground.png',
    await _render(432, foregroundOnly: true),
  );
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('Generate FINISHLINE launcher artwork', () async {
    if (!File('pubspec.yaml').existsSync() ||
        !Directory('android/app').existsSync() ||
        !Directory('windows/runner').existsSync()) {
      throw StateError('Run from the FINISHLINE frontend directory.');
    }

    await _windowsIcon();

    await _androidIcons();

    expect(
      File('windows/runner/resources/app_icon.ico').lengthSync(),
      greaterThan(100),
    );

    expect(
      File(
        'android/app/src/main/res/'
        'drawable-xxxhdpi/'
        'finishline_launcher_foreground.png',
      ).existsSync(),
      isTrue,
    );
  }, skip: !_generate);
}
