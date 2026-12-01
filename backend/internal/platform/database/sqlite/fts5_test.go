//go:build sqlite_fts5

package sqlite

import (
	"path/filepath"
	"testing"
)

func TestFTS5Unicode61Tokenizer(t *testing.T) {
	key := newDatabaseTestKey(t)
	database := openTestDatabase(
		t,
		filepath.Join(t.TempDir(), "fts5-unicode.db"),
		key,
	)
	ctx := databaseTestContext(t)

	_, err := database.Writer().ExecContext(ctx, `
		CREATE VIRTUAL TABLE search_unicode USING fts5(
			content,
			tokenize = 'unicode61 remove_diacritics 2'
		)
	`)
	if err != nil {
		t.Fatalf("create FTS5 unicode61 table: %v", err)
	}

	const indexedText = "FINISHLINE planning caf\u00e9 project \u4e16\u754c \u09ac\u09be\u0982\u09b2\u09be"
	if _, err := database.Writer().ExecContext(
		ctx,
		"INSERT INTO search_unicode(content) VALUES(?)",
		indexedText,
	); err != nil {
		t.Fatalf("insert multilingual FTS5 record: %v", err)
	}

	queries := []string{
		"finishline",
		"cafe",
		"\u4e16\u754c",
		"\u09ac\u09be\u0982\u09b2\u09be",
	}

	for _, query := range queries {
		t.Run(query, func(t *testing.T) {
			var matches int
			if err := database.Reader().QueryRowContext(
				ctx,
				"SELECT COUNT(*) FROM search_unicode WHERE search_unicode MATCH ?",
				query,
			).Scan(&matches); err != nil {
				t.Fatalf("search unicode61 for %q: %v", query, err)
			}

			if matches != 1 {
				t.Fatalf(
					"unicode61 query %q matched %d rows, want 1",
					query,
					matches,
				)
			}
		})
	}

	t.Log("FTS5_UNICODE61_MULTILINGUAL=PASS")
}

func TestFTS5TrigramTokenizer(t *testing.T) {
	key := newDatabaseTestKey(t)
	database := openTestDatabase(
		t,
		filepath.Join(t.TempDir(), "fts5-trigram.db"),
		key,
	)
	ctx := databaseTestContext(t)

	_, err := database.Writer().ExecContext(ctx, `
		CREATE VIRTUAL TABLE search_trigram USING fts5(
			content,
			tokenize = 'trigram'
		)
	`)
	if err != nil {
		t.Fatalf("create FTS5 trigram table: %v", err)
	}

	if _, err := database.Writer().ExecContext(
		ctx,
		"INSERT INTO search_trigram(content) VALUES(?)",
		"FINISHLINE dependency graph and scheduling engine",
	); err != nil {
		t.Fatalf("insert trigram test record: %v", err)
	}

	var matchCount int
	if err := database.Reader().QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM search_trigram WHERE search_trigram MATCH ?",
		"pendency",
	).Scan(&matchCount); err != nil {
		t.Fatalf("run trigram substring search: %v", err)
	}

	if matchCount != 1 {
		t.Fatalf("trigram MATCH returned %d rows, want 1", matchCount)
	}

	var likeCount int
	if err := database.Reader().QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM search_trigram WHERE content LIKE ?",
		"%pendency%",
	).Scan(&likeCount); err != nil {
		t.Fatalf("run trigram LIKE search: %v", err)
	}

	if likeCount != 1 {
		t.Fatalf("trigram LIKE returned %d rows, want 1", likeCount)
	}

	t.Log("FTS5_TRIGRAM_SUBSTRING_AND_LIKE=PASS")
}
