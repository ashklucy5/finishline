import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';

import '../flutter_test_config.dart' as shared;

Future<void> testExecutable(
  FutureOr<void> Function() testMain,
) async {
  TestWidgetsFlutterBinding.ensureInitialized();

  await initializeDateFormatting();

  await shared.testExecutable(testMain);
}
