# Derived local document text.
# Original attachments remain encrypted in the vault.
# Document identity equals the attachment identity.

table "documents" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "source_revision" {
    type = integer
    null = false
  }

  column "source_sha256" {
    type = text
    null = false
  }

  column "extractor_version" {
    type = integer
    null = false
  }

  column "extractor" {
    type = text
    null = false
  }

  column "status" {
    type = text
    null = false
  }

  column "reason_code" {
    type = text
    null = false
    default = ""
  }

  column "extracted_runes" {
    type = integer
    null = false
    default = 0
  }

  column "chunk_count" {
    type = integer
    null = false
    default = 0
  }

  column "processed_at_ms" {
    type = integer
    null = false
  }

  column "revision" {
    type = integer
    null = false
    default = 1
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_documents_attachment" {
    columns = [column.id]
    ref_columns = [table.attachment_metadata.column.id]
    on_delete = CASCADE
  }

  index "idx_documents_status_processed" {
    columns = [
      column.status,
      column.processed_at_ms,
      column.id
    ]
  }

  check "ck_documents_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_documents_source_revision" {
    expr = "typeof(source_revision) = 'integer' AND source_revision >= 1"
  }

  check "ck_documents_source_hash" {
    expr = "typeof(source_sha256) = 'text' AND length(source_sha256) = 64 AND source_sha256 NOT GLOB '*[^0-9a-f]*'"
  }

  check "ck_documents_extractor" {
    expr = "typeof(extractor_version) = 'integer' AND extractor_version >= 1 AND extractor IN ('none', 'text_utf8', 'text_utf16le', 'text_utf16be', 'docx_main')"
  }

  check "ck_documents_status" {
    expr = "status IN ('indexed', 'empty', 'unsupported', 'rejected', 'failed')"
  }

  check "ck_documents_reason" {
    expr = "((status = 'indexed' AND reason_code = '') OR (status = 'empty' AND reason_code = 'no_text') OR (status = 'unsupported' AND reason_code IN ('unsupported_format', 'format_mismatch')) OR (status = 'rejected' AND reason_code IN ('source_too_large', 'invalid_encoding', 'invalid_text', 'invalid_docx', 'container_limit', 'text_limit')) OR (status = 'failed' AND reason_code IN ('attachment_integrity', 'attachment_read')))"
  }

  check "ck_documents_counts" {
    expr = "typeof(extracted_runes) = 'integer' AND typeof(chunk_count) = 'integer' AND ((status = 'indexed' AND extractor <> 'none' AND extracted_runes BETWEEN 1 AND 500000 AND chunk_count BETWEEN 1 AND 1000) OR (status <> 'indexed' AND extracted_runes = 0 AND chunk_count = 0))"
  }

  check "ck_documents_timestamp" {
    expr = "typeof(processed_at_ms) = 'integer' AND processed_at_ms >= 0"
  }

  check "ck_documents_revision" {
    expr = "typeof(revision) = 'integer' AND revision >= 1"
  }
}

# Chunk ordinals and offsets refer to normalized extracted text.
# Citations include the document revision to detect stale references.

table "document_chunks" {
  schema = schema.main

  column "document_id" {
    type = blob
    null = false
  }

  column "ordinal" {
    type = integer
    null = false
  }

  column "start_rune" {
    type = integer
    null = false
  }

  column "end_rune" {
    type = integer
    null = false
  }

  column "body" {
    type = text
    null = false
  }

  primary_key {
    columns = [
      column.document_id,
      column.ordinal
    ]
  }

  foreign_key "fk_document_chunks_document" {
    columns = [column.document_id]
    ref_columns = [table.documents.column.id]
    on_delete = CASCADE
  }

  check "ck_document_chunks_id" {
    expr = "typeof(document_id) = 'blob' AND length(document_id) = 16"
  }

  check "ck_document_chunks_ordinal" {
    expr = "typeof(ordinal) = 'integer' AND ordinal BETWEEN 0 AND 999"
  }

  check "ck_document_chunks_offsets" {
    expr = "typeof(start_rune) = 'integer' AND typeof(end_rune) = 'integer' AND start_rune >= 0 AND end_rune > start_rune AND end_rune <= 500000 AND end_rune - start_rune <= 1200"
  }

  check "ck_document_chunks_body" {
    expr = "typeof(body) = 'text' AND instr(body, char(0)) = 0 AND length(body) = end_rune - start_rune"
  }
}
