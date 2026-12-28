import 'package:finishline/core/configuration/time_zone_preferences.dart';
import 'package:flutter_test/flutter_test.dart';

class _MemoryTimeZoneStore implements TimeZoneStore {
  _MemoryTimeZoneStore();

  TimeZonePreferences? current;

  bool failReads = false;
  bool failWrites = false;

  final writes = <TimeZonePreferences>[];

  @override
  Future<TimeZonePreferences?> read() async {
    if (failReads) {
      throw StateError('Read failed');
    }

    return current;
  }

  @override
  Future<void> write(TimeZonePreferences preferences) async {
    if (failWrites) {
      throw StateError('Write failed');
    }

    current = preferences;
    writes.add(preferences);
  }
}

void main() {
  group('Time zone preferences', () {
    test('new preferences automatically detect the device zone', () async {
      final controller = await TimeZoneController.load(
        store: _MemoryTimeZoneStore(),
        detector: () async => 'Asia/Shanghai',
      );

      addTearDown(controller.dispose);

      expect(controller.automatic, isTrue);
      expect(controller.deviceZone, 'Asia/Shanghai');
      expect(controller.effectiveZone, 'Asia/Shanghai');
      expect(controller.usingFallback, isFalse);
    });

    test('automatic mode follows a changed OS time zone', () async {
      String detected = 'Asia/Shanghai';

      final controller = await TimeZoneController.load(
        store: _MemoryTimeZoneStore(),
        detector: () async => detected,
      );

      addTearDown(controller.dispose);

      expect(controller.effectiveZone, 'Asia/Shanghai');

      detected = 'Asia/Tokyo';

      await controller.refreshDeviceZone();

      expect(controller.effectiveZone, 'Asia/Tokyo');
    });

    test('manual mode survives refresh and application restart', () async {
      final store = _MemoryTimeZoneStore();

      String detected = 'Asia/Shanghai';

      final controller = await TimeZoneController.load(
        store: store,
        detector: () async => detected,
      );

      addTearDown(controller.dispose);

      await controller.setManualTimeZone('Asia/Dhaka');

      expect(controller.automatic, isFalse);
      expect(controller.effectiveZone, 'Asia/Dhaka');
      expect(controller.saveStatus, TimeZoneSaveStatus.saved);

      detected = 'Asia/Tokyo';

      await controller.refreshDeviceZone();

      expect(controller.deviceZone, 'Asia/Tokyo');
      expect(controller.effectiveZone, 'Asia/Dhaka');

      final reopened = await TimeZoneController.load(
        store: store,
        detector: () async => detected,
      );

      addTearDown(reopened.dispose);

      expect(reopened.automatic, isFalse);
      expect(reopened.effectiveZone, 'Asia/Dhaka');

      await reopened.useDeviceTimeZone();

      expect(reopened.automatic, isTrue);
      expect(reopened.effectiveZone, 'Asia/Tokyo');

      expect(reopened.preferences.manualZone, 'Asia/Dhaka');
    });

    test('unsupported device time zone uses UTC fallback', () async {
      final controller = await TimeZoneController.load(
        store: _MemoryTimeZoneStore(),
        detector: () async => 'Unsupported/Location',
      );

      addTearDown(controller.dispose);

      expect(controller.deviceZone, isNull);
      expect(controller.effectiveZone, 'UTC');
      expect(controller.usingFallback, isTrue);
    });

    test('device detection failure does not prevent startup', () async {
      final controller = await TimeZoneController.load(
        store: _MemoryTimeZoneStore(),
        detector: () async {
          throw StateError('Device detection failed');
        },
      );

      addTearDown(controller.dispose);

      expect(controller.effectiveZone, 'UTC');
      expect(controller.usingFallback, isTrue);

      await controller.setManualTimeZone('Asia/Tokyo');

      expect(controller.effectiveZone, 'Asia/Tokyo');
      expect(controller.usingFallback, isFalse);
    });

    test('preference storage failure remains recoverable', () async {
      final store = _MemoryTimeZoneStore()..failReads = true;

      final controller = await TimeZoneController.load(
        store: store,
        detector: () async => 'Asia/Shanghai',
      );

      addTearDown(controller.dispose);

      expect(controller.saveStatus, TimeZoneSaveStatus.readFailed);

      expect(controller.effectiveZone, 'Asia/Shanghai');

      store.failWrites = true;

      await controller.setManualTimeZone('Asia/Tokyo');

      expect(controller.saveStatus, TimeZoneSaveStatus.writeFailed);

      expect(controller.effectiveZone, 'Asia/Tokyo');

      store.failWrites = false;

      await controller.saveCurrent();

      expect(controller.saveStatus, TimeZoneSaveStatus.saved);

      expect(store.current?.manualZone, 'Asia/Tokyo');
    });

    test('rapid selections persist the latest preference', () async {
      final store = _MemoryTimeZoneStore();

      final controller = await TimeZoneController.load(
        store: store,
        detector: () async => 'UTC',
      );

      addTearDown(controller.dispose);

      final first = controller.setManualTimeZone('Asia/Shanghai');

      final second = controller.setManualTimeZone('Asia/Tokyo');

      await Future.wait([first, second]);

      await controller.flush();

      expect(controller.effectiveZone, 'Asia/Tokyo');

      expect(store.current?.manualZone, 'Asia/Tokyo');
    });
  });

  group('Time zone preference codec', () {
    test('round-trips valid preferences', () {
      const original = TimeZonePreferences(
        mode: TimeZoneMode.manual,
        manualZone: 'Asia/Shanghai',
      );

      final decoded = TimeZonePreferenceCodec.decode(
        TimeZonePreferenceCodec.encode(original),
      );

      expect(decoded.mode, TimeZoneMode.manual);
      expect(decoded.manualZone, 'Asia/Shanghai');
    });

    test('rejects unsupported and damaged preferences', () {
      for (final raw in [
        '{}',
        '{"version":2,"mode":"automatic"}',
        '{"version":1,"mode":"unknown"}',
        '{"version":1,"mode":"manual"}',
        '{"version":1,"mode":"manual","manual_zone":"Local"}',
        '{"version":1,"mode":"manual","manual_zone":"UTC+8"}',
      ]) {
        expect(
          () => TimeZonePreferenceCodec.decode(raw),
          throwsFormatException,
        );
      }
    });
  });
}
