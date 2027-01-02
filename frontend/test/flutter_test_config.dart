import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'package:finishline/design_system/tokens/typography.dart';
import 'package:flutter/foundation.dart' show listEquals;
import 'package:flutter/services.dart' show FontLoader, rootBundle;
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;

const _review = String.fromEnvironment('FINISHLINE_GOLDEN_REVIEW');

Future<void> testExecutable(FutureOr<void> Function() testMain) async {
  final original = goldenFileComparator;
  if (original is LocalFileComparator) {
    final base = original.basedir;
    final section = p.basename(p.normalize(base.toFilePath()));

    if (section == 'planning') {
      setUpAll(() async {
        TestWidgetsFlutterBinding.ensureInitialized();
        final inter = FontLoader(AppTypography.family)
          ..addFont(rootBundle.load('assets/fonts/inter/Inter-Regular.ttf'))
          ..addFont(rootBundle.load('assets/fonts/inter/Inter-Bold.ttf'));
        await inter.load();
        final icons = FontLoader('MaterialIcons')
          ..addFont(rootBundle.load('fonts/MaterialIcons-Regular.otf'));
        await icons.load();
      });
    }

    if (section == 'search' || _review.isNotEmpty) {
      goldenFileComparator = FinishlineGoldenComparator(
        base.resolve('finishline_golden_suite.dart'),
        section: section,
        reviewDirectory: _review,
      );
    }
  }
  await testMain();
}

class FinishlineGoldenComparator extends LocalFileComparator {
  FinishlineGoldenComparator(
    super.testFile, {
    required this.section,
    required this.reviewDirectory,
  });

  final String section;
  final String reviewDirectory;

  static String _segment(String name) {
    if (!RegExp(r'^[a-zA-Z0-9_-][a-zA-Z0-9_.-]*$').hasMatch(name) ||
        name.endsWith('.')) {
      throw StateError('Invalid golden path component: $name');
    }
    return name;
  }

  List<String> _parts(Uri golden) {
    final parts = golden.pathSegments;
    final tail = parts.skip(parts.lastIndexOf('goldens') + 1);
    if (tail.isEmpty || !tail.last.endsWith('.png')) {
      throw StateError('Expected a PNG golden filename.');
    }
    return tail.map(_segment).toList();
  }

  Future<void> saveCandidate(Uint8List bytes, Uri golden) async {
    if (reviewDirectory.isEmpty) return;

    final path = p.normalize(reviewDirectory);
    if (!p.isAbsolute(path)) {
      throw StateError('Use an absolute golden review directory.');
    }

    final temp = await Directory.systemTemp.resolveSymbolicLinks();
    final root = await Directory(path).resolveSymbolicLinks();
    if (!p.isWithin(temp, root)) {
      throw StateError('Review directory must be below system temp.');
    }

    final parts = _parts(golden);
    var parent = root;
    for (final part in [
      if (!p.equals(p.basename(root), 'candidates')) 'candidates',
      _segment(section),
      ...parts.take(parts.length - 1),
    ]) {
      final child = Directory(p.join(parent, part));
      await child.create();
      parent = await child.resolveSymbolicLinks();
      if (!p.isWithin(root, parent)) {
        throw StateError('Candidate directory escaped the review root.');
      }
    }

    final file = File(p.join(parent, parts.last));
    final type = await FileSystemEntity.type(file.path, followLinks: false);
    if (type == FileSystemEntityType.file &&
        listEquals(await file.readAsBytes(), bytes)) {
      return;
    }
    if (type != FileSystemEntityType.notFound) {
      throw StateError('Golden candidate collision: ${file.path}');
    }
    await file.create(exclusive: true);
    await file.writeAsBytes(bytes, flush: true);
  }

  @override
  Future<bool> compare(Uint8List imageBytes, Uri golden) async {
    await saveCandidate(imageBytes, golden);
    return super.compare(imageBytes, golden);
  }

  @override
  File getFailureFile(String failure, Uri golden, Uri basedir) {
    final key = section == 'search'
        ? Uri(path: _parts(golden).join('__'))
        : golden;
    return super.getFailureFile(failure, key, basedir);
  }

  @override
  Future<void> update(Uri golden, Uint8List imageBytes) async {
    if (reviewDirectory.isNotEmpty) {
      throw StateError('Golden updates are disabled during review.');
    }
    await super.update(golden, imageBytes);
  }
}
