package domain

func (a *Attachment) MarkDeleting() error {
	switch a.lifecycleState {
	case AttachmentStateDeleting:
		return nil

	case AttachmentStateActive, AttachmentStateMissing:
		a.lifecycleState = AttachmentStateDeleting
		a.revision++
		return nil

	default:
		return ErrInvalidAttachmentState
	}
}

func (a *Attachment) MarkMissing() error {
	switch a.lifecycleState {
	case AttachmentStateMissing:
		return nil

	case AttachmentStateActive:
		a.lifecycleState = AttachmentStateMissing
		a.revision++
		return nil

	default:
		return ErrInvalidAttachmentState
	}
}

func (a *Attachment) MarkActive() error {
	switch a.lifecycleState {
	case AttachmentStateActive:
		return nil

	case AttachmentStateMissing:
		a.lifecycleState = AttachmentStateActive
		a.revision++
		return nil

	default:
		return ErrInvalidAttachmentState
	}
}

func (a *Attachment) IsActive() bool {
	return a.lifecycleState == AttachmentStateActive
}

func (a *Attachment) IsDeleting() bool {
	return a.lifecycleState == AttachmentStateDeleting
}

func (a *Attachment) IsMissing() bool {
	return a.lifecycleState == AttachmentStateMissing
}
