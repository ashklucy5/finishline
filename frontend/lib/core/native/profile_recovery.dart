import 'dart:convert';
import 'dart:ffi';
import 'dart:io';
import 'dart:isolate';
import 'dart:math';

import 'package:ffi/ffi.dart';
import 'package:file_selector/file_selector.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:path/path.dart' as p;

import 'desktop_data_directory.dart';
import 'native_protocol.dart';

typedef _ManageProfileNative = Int32 Function(Pointer<Uint8>, UintPtr);

typedef _ManageProfileDart = int Function(Pointer<Uint8>, int);

final class ProfileCatalog {
  const ProfileCatalog({required this.active, required this.profiles});

  final String active;

  final List<String> profiles;

  factory ProfileCatalog.fromJson(Object? raw) {
    if (raw is! Map) {
      throw const FormatException('Invalid profile catalogue.');
    }

    final active = raw['active'];
    final values = raw['profiles'];

    if (active is! String || values is! List) {
      throw const FormatException('Invalid profile catalogue.');
    }

    if (!validProfileId(active)) {
      throw const FormatException('The active profile identifier is invalid.');
    }

    final profiles = <String>{};

    for (final value in values) {
      if (value is! String || !validProfileId(value)) {
        throw const FormatException(
          'The profile catalogue contains an invalid identifier.',
        );
      }

      profiles.add(value);
    }

    return ProfileCatalog(
      active: active,
      profiles: List.unmodifiable(profiles),
    );
  }

  static bool validProfileId(String id) {
    return id == 'default' || RegExp(r'^[0-9a-f]{32}$').hasMatch(id);
  }
}

final class PortableCredential {
  const PortableCredential._();

  static const _generatedPasswordBytes = 32;

  /// This is an independently generated backup password, not the
  /// database master key or an existing recovery key.
  static String generatePassword() {
    final random = Random.secure();

    final bytes = Uint8List.fromList(
      List.generate(_generatedPasswordBytes, (_) => random.nextInt(256)),
    );

    try {
      return base64UrlEncode(bytes);
    } finally {
      bytes.fillRange(0, bytes.length, 0);
    }
  }

  static Uint8List encode(String value, {required int kind}) {
    final bytes = utf8.encode(value);

    final valid = switch (kind) {
      1 => bytes.length >= 12 && bytes.length <= 1024,
      2 => bytes.isNotEmpty && bytes.length <= 1024,
      _ => false,
    };

    if (!valid) {
      bytes.fillRange(0, bytes.length, 0);

      throw const FormatException(
        'Enter a valid recovery credential. '
        'Backup passwords require at least 12 UTF-8 bytes.',
      );
    }

    return bytes;
  }
}

abstract final class ProfileRecovery {
  static const _channel = MethodChannel('com.finishline.app/recovery');

  static const _windowsProfilesDirectory = 'finishline-profiles';

  static const _archiveTypes = XTypeGroup(
    label: 'FINISHLINE backup',
    extensions: ['flbackup'],
  );

  static const _copyBufferSize = 64 * 1024;

  static const _maxArchiveBytes = 1 << 40;

  static bool get supported => Platform.isWindows || Platform.isAndroid;

  static String get _windowsRoot => DesktopDataDirectory.resolve(
    override: const String.fromEnvironment('FINISHLINE_DATA_DIR'),
    localAppData: Platform.environment['LOCALAPPDATA'],
  );

  static Future<ProfileCatalog> listProfiles() async {
    if (Platform.isAndroid) {
      final result = await _channel.invokeMethod<Object?>('profiles.list');

      return ProfileCatalog.fromJson(result);
    }

    if (!Platform.isWindows) {
      throw const NativeFailure(
        'unsupported_platform',
        'Profile management is unavailable on this platform.',
      );
    }

    final root = Directory(_windowsRoot);

    final profilesDirectory = Directory(
      p.join(root.path, _windowsProfilesDirectory),
    );

    final profiles = <String>[];

    if (await _profileExists(root.path)) {
      profiles.add('default');
    }

    if (await profilesDirectory.exists()) {
      await for (final entry in profilesDirectory.list(followLinks: false)) {
        final name = p.basename(entry.path);

        if (entry is Directory &&
            name != 'default' &&
            ProfileCatalog.validProfileId(name) &&
            await _profileExists(entry.path)) {
          profiles.add(name);
        }
      }
    }

    final marker = File(p.join(profilesDirectory.path, 'active-profile'));

    var active = 'default';

    if (await marker.exists()) {
      if (await marker.length() > 64) {
        throw const FormatException('Invalid active profile marker.');
      }

      active = await marker.readAsString();
    }

    profiles.sort();

    return ProfileCatalog.fromJson({'active': active, 'profiles': profiles});
  }

  static Future<bool> _profileExists(String directory) async {
    final database = File(p.join(directory, 'finishline.db'));

    final metadata = File(p.join(directory, 'vault', 'vault.metadata.json'));

    return await database.exists() && await metadata.exists();
  }

  static Future<XFile?> selectArchive() {
    if (Platform.isWindows) {
      return openFile(acceptedTypeGroups: const [_archiveTypes]);
    }

    return openFile();
  }

  static Future<bool> saveArchive(String sourcePath) async {
    if (Platform.isAndroid) {
      final saved = await _channel.invokeMethod<bool>('archive.save', {
        'path': sourcePath,
      });

      return saved == true;
    }

    if (!Platform.isWindows) {
      throw const NativeFailure(
        'unsupported_platform',
        'Portable export is unavailable.',
      );
    }

    final location = await getSaveLocation(
      suggestedName: 'FINISHLINE.flbackup',
      acceptedTypeGroups: const [_archiveTypes],
    );

    if (location == null) {
      return false;
    }

    final source = File(sourcePath);
    final destination = File(location.path);

    // Never replace an existing archive or arbitrary user file.
    if (await destination.exists()) {
      throw const NativeFailure(
        'destination_exists',
        'Choose a new backup filename. '
            'Existing files will not be overwritten.',
      );
    }

    await destination.create(exclusive: true);

    var completed = false;

    try {
      final output = destination.openWrite();

      try {
        await output.addStream(source.openRead());
        await output.flush();
      } finally {
        await output.close();
      }

      await _verifyCopy(source, destination);

      completed = true;

      return true;
    } finally {
      if (!completed) {
        try {
          await destination.delete();
        } on FileSystemException {
          // Report the original export failure.
        }
      }
    }
  }

  static Future<void> _verifyCopy(File source, File destination) async {
    if (await source.length() != await destination.length()) {
      throw const FormatException('The exported archive is incomplete.');
    }

    final original = await source.open();

    try {
      final exported = await destination.open();

      try {
        while (true) {
          final left = await original.read(_copyBufferSize);

          final right = await exported.read(_copyBufferSize);

          if (!listEquals(left, right)) {
            throw const FormatException(
              'Exported archive verification failed.',
            );
          }

          if (left.isEmpty) {
            break;
          }
        }
      } finally {
        await exported.close();
      }
    } finally {
      await original.close();
    }
  }

  static Future<void> restore({
    required XFile archive,
    required int credentialKind,
    required Uint8List credential,
  }) async {
    final size = await archive.length();

    if (size <= 0 || size > _maxArchiveBytes) {
      throw const FormatException(
        'The selected archive has an unsupported size.',
      );
    }

    if (Platform.isWindows) {
      await _changeWindowsProfile({
        'operation': 'restore',
        'root': _windowsRoot,
        'archive': archive.path,
        'credential_kind': credentialKind,
        'credential': base64Encode(credential),
        'confirmed': true,
      });

      return;
    }

    if (!Platform.isAndroid) {
      throw const NativeFailure(
        'unsupported_platform',
        'Portable recovery is unavailable.',
      );
    }

    final cache = await _channel.invokeMethod<String>('archive.cache');

    if (cache == null || cache.isEmpty) {
      throw const NativeFailure(
        'recovery_unavailable',
        'The private recovery workspace is unavailable.',
      );
    }

    final staging = await Directory(cache).createTemp('finishline-recovery-');

    try {
      final incoming = File(p.join(staging.path, 'incoming.flbackup'));

      final output = incoming.openWrite();

      var transferred = 0;

      try {
        await for (final chunk in archive.openRead()) {
          transferred += chunk.length;

          if (transferred > _maxArchiveBytes) {
            throw const FormatException(
              'The selected archive exceeds the allowed size.',
            );
          }

          output.add(chunk);
          await output.flush();
        }
      } finally {
        await output.close();
      }

      final restored = await _channel.invokeMethod<bool>('profiles.restore', {
        'archive': incoming.path,
        'credential_kind': credentialKind,
        'credential': credential,
        'confirmed': true,
      });

      if (restored != true) {
        throw const NativeFailure(
          'restore_failed',
          'The selected backup could not be restored.',
        );
      }
    } finally {
      try {
        await staging.delete(recursive: true);
      } on FileSystemException {
        // The staged file is an encrypted archive.
        // Never remove an active profile here.
      }
    }
  }

  static Future<void> activate(String profileId) async {
    if (!ProfileCatalog.validProfileId(profileId)) {
      throw const FormatException('Invalid profile identifier.');
    }

    if (Platform.isWindows) {
      await _changeWindowsProfile({
        'operation': 'activate',
        'root': _windowsRoot,
        'profile_id': profileId,
        'confirmed': true,
      });

      return;
    }

    if (Platform.isAndroid) {
      final activated = await _channel.invokeMethod<bool>('profiles.activate', {
        'profile_id': profileId,
        'confirmed': true,
      });

      if (activated != true) {
        throw const NativeFailure(
          'activation_failed',
          'The selected profile could not be opened.',
        );
      }

      return;
    }

    throw const NativeFailure(
      'unsupported_platform',
      'Profile activation is unavailable.',
    );
  }

  static Future<void> _changeWindowsProfile(
    Map<String, Object?> command,
  ) async {
    final library = p.join(
      p.dirname(Platform.resolvedExecutable),
      'finishline.dll',
    );

    final bytes = utf8.encode(jsonEncode(command));

    try {
      await Isolate.run(() => _manageWindowsProfile(library, bytes));
    } finally {
      bytes.fillRange(0, bytes.length, 0);
    }
  }
}

void _manageWindowsProfile(String libraryPath, Uint8List bytes) {
  final library = DynamicLibrary.open(libraryPath);

  final manage = library
      .lookupFunction<_ManageProfileNative, _ManageProfileDart>(
        'FLManageWindowsProfile',
      );

  try {
    using((arena) {
      final input = arena<Uint8>(bytes.length);

      input.asTypedList(bytes.length).setAll(0, bytes);

      try {
        final status = manage(input, bytes.length);

        if (status != 0) {
          throw NativeFailure('profile_change_failed', switch (status) {
            -1 => 'The recovery input is invalid.',
            -2 => 'The local profile is currently in use.',
            -3 => 'Recovery or profile verification failed.',
            -4 => 'Profile activation could not be saved.',
            _ => 'The profile operation failed.',
          }, status: status);
        }
      } finally {
        input.asTypedList(bytes.length).fillRange(0, bytes.length, 0);
      }
    });
  } finally {
    bytes.fillRange(0, bytes.length, 0);
  }
}
