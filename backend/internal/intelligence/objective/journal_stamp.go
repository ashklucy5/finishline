package objective

// JournalStamp identifies the current planning state, including the current
// clarification session. It is a consistency token, not an authentication
// token or a digest of the entire historical journal.
type JournalStamp struct {
	Source      SourceStamp `json:"source"`
	Sequence    int64       `json:"sequence"`
	StateDigest [32]byte    `json:"state_digest"`
}

// Stamp is available only after the user has supplied WHAT, WHY and HOW.
func (s JournalState) Stamp() (JournalStamp, error) {
	if s.sequence < 1 || s.session == nil {
		return JournalStamp{}, ErrIncompleteObjective
	}

	source, err := s.draft.Source()
	if err != nil {
		return JournalStamp{}, err
	}

	digest, err := s.digest()
	if err != nil {
		return JournalStamp{}, err
	}

	return JournalStamp{
		Source:      source,
		Sequence:    s.sequence,
		StateDigest: digest,
	}, nil
}
