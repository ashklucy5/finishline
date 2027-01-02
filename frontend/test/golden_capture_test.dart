import 'dart:io';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;

import 'flutter_test_config.dart' show FinishlineGoldenComparator;

void main() {
  late Directory root;
  final key = Uri.parse('goldens/phase19/example.png');
  final bytes = Uint8List.fromList([1, 2, 3]);

  FinishlineGoldenComparator comparator(String path) {
    return FinishlineGoldenComparator(
      root.uri.resolve('example_test.dart'),
      section: 'search',
      reviewDirectory: path,
    );
  }

  File candidate() => File(p.join(
    root.path, 'candidates', 'search', 'phase19', 'example.png',
  ));

  setUp(() async {
    root = await Directory.systemTemp.createTemp('finishline review ');
    addTearDown(() async {
      await root.delete(recursive: true);
    });
  });

  test('review root and candidates folder share one destination', () async {
    final path = root.path.replaceAll(Platform.pathSeparator, '/');
    await comparator(path).saveCandidate(bytes, key);
    expect(await candidate().readAsBytes(), orderedEquals(bytes));

    final folder = p.join(root.path, 'candidates');
    await comparator(folder).saveCandidate(bytes, key);
    expect(await Directory(p.join(folder, 'candidates')).exists(), isFalse);
  });

  test('conflicting captures preserve the first image', () async {
    final review = comparator(root.path);
    await review.saveCandidate(bytes, key);
    await expectLater(
      review.saveCandidate(Uint8List(1), key),
      throwsStateError,
    );
    expect(await candidate().readAsBytes(), orderedEquals(bytes));
  });

  test('rejects relative paths and the temp root itself', () async {
    for (final path in ['relative', Directory.systemTemp.path]) {
      await expectLater(
        comparator(path).saveCandidate(bytes, key),
        throwsStateError,
      );
    }
  });

  test('rejects an encoded separator in the filename', () async {
    await expectLater(
      comparator(root.path).saveCandidate(
        bytes,
        Uri.parse('goldens/a%2Fb.png'),
      ),
      throwsStateError,
    );
  });

  test('review cannot update a baseline', () async {
    await expectLater(
      comparator(root.path).update(key, bytes),
      throwsStateError,
    );
    expect(await File.fromUri(root.uri.resolveUri(key)).exists(), isFalse);
  });

  test('search suites keep independent failure images', () {
    final review = comparator('');
    File failure(Uri uri) =>
        review.getFailureFile('testImage', uri, root.uri);
    final other = Uri.parse('goldens/phase19_glass/example.png');
    expect(failure(key).path, isNot(failure(other).path));
  });
}
