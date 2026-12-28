import 'dart:convert';

import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/workspace_api.dart';
import '../workspace/domain/workspace_record.dart';

final managementRepositoryProvider = Provider<ManagementRepository>(
  (ref) => ManagementRepository(ref.watch(workspaceApiProvider)),
);

class ManagementRepository {
  const ManagementRepository(this.api);

  final WorkspaceApi api;

  bool supports(String action) => api.supports(action);

  Future<JsonObject> request(
    String action, [
    JsonObject params = const {},
  ]) async {
    return jsonObject(await api.call(action, params));
  }

  Future<JsonObject> status() {
    return request('settings.status');
  }

  Future<JsonObject> checkBackup() {
    return request('settings.backup.check', {'confirmed': true});
  }

  Future<JsonObject> providers() {
    return request('settings.provider.list');
  }

  Future<JsonObject> saveCredential(String provider, String apiKey) async {
    final bytes = utf8.encode(apiKey.trim());

    if (bytes.isEmpty || bytes.length > 4096) {
      throw const FormatException('Invalid API key length.');
    }

    try {
      return await request('settings.provider.save', {
        'provider': provider,
        'api_key': base64Encode(bytes),
        'confirmed': true,
      });
    } finally {
      bytes.fillRange(0, bytes.length, 0);
    }
  }

  Future<JsonObject> deleteCredential(String provider) {
    return request('settings.provider.delete', {
      'provider': provider,
      'confirmed': true,
    });
  }

  Future<JsonObject> verifyCredential(String provider) {
    return request('settings.provider.verify', {
      'provider': provider,
      'confirmed': true,
    });
  }

  Future<JsonObject> setProviderOrder(List<String> order) {
    return request('settings.provider.order', {
      'order': order,
      'confirmed': true,
    });
  }

  Future<JsonObject> objectives({required int offset}) {
    return request('objective.list', {'limit': 20, 'offset': offset});
  }

  Future<JsonObject> objective(String id) {
    return request('objective.get', {'id': id});
  }

  Future<JsonObject> createObjective(JsonObject input) {
    return request('objective.create', input);
  }

  Future<JsonObject> evaluate(JsonObject review, List<JsonObject> grants) {
    return request('objective.evaluate', {
      'id': review['id'],
      'revision': review['revision'],
      'request_digest': review['request_digest'],
      'grants': grants,
      'confirmed': true,
    });
  }

  Future<JsonObject> approve(JsonObject review, String route) {
    return request('objective.approve', {
      'id': review['id'],
      'revision': review['revision'],
      'digest': review['proposal_digest'],
      'route': route,
      'confirmed': true,
    });
  }

  Future<JsonObject> reject(JsonObject review, String reason) {
    return request('objective.reject', {
      'id': review['id'],
      'revision': review['revision'],
      'reason': reason,
      'confirmed': true,
    });
  }
}

String providerName(String name) => switch (name) {
  'groq' => 'Groq',
  'openrouter' => 'OpenRouter',
  'deepseek' => 'DeepSeek',
  'huggingface' => 'Hugging Face',
  _ => name,
};

List<JsonObject> managementRecords(Object? value) {
  if (value is! List) {
    throw const FormatException('Invalid management records.');
  }

  return value.map(jsonObject).toList(growable: false);
}
