package proposals

// NewProposalReviewFromDocument starts a review from an existing
// proposal document using the normal proposal review validation.
//
// Approval callers must establish the document's provenance before
// constructing a review.
func NewProposalReviewFromDocument(
	document ProposalDocument,
	params StartReviewParams,
) (*ProposalReview, error) {
	if err := validateReviewDocument(document); err != nil {
		return nil, err
	}

	return NewProposalReview(
		&Proposal{
			document: cloneDocument(document),
		},
		params,
	)
}
