package cognitive

import (
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

// ValidateProposal is the ordinary non-binding validation
// path. Resource binding requires a canonical observation.
func ValidateProposal(
	root objective.JournalState,
	h History,
	p Proposal,
) error {
	return validateProposal(root, h, p, nil)
}

func ValidateResourceProposal(
	root objective.JournalState,
	h History,
	p Proposal,
	observed ResourceStamp,
) error {
	return validateProposal(root, h, p, &observed)
}

func validateProposal(
	root objective.JournalState,
	h History,
	p Proposal,
	observed *ResourceStamp,
) error {
	restored, err := RestoreProposal(p.JSON())
	if err != nil {
		return err
	}

	d, err := restored.Document()
	if err != nil {
		return err
	}

	source, err := proposalSource(root, h)
	if err != nil {
		return normalizeProposalError(err)
	}

	if source != d.Source {
		return ErrStaleProposal
	}

	return normalizeProposalError(
		verifyProposal(root, h, p, d, observed),
	)
}

func normalizeProposalError(err error) error {
	if errors.Is(err, objective.ErrIncompleteObjective) ||
		errors.Is(err, ErrStaleNetwork) ||
		errors.Is(err, ErrStaleScope) {
		return ErrStaleProposal
	}

	return err
}

func verifyProposal(
	root objective.JournalState,
	h History,
	p Proposal,
	d ProposalDocument,
	observed *ResourceStamp,
) error {
	var verified Proposal
	var err error

	switch d.Kind {
	case ManualProposal:
		if observed != nil {
			return ErrInvalidProposal
		}

		verified, err = ProposeManualNetwork(
			root, h, d.Candidate, d.Reason, d.CreatedAt,
		)

	case ExpansionProposal:
		if observed != nil {
			return ErrInvalidProposal
		}

		verified, err = ProposeNodeExpansion(
			root,
			h,
			Expansion{
				Source:    d.Scope,
				Criterion: d.Criterion,
				Reason:    d.Reason,
				Candidate: d.Candidate,
			},
			d.CreatedAt,
		)

	case BindingProposal:
		if observed == nil {
			return ErrReferenceApprovalRequired
		}

		if d.Binding == nil {
			return ErrInvalidProposal
		}

		if *observed != d.Binding.Resource {
			return ErrStaleResource
		}

		verified, err = ProposeResourceBinding(
			root, h, *d.Binding, d.Reason, d.CreatedAt,
		)

	default:
		return ErrInvalidProposal
	}

	if err != nil {
		return err
	}

	if verified.JSON() != p.JSON() {
		return ErrInvalidProposal
	}

	return nil
}
