package objective

import (
	"crypto/sha256"
	"encoding/json"
	"time"
)

// UpdatedAt is the time of the last recorded root journal change.
func (s JournalState) UpdatedAt() time.Time {
	return s.updatedAt
}

// ReplayDigest includes the full pending queue, not merely its first question.
// It checks reconstruction consistency; it does not authenticate a session.
// Its V1 encoding must be retained for cognitive history replay.
func (s Session) ReplayDigest() ([32]byte, error) {
	if s.revision < 1 {
		return [32]byte{}, ErrInvalidSession
	}

	raw, err := json.Marshal(struct {
		Draft      Snapshot
		Source     SourceStamp
		Revision   int64
		UpdatedAt  time.Time
		Assessment *Assessment
		Pending    []QuestionCard
		Responses  []Response
	}{
		s.draft.Snapshot(),
		s.source,
		s.revision,
		s.updatedAt,
		s.assessment,
		s.pending,
		s.responses,
	})

	if err != nil {
		return [32]byte{}, err
	}

	return sha256.Sum256(raw), nil
}
