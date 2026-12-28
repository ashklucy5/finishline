import 'workspace_record.dart';

void validateTaskForm(JsonObject input) {
  final minimum = input['estimate.minimum_minutes'] as int?;
  final likely = input['estimate.likely_minutes'] as int?;
  final maximum = input['estimate.maximum_minutes'] as int?;

  if ([minimum, likely, maximum].any((value) => value != null && value < 0)) {
    throw const FormatException('Effort cannot be negative.');
  }

  if (minimum != null || maximum != null) {
    if (minimum == null || likely == null || maximum == null) {
      throw const FormatException(
        'Provide all three effort estimates, '
        'or only the likely effort.',
      );
    }

    if (minimum > likely || likely > maximum) {
      throw const FormatException(
        'Effort must be ordered: minimum ≤ likely ≤ maximum.',
      );
    }
  }

  final kind = input['deadline.kind'] as String?;
  final date = input['deadline.due_date'] as String?;
  final instant = input['deadline.due_at'] as String?;
  final boundary = input['deadline.flexible_until'] as String?;

  if (date != null && instant != null) {
    throw const FormatException(
      'Choose either a date-only deadline or a specific time.',
    );
  }

  if (date == null && instant == null) {
    if (kind != null || boundary != null) {
      throw const FormatException(
        'Set a due date or clear the deadline fields.',
      );
    }

    return;
  }

  if (kind == 'hard' && boundary != null) {
    throw const FormatException(
      'A hard deadline cannot have a flexible adjustment boundary.',
    );
  }

  if (boundary != null) {
    final target = DateTime.parse(instant ?? '${date}T00:00:00Z');

    if (DateTime.parse(boundary).isBefore(target)) {
      throw const FormatException(
        'Flexible until cannot be earlier than the due date.',
      );
    }
  }

  input['deadline.kind'] = kind ?? 'flexible';
}
