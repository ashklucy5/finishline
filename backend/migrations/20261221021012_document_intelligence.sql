-- Create "documents" table
CREATE TABLE `documents` (
  `id` blob NOT NULL,
  `source_revision` integer NOT NULL,
  `source_sha256` text NOT NULL,
  `extractor_version` integer NOT NULL,
  `extractor` text NOT NULL,
  `status` text NOT NULL,
  `reason_code` text NOT NULL DEFAULT '',
  `extracted_runes` integer NOT NULL DEFAULT 0,
  `chunk_count` integer NOT NULL DEFAULT 0,
  `processed_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_documents_attachment` FOREIGN KEY (`id`) REFERENCES `attachment_metadata` (`id`) ON DELETE CASCADE,
  CONSTRAINT `ck_documents_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_documents_source_revision` CHECK (typeof(source_revision) = 'integer' AND source_revision >= 1),
  CONSTRAINT `ck_documents_source_hash` CHECK (typeof(source_sha256) = 'text' AND length(source_sha256) = 64 AND source_sha256 NOT GLOB '*[^0-9a-f]*'),
  CONSTRAINT `ck_documents_extractor` CHECK (typeof(extractor_version) = 'integer' AND extractor_version >= 1 AND extractor IN ('none', 'text_utf8', 'text_utf16le', 'text_utf16be', 'docx_main')),
  CONSTRAINT `ck_documents_status` CHECK (status IN ('indexed', 'empty', 'unsupported', 'rejected', 'failed')),
  CONSTRAINT `ck_documents_reason` CHECK ((status = 'indexed' AND reason_code = '') OR (status = 'empty' AND reason_code = 'no_text') OR (status = 'unsupported' AND reason_code IN ('unsupported_format', 'format_mismatch')) OR (status = 'rejected' AND reason_code IN ('source_too_large', 'invalid_encoding', 'invalid_text', 'invalid_docx', 'container_limit', 'text_limit')) OR (status = 'failed' AND reason_code IN ('attachment_integrity', 'attachment_read'))),
  CONSTRAINT `ck_documents_counts` CHECK (typeof(extracted_runes) = 'integer' AND typeof(chunk_count) = 'integer' AND ((status = 'indexed' AND extractor <> 'none' AND extracted_runes BETWEEN 1 AND 500000 AND chunk_count BETWEEN 1 AND 1000) OR (status <> 'indexed' AND extracted_runes = 0 AND chunk_count = 0))),
  CONSTRAINT `ck_documents_timestamp` CHECK (typeof(processed_at_ms) = 'integer' AND processed_at_ms >= 0),
  CONSTRAINT `ck_documents_revision` CHECK (typeof(revision) = 'integer' AND revision >= 1)
);
-- Create index "idx_documents_status_processed" to table: "documents"
CREATE INDEX `idx_documents_status_processed` ON `documents` (`status`, `processed_at_ms`, `id`);
-- Create "document_chunks" table
CREATE TABLE `document_chunks` (
  `document_id` blob NOT NULL,
  `ordinal` integer NOT NULL,
  `start_rune` integer NOT NULL,
  `end_rune` integer NOT NULL,
  `body` text NOT NULL,
  PRIMARY KEY (`document_id`, `ordinal`),
  CONSTRAINT `fk_document_chunks_document` FOREIGN KEY (`document_id`) REFERENCES `documents` (`id`) ON DELETE CASCADE,
  CONSTRAINT `ck_document_chunks_id` CHECK (typeof(document_id) = 'blob' AND length(document_id) = 16),
  CONSTRAINT `ck_document_chunks_ordinal` CHECK (typeof(ordinal) = 'integer' AND ordinal BETWEEN 0 AND 999),
  CONSTRAINT `ck_document_chunks_offsets` CHECK (typeof(start_rune) = 'integer' AND typeof(end_rune) = 'integer' AND start_rune >= 0 AND end_rune > start_rune AND end_rune <= 500000 AND end_rune - start_rune <= 1200),
  CONSTRAINT `ck_document_chunks_body` CHECK (typeof(body) = 'text' AND instr(body, char(0)) = 0 AND length(body) = end_rune - start_rune)
);
