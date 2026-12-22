import 'package:path/path.dart' as p;

import 'native_protocol.dart';

abstract final class DesktopDataDirectory {
  static const String directoryName = 'FINISHLINE-Desktop';

  static String resolve({
    required String override,
    required String? localAppData,
  }) {
    final explicit = override.trim();

    if (explicit.isNotEmpty) {
      return _validate(explicit);
    }

    final root = localAppData?.trim();

    if (root == null || root.isEmpty) {
      throw const NativeFailure(
        'invalid_directory',
        'The Windows user application directory '
            'could not be resolved.',
      );
    }

    final validatedRoot = _validate(root);

    return p.windows.join(validatedRoot, directoryName);
  }

  static String _validate(String directory) {
    if (!p.windows.isAbsolute(directory) || directory.contains('\u0000')) {
      throw const NativeFailure(
        'invalid_directory',
        'The Windows application directory must '
            'be an absolute path.',
      );
    }

    return p.windows.normalize(directory);
  }
}
