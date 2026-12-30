import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/workspace_api.dart';

typedef SearchRequest = Future<Object?> Function(
  String action,
  Map<String, Object?> parameters,
);

typedef SearchSupports = bool Function(String action);

abstract final class SearchLimits {
  static const int maximumCharacters = 200;

  static const int pageSize = 30;

  static const Duration debounce = Duration(
    milliseconds: 180,
  );

  static const List<String> groupOrder = [
    'task',
    'project',
    'note',
    'project_decision',
  ];
}

enum SearchProblem {
  unavailable,
  invalid,
  tooLong,
  failed,
}

@immutable
class SearchHit {
  const SearchHit({
    required this.type,
    required this.id,
    required this.title,
    required this.preview,
    required this.rank,
    this.ownerId,
  });

  final String type;

  final String id;

  final String title;

  final String preview;

  final double rank;

  final String? ownerId;

  String get identity => '$type:$id';

  bool get isTask => type == 'task';

  bool get isProject => type == 'project';

  bool get isNote => type == 'note';

  bool get isDecision => type == 'project_decision';

  factory SearchHit.fromJson(
    Map<String, Object?> json,
  ) {
    final type = json['entity_type'];

    final id = json['entity_id'];

    final title = json['title'];

    final preview = json['preview'];

    final owner = json['owner_id'];

    final rank = json['rank'];

    if (type is! String ||
        !SearchLimits.groupOrder.contains(type)) {
      throw const FormatException(
        'Invalid search entity type.',
      );
    }

    if (id is! String || id.isEmpty) {
      throw const FormatException(
        'Invalid search entity ID.',
      );
    }

    if (title is! String) {
      throw const FormatException(
        'Invalid search result title.',
      );
    }

    return SearchHit(
      type: type,
      id: id,
      title: title,
      preview: preview is String ? preview : '',
      rank: rank is num ? rank.toDouble() : 0,
      ownerId: owner is String && owner.isNotEmpty
          ? owner
          : null,
    );
  }
}

@immutable
class SearchGroup {
  const SearchGroup({
    required this.type,
    required this.items,
  });

  final String type;

  final List<SearchHit> items;
}

List<SearchGroup> groupSearchResults(
  Iterable<SearchHit> hits,
) {
  final groups = <String, List<SearchHit>>{};

  final seen = <String>{};

  for (final hit in hits) {
    if (!seen.add(hit.identity)) {
      continue;
    }

    groups.putIfAbsent(
      hit.type,
      () => <SearchHit>[],
    ).add(hit);
  }

  return List<SearchGroup>.unmodifiable([
    for (final type in SearchLimits.groupOrder)
      if (groups[type]?.isNotEmpty ?? false)
        SearchGroup(
          type: type,
          items: List<SearchHit>.unmodifiable(
            groups[type]!,
          ),
        ),
  ]);
}

SearchProblem? validateSearchQuery(
  String value,
) {
  final query = value.trim();

  if (query.isEmpty) {
    return null;
  }

  if (query.runes.length >
      SearchLimits.maximumCharacters) {
    return SearchProblem.tooLong;
  }

  final valid = RegExp(
    r'[\p{L}\p{N}]',
    unicode: true,
  );

  if (!valid.hasMatch(query)) {
    return SearchProblem.invalid;
  }

  return null;
}

class SearchRepository {
  const SearchRepository({
    required SearchRequest request,
    required SearchSupports supports,
  })  : _request = request,
        _supports = supports;

  final SearchRequest _request;

  final SearchSupports _supports;

  bool get available => _supports('search.query');

  Future<List<SearchHit>> search(
    String text, {
    int offset = 0,
    int limit = SearchLimits.pageSize,
    String? entityType,
  }) async {
    final query = text.trim();

    if (query.isEmpty) {
      return const [];
    }

    if (validateSearchQuery(query) != null) {
      throw const FormatException(
        'Invalid search query.',
      );
    }

    if (offset < 0 || limit < 1 || limit > 100) {
      throw const FormatException(
        'Invalid search pagination.',
      );
    }

    if (entityType != null &&
        !SearchLimits.groupOrder.contains(entityType)) {
      throw const FormatException(
        'Invalid search filter.',
      );
    }

    if (!available) {
      throw StateError(
        'Native search is unavailable.',
      );
    }

    final response = await _request(
      'search.query',
      {
        'text': query,
        'entity_type': entityType ?? '',
        'limit': limit,
        'offset': offset,
      },
    );

    if (response is! List) {
      throw const FormatException(
        'Invalid native search response.',
      );
    }

    return List<SearchHit>.unmodifiable(
      response.map((item) {
        if (item is! Map) {
          throw const FormatException(
            'Invalid native search record.',
          );
        }

        return SearchHit.fromJson(
          Map<String, Object?>.from(item),
        );
      }),
    );
  }
}

final searchRepositoryProvider =
    Provider<SearchRepository>((ref) {
  final api = ref.watch(workspaceApiProvider);

  return SearchRepository(
    request: (action, parameters) {
      return api.call(action, parameters);
    },
    supports: api.supports,
  );
});

class WorkspaceSearchController extends ChangeNotifier {
  WorkspaceSearchController({
    required this.repository,
    this.debounce = SearchLimits.debounce,
  });

  final SearchRepository repository;

  final Duration debounce;

  Timer? _timer;

  int _generation = 0;

  int _offset = 0;

  int _selected = 0;

  String _query = '';

  bool _loading = false;

  bool _loadingMore = false;

  bool _hasMore = false;

  bool _disposed = false;

  SearchProblem? _problem;

  List<SearchHit> _hits = const [];

  String get query => _query;

  bool get loading => _loading;

  bool get loadingMore => _loadingMore;

  bool get hasMore => _hasMore;

  int get selected => _selected;

  SearchProblem? get problem => _problem;

  List<SearchHit> get hits => _hits;

  List<SearchGroup> get groups {
    return groupSearchResults(_hits);
  }

  List<SearchHit> get orderedHits {
    return groups
        .expand((group) => group.items)
        .toList(growable: false);
  }

  bool get canCreate {
    return _query.isNotEmpty &&
        validateSearchQuery(_query) == null;
  }

  int get selectableCount {
    return orderedHits.length + (canCreate ? 1 : 0);
  }

  bool get createSelected {
    return canCreate &&
        _selected == orderedHits.length;
  }

  SearchHit? get selectedHit {
    final items = orderedHits;

    if (_selected < 0 || _selected >= items.length) {
      return null;
    }

    return items[_selected];
  }

  void _notify() {
    if (!_disposed) {
      notifyListeners();
    }
  }

  void update(String text) {
    if (_disposed) {
      return;
    }

    final normalized = text.trim();

    if (normalized == _query) {
      return;
    }

    _generation++;

    _timer?.cancel();

    _query = normalized;

    _hits = const [];

    _selected = 0;

    _offset = 0;

    _loading = false;

    _loadingMore = false;

    _hasMore = false;

    _problem = validateSearchQuery(_query);

    if (_query.isEmpty || _problem != null) {
      _notify();

      return;
    }

    if (!repository.available) {
      _problem = SearchProblem.unavailable;

      _notify();

      return;
    }

    _loading = true;

    _notify();

    final generation = _generation;

    _timer = Timer(debounce, () {
      unawaited(
        _load(generation, append: false),
      );
    });
  }

  void clear() {
    update('');
  }

  Future<void> retry() async {
    if (_disposed ||
        _query.isEmpty ||
        validateSearchQuery(_query) != null) {
      return;
    }

    _timer?.cancel();

    _generation++;

    _loading = true;

    _loadingMore = false;

    _problem = null;

    _selected = 0;

    _offset = 0;

    _hits = const [];

    _hasMore = false;

    _notify();

    await _load(
      _generation,
      append: false,
    );
  }

  Future<void> loadMore() async {
    if (_disposed ||
        _loading ||
        _loadingMore ||
        !_hasMore) {
      return;
    }

    _loadingMore = true;

    _problem = null;

    _notify();

    await _load(
      _generation,
      append: true,
    );
  }

  Future<void> _load(
    int generation, {
    required bool append,
  }) async {
    if (_disposed || generation != _generation) {
      return;
    }

    final query = _query;

    final offset = append ? _offset : 0;

    try {
      final result = await repository.search(
        query,
        offset: offset,
      );

      if (_disposed || generation != _generation) {
        return;
      }

      final unique = <String, SearchHit>{
        if (append)
          for (final item in _hits)
            item.identity: item,
      };

      final previousCount = unique.length;

      final previousSelection = selectedHit?.identity;

      for (final item in result) {
        unique.putIfAbsent(
          item.identity,
          () => item,
        );
      }

      _hits = List<SearchHit>.unmodifiable(
        unique.values,
      );

      _offset = offset + result.length;

      _hasMore = result.length == SearchLimits.pageSize &&
          unique.length > previousCount;

      _problem = null;

      if (append && previousSelection != null) {
        final index = orderedHits.indexWhere(
          (item) => item.identity == previousSelection,
        );

        _selected = index < 0 ? 0 : index;
      } else {
        _selected = 0;
      }
    } catch (_) {
      if (!_disposed && generation == _generation) {
        _problem = repository.available
            ? SearchProblem.failed
            : SearchProblem.unavailable;
      }
    } finally {
      if (!_disposed && generation == _generation) {
        _loading = false;

        _loadingMore = false;

        _notify();
      }
    }
  }

  void select(int index) {
    if (_disposed ||
        index < 0 ||
        index >= selectableCount ||
        index == _selected) {
      return;
    }

    _selected = index;

    _notify();
  }

  void move(int delta) {
    if (_disposed || _loading) {
      return;
    }

    final count = selectableCount;

    if (count == 0) {
      return;
    }

    _selected = (_selected + delta) % count;

    _notify();
  }

  @override
  void dispose() {
    _disposed = true;

    _generation++;

    _timer?.cancel();

    super.dispose();
  }
}
