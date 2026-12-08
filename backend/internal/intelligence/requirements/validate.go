package requirements

import (
	"fmt"
	"sort"
	"strings"
)

func NewSet(
	document RequirementSetDocument,
) (*RequirementSet, error) {
	document = cloneDocument(document)

	if document.SchemaVersion != CurrentSchemaVersion {
		return nil, fmt.Errorf(
			"%w: got %d, supported %d",
			ErrInvalidSchemaVersion,
			document.SchemaVersion,
			CurrentSchemaVersion,
		)
	}

	document.ID = strings.TrimSpace(document.ID)

	if !validStableIdentifier(document.ID) {
		return nil, ErrInvalidSetID
	}

	if err := validateTarget(document.Target); err != nil {
		return nil, err
	}

	if len(document.Groups) > maxRequirementGroups {
		return nil, ErrTooManyGroups
	}

	totalMembers := 0
	groupIDs := make(map[string]struct{}, len(document.Groups))

	for i := range document.Groups {
		group := &document.Groups[i]

		group.ID = strings.TrimSpace(group.ID)
		group.Description = strings.TrimSpace(group.Description)

		if !validStableIdentifier(group.ID) {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrInvalidGroupID,
				group.ID,
			)
		}

		if _, exists := groupIDs[group.ID]; exists {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrDuplicateGroupID,
				group.ID,
			)
		}

		groupIDs[group.ID] = struct{}{}

		if len([]rune(group.Description)) > maxDescriptionLength {
			return nil, ErrInvalidGroup
		}

		if group.Mode != GroupModeAll &&
			group.Mode != GroupModeAny {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrInvalidGroupMode,
				group.Mode,
			)
		}

		if !validStrength(group.Strength) {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrInvalidStrength,
				group.Strength,
			)
		}

		if len(group.Members) == 0 ||
			len(group.Members) > maxGroupMembers {
			return nil, ErrInvalidGroup
		}

		totalMembers += len(group.Members)

		if totalMembers > maxTotalMembers {
			return nil, ErrTooManyMembers
		}

		seenMembers := make(map[NodeRef]struct{}, len(group.Members))

		for _, member := range group.Members {
			if err := validateNodeRef(member); err != nil {
				return nil, err
			}

			if member == document.Target {
				return nil, ErrSelfRequirement
			}

			if _, exists := seenMembers[member]; exists {
				return nil, fmt.Errorf(
					"%w: %s",
					ErrDuplicateMember,
					member.ID,
				)
			}

			seenMembers[member] = struct{}{}
		}

		sort.Slice(group.Members, func(i, j int) bool {
			return nodeRefLess(group.Members[i], group.Members[j])
		})
	}

	sort.Slice(document.Groups, func(i, j int) bool {
		return document.Groups[i].ID < document.Groups[j].ID
	})

	return &RequirementSet{
		document: document,
	}, nil
}

func validateTarget(target NodeRef) error {
	if target.Kind != NodeKindProject &&
		target.Kind != NodeKindMilestone &&
		target.Kind != NodeKindTask {
		return ErrInvalidTarget
	}

	return validateNodeRef(target)
}

func validateNodeRef(reference NodeRef) error {
	if len(reference.ID) == 0 ||
		len(reference.ID) > maxIdentifierLength {
		return ErrInvalidMember
	}

	switch reference.Kind {
	case NodeKindProject,
		NodeKindMilestone,
		NodeKindTask,
		NodeKindCondition:

		if !validStableIdentifier(reference.ID) {
			return ErrInvalidMember
		}

	case NodeKindFact:
		if !validFactIdentifier(reference.ID) {
			return ErrInvalidMember
		}

	default:
		return ErrInvalidMember
	}

	return nil
}

func validStrength(strength RequirementStrength) bool {
	return strength == RequirementRequired ||
		strength == RequirementRecommended ||
		strength == RequirementOptional
}

func validMemberState(state MemberState) bool {
	switch state {
	case MemberSatisfied,
		MemberPending,
		MemberInProgress,
		MemberUnavailable,
		MemberSkipped:
		return true
	default:
		return false
	}
}

func validStableIdentifier(value string) bool {
	if value == "" ||
		len(value) > 80 ||
		value[0] == '-' ||
		value[len(value)-1] == '-' {
		return false
	}

	previousHyphen := false

	for i := 0; i < len(value); i++ {
		c := value[i]

		if c == '-' {
			if previousHyphen {
				return false
			}

			previousHyphen = true
			continue
		}

		previousHyphen = false

		if !((c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9')) {
			return false
		}
	}

	return true
}

func validFactIdentifier(value string) bool {
	if value == "" || len(value) > maxIdentifierLength {
		return false
	}

	for _, segment := range strings.Split(value, ".") {
		if segment == "" ||
			segment[0] < 'a' ||
			segment[0] > 'z' {
			return false
		}

		for i := 1; i < len(segment); i++ {
			c := segment[i]

			if !((c >= 'a' && c <= 'z') ||
				(c >= '0' && c <= '9') ||
				c == '_') {
				return false
			}
		}
	}

	return true
}

func nodeRefLess(left, right NodeRef) bool {
	if left.Kind != right.Kind {
		return left.Kind < right.Kind
	}

	return left.ID < right.ID
}

func cloneDocument(document RequirementSetDocument) RequirementSetDocument {
	cloned := document

	cloned.Groups = make(
		[]RequirementGroup,
		len(document.Groups),
	)

	for i, group := range document.Groups {
		cloned.Groups[i] = group

		cloned.Groups[i].Members = append(
			[]NodeRef(nil),
			group.Members...,
		)
	}

	return cloned
}

// Document returns an independent copy of the validated definition.
func (set *RequirementSet) Document() RequirementSetDocument {
	if set == nil {
		return RequirementSetDocument{}
	}

	return cloneDocument(set.document)
}

// ID returns the stable requirement-set identifier.
func (set *RequirementSet) ID() string {
	if set == nil {
		return ""
	}

	return set.document.ID
}

// Target returns the target planning object.
func (set *RequirementSet) Target() NodeRef {
	if set == nil {
		return NodeRef{}
	}

	return set.document.Target
}
