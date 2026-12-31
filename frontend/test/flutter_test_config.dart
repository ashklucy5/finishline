import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'package:finishline/design_system/tokens/typography.dart';

import 'package:flutter/services.dart' show FontLoader, rootBundle;
import 'package:flutter_test/flutter_test.dart';

const _reviewDirectory = String.fromEnvironment(
  'FINISHLINE_GOLDEN_REVIEW',
);

Future<void> testExecutable(
  FutureOr<void> Function() testMain,
) async {
  final comparator = goldenFileComparator;

  if (comparator is LocalFileComparator) {
    final directory = comparator.basedir;

    final segments = directory.pathSegments
        .where((segment) => segment.isNotEmpty)
        .toList();

    final section = segments.isEmpty
        ? 'unknown'
        : segments.last;

    if (section == 'planning') {
      setUpAll(() async {
        TestWidgetsFlutterBinding.ensureInitialized();

        final inter = FontLoader(AppTypography.family)
          ..addFont(
            rootBundle.load(
              'assets/fonts/inter/Inter-Regular.ttf',
            ),
          )
          ..addFont(
            rootBundle.load(
              'assets/fonts/inter/Inter-Bold.ttf',
            ),
          );

        await inter.load();

        final icons = FontLoader('MaterialIcons')
          ..addFont(
            rootBundle.load(
              'fonts/MaterialIcons-Regular.otf',
            ),
          );

        await icons.load();
      });
    }

    if (section == 'search' ||
        _reviewDirectory.isNotEmpty) {
      goldenFileComparator = FinishlineGoldenComparator(
        directory.resolve(
          'finishline_golden_suite.dart',
        ),
        section: section,
        reviewDirectory: _reviewDirectory,
      );
    }
  }

  await testMain();
}

class FinishlineGoldenComparator
    extends LocalFileComparator {
  FinishlineGoldenComparator(
    super.testFile, {
    required this.section,
    required this.reviewDirectory,
  });

  final String section;

  final String reviewDirectory;

  static final RegExp _unsafeCharacters = RegExp(
    r'[^a-zA-Z0-9_.-]',
  );

  String _safe(String value) {
    final result = value.replaceAll(
      _unsafeCharacters,
      '_',
    );

    if (result.isEmpty ||
        result == '.' ||
        result == '..') {
      throw StateError(
        'Invalid golden review path component.',
      );
    }

    return result;
  }

  List<String> _relativeSegments(Uri golden) {
    final segments = golden.pathSegments
        .where((part) => part.isNotEmpty)
        .toList();

    final index = segments.lastIndexOf('goldens');

    final relative = index >= 0
        ? segments.skip(index + 1).toList()
        : segments;

    if (relative.isEmpty) {
      throw StateError(
        'Golden filename is missing.',
      );
    }

    return relative.map(_safe).toList();
  }

  Future<void> _saveCandidate(
    Uint8List bytes,
    Uri golden,
  ) async {
    if (reviewDirectory.isEmpty) {
      return;
    }

    final reviewRoot = Directory(
      reviewDirectory,
    ).absolute;

    final tempRoot = Directory.systemTemp.absolute;

    final separator = Platform.pathSeparator;

    String normalized(String value) {
      return Platform.isWindows
          ? value.toLowerCase()
          : value;
    }

    final allowedPrefix = normalized(
      '${tempRoot.path}$separator',
    );

    final destinationRoot = normalized(
      '${reviewRoot.path}$separator',
    );

    if (!destinationRoot.startsWith(allowedPrefix)) {
      throw StateError(
        'Golden review output must be inside the '
        'system temporary directory.',
      );
    }

    final relative = _relativeSegments(golden);

    final filename = [
      reviewRoot.path,
      'candidates',
      _safe(section),
      ...relative,
    ].join(separator);

    final destination = File(filename);

    await destination.parent.create(
      recursive: true,
    );

    if (await destination.exists()) {
      final existing = await destination.readAsBytes();

      if (!_sameBytes(existing, bytes)) {
        throw StateError(
          'Golden candidate filename collision: '
          '$filename',
        );
      }

      return;
    }

    await destination.create(exclusive: true);

    await destination.writeAsBytes(
      bytes,
      flush: true,
    );
  }

  bool _sameBytes(
    Uint8List first,
    Uint8List second,
  ) {
    if (first.length != second.length) {
      return false;
    }

    for (var index = 0; index < first.length; index++) {
      if (first[index] != second[index]) {
        return false;
      }
    }

    return true;
  }

  @override
  Future<bool> compare(
    Uint8List imageBytes,
    Uri golden,
  ) async {
    await _saveCandidate(
      imageBytes,
      golden,
    );

    return super.compare(
      imageBytes,
      golden,
    );
  }

  @override
  File getFailureFile(
    String failure,
    Uri golden,
    Uri basedir,
  ) {
    if (section != 'search') {
      return super.getFailureFile(
        failure,
        golden,
        basedir,
      );
    }

    final segments = _relativeSegments(golden);

    final uniqueName = segments.join('__');

    return super.getFailureFile(
      failure,
      Uri(
        path: uniqueName,
      ),
      basedir,
    );
  }

  @override
  Future<void> update(
    Uri golden,
    Uint8List imageBytes,
  ) {
    if (reviewDirectory.isNotEmpty) {
      throw StateError(
        'Approved golden updates are disabled '
        'during Phase 22G review.',
      );
    }

    return super.update(
      golden,
      imageBytes,
    );
  }
}
