abstract final class FollowupGrant {
  static const providers = <String, String>{
    'openrouter': 'OpenRouter',
    'huggingface': 'Hugging Face',
    'deepseek': 'DeepSeek',
  };

  static const validity = Duration(minutes: 5);

  static Map<String, Object?> create({
    required String provider,
    required String model,
    required String remainingRequests,
    required bool confirmed,
    required DateTime checkedAt,
  }) {
    final normalizedModel = model.trim();
    final remaining = int.tryParse(remainingRequests.trim());

    if (!confirmed ||
        !providers.containsKey(provider) ||
        normalizedModel.isEmpty ||
        normalizedModel.length > 200 ||
        remaining == null ||
        remaining < 1) {
      throw const FormatException('Provide a valid confirmed free allocation.');
    }

    if (provider == 'openrouter' && !normalizedModel.endsWith(':free')) {
      throw const FormatException(
        'Select an OpenRouter model ending in :free.',
      );
    }

    final checked = checkedAt.toUtc();

    return {
      'provider': provider,
      'model': normalizedModel,
      'verified_free': true,
      'checked_at': checked.toIso8601String(),
      'valid_until': checked.add(validity).toIso8601String(),
      'remaining_requests': remaining,
    };
  }
}
