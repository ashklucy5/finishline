package templates

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
)

// CurrentSchemaVersion identifies the JSON document shape understood by
// this implementation. It is independent of a playbook's own Version.
const CurrentSchemaVersion = 1

// ProjectDomain is an extensible domain key, not a closed enumeration.
// New domains do not require changes to this package.
type ProjectDomain string

const (
	ProjectDomainGeneral         ProjectDomain = "general"
	ProjectDomainThesis          ProjectDomain = "thesis"
	ProjectDomainSoftwareProject ProjectDomain = "software_project"
	ProjectDomainJobSearch       ProjectDomain = "job_search"
)

// IsValid accepts extensible lowercase domain identifiers such as
// home_renovation, medical_research, or personal_development.
func (d ProjectDomain) IsValid() bool {
	return validDomainID(string(d))
}

type WorkItemKind string

const (
	WorkItemKindMilestone WorkItemKind = "milestone"
	WorkItemKindTask      WorkItemKind = "task"
)

func (k WorkItemKind) IsValid() bool {
	return k == WorkItemKindMilestone ||
		k == WorkItemKindTask
}

// ActivityLevel is advisory. Playbook activities are never hard prerequisites.
type ActivityLevel string

const (
	ActivityLevelRecommended ActivityLevel = "recommended_support"
	ActivityLevelOptional    ActivityLevel = "optional_activity"
)

func (l ActivityLevel) IsValid() bool {
	return l == ActivityLevelRecommended ||
		l == ActivityLevelOptional
}

// FactRequirement declares a typed input slot used when instantiating a
// selected playbook. RequiredForInstantiation does not make the fact a hard
// prerequisite of the user's broader objective.
type FactRequirement struct {
	Key                      string          `json:"key"`
	ValueType                facts.ValueType `json:"value_type"`
	RequiredForInstantiation bool            `json:"required_for_instantiation"`
	Prompt                   string          `json:"prompt,omitempty"`
	Description              string          `json:"description,omitempty"`
}

// WorkItemTemplate is a suggested milestone or task.
// ParentID groups a task under a milestone; it does not create a dependency.
type WorkItemTemplate struct {
	ID            string        `json:"id"`
	Kind          WorkItemKind  `json:"kind"`
	Title         string        `json:"title"`
	Description   string        `json:"description,omitempty"`
	ParentID      string        `json:"parent_id,omitempty"`
	Position      int           `json:"position"`
	ActivityLevel ActivityLevel `json:"activity_level,omitempty"`
	FactKeys      []string      `json:"fact_keys,omitempty"`
}

// ProjectTemplateDocument is the portable JSON representation of an
// optional project playbook.
//
// A project can be planned without selecting a template.
// Proposal generation must support that no-template path.
//
// WorkItems may be empty for a fact-only starting guide.
type ProjectTemplateDocument struct {
	SchemaVersion    int                `json:"schema_version"`
	ID               string             `json:"id"`
	Version          Version            `json:"version"`
	Domain           ProjectDomain      `json:"domain"`
	Name             string             `json:"name"`
	Description      string             `json:"description,omitempty"`
	FactRequirements []FactRequirement  `json:"fact_requirements,omitempty"`
	WorkItems        []WorkItemTemplate `json:"work_items"`
}

// ProjectTemplate is an immutable, validated optional playbook.
//
// To customize it:
// 1. Get a defensive copy using Document().
// 2. Edit the copied document.
// 3. Advance its version.
// 4. Call ReviseProjectTemplate().
//
// The original template remains unchanged.
type ProjectTemplate struct {
	document ProjectTemplateDocument
}

// NewProjectTemplate validates and constructs an immutable project playbook.
func NewProjectTemplate(
	document ProjectTemplateDocument,
) (*ProjectTemplate, error) {
	document = cloneDocument(document)

	document.ID = strings.TrimSpace(document.ID)
	document.Name = strings.TrimSpace(document.Name)
	document.Description = strings.TrimSpace(document.Description)

	if document.SchemaVersion != CurrentSchemaVersion {
		return nil, fmt.Errorf(
			"%w: got %d, supported %d",
			ErrInvalidTemplateSchemaVersion,
			document.SchemaVersion,
			CurrentSchemaVersion,
		)
	}

	if !validStableID(document.ID) {
		return nil, ErrInvalidTemplateID
	}

	if !document.Version.IsValid() {
		return nil, ErrInvalidTemplateVersion
	}

	if !document.Domain.IsValid() {
		return nil, ErrInvalidTemplateDomain
	}

	if document.Name == "" ||
		len([]rune(document.Name)) > 120 {
		return nil, ErrInvalidTemplateName
	}

	if len([]rune(document.Description)) > 2000 {
		return nil, ErrInvalidTemplateDescription
	}

	if len(document.FactRequirements) > 256 ||
		len(document.WorkItems) > 1000 {
		return nil, ErrInvalidWorkItem
	}

	factKeys := make(
		map[string]struct{},
		len(document.FactRequirements),
	)

	for i := range document.FactRequirements {
		requirement := &document.FactRequirements[i]

		requirement.Key = strings.TrimSpace(requirement.Key)
		requirement.Prompt = strings.TrimSpace(requirement.Prompt)
		requirement.Description = strings.TrimSpace(requirement.Description)

		if !validFactKey(requirement.Key) ||
			!requirement.ValueType.IsValid() ||
			len([]rune(requirement.Prompt)) > 500 ||
			len([]rune(requirement.Description)) > 1000 {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrInvalidFactRequirement,
				requirement.Key,
			)
		}

		if requirement.RequiredForInstantiation &&
			requirement.Prompt == "" {
			return nil, fmt.Errorf(
				"%w: required input %s needs a clarification prompt",
				ErrInvalidFactRequirement,
				requirement.Key,
			)
		}

		if _, exists := factKeys[requirement.Key]; exists {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrDuplicateFactRequirement,
				requirement.Key,
			)
		}

		factKeys[requirement.Key] = struct{}{}
	}

	itemIDs := make(
		map[string]WorkItemTemplate,
		len(document.WorkItems),
	)

	positions := make(
		map[string]struct{},
		len(document.WorkItems),
	)

	for i := range document.WorkItems {
		item := &document.WorkItems[i]

		item.ID = strings.TrimSpace(item.ID)
		item.Title = strings.TrimSpace(item.Title)
		item.Description = strings.TrimSpace(item.Description)
		item.ParentID = strings.TrimSpace(item.ParentID)
		item.FactKeys = trimStrings(item.FactKeys)

		if !validStableID(item.ID) ||
			!item.Kind.IsValid() ||
			item.Title == "" ||
			len([]rune(item.Title)) > 200 ||
			len([]rune(item.Description)) > 2000 ||
			item.Position < 0 {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrInvalidWorkItem,
				item.ID,
			)
		}

		if _, exists := itemIDs[item.ID]; exists {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrDuplicateWorkItemID,
				item.ID,
			)
		}

		if item.Kind == WorkItemKindMilestone {
			if item.ParentID != "" ||
				item.ActivityLevel != "" ||
				len(item.FactKeys) != 0 {
				return nil, fmt.Errorf(
					"%w: milestone %s cannot have a parent, activity level or fact inputs",
					ErrInvalidWorkItem,
					item.ID,
				)
			}
		} else if !item.ActivityLevel.IsValid() {
			return nil, fmt.Errorf(
				"%w: task %s must be recommended or optional",
				ErrInvalidWorkItem,
				item.ID,
			)
		}

		positionKey := fmt.Sprintf(
			"%s|%s|%d",
			item.Kind,
			item.ParentID,
			item.Position,
		)

		if _, exists := positions[positionKey]; exists {
			return nil, fmt.Errorf(
				"%w: %s at position %d",
				ErrDuplicateWorkItemPosition,
				item.ID,
				item.Position,
			)
		}

		positions[positionKey] = struct{}{}
		itemIDs[item.ID] = *item
	}

	for _, item := range document.WorkItems {
		if item.Kind == WorkItemKindTask &&
			item.ParentID != "" {
			parent, exists := itemIDs[item.ParentID]

			if !exists ||
				parent.Kind != WorkItemKindMilestone {
				return nil, fmt.Errorf(
					"%w: task %s references %s",
					ErrInvalidWorkItemParent,
					item.ID,
					item.ParentID,
				)
			}
		}

		seenFacts := make(
			map[string]struct{},
			len(item.FactKeys),
		)

		for _, key := range item.FactKeys {
			if _, exists := factKeys[key]; !exists {
				return nil, fmt.Errorf(
					"%w: task %s references %s",
					ErrUnknownWorkItemFact,
					item.ID,
					key,
				)
			}

			if _, exists := seenFacts[key]; exists {
				return nil, fmt.Errorf(
					"%w: task %s repeats %s",
					ErrInvalidWorkItem,
					item.ID,
					key,
				)
			}

			seenFacts[key] = struct{}{}
		}
	}

	return &ProjectTemplate{
		document: document,
	}, nil
}

// ReviseProjectTemplate creates a new immutable revision of an existing
// template. Its identity remains stable and its semantic version must advance.
func ReviseProjectTemplate(
	previous *ProjectTemplate,
	document ProjectTemplateDocument,
) (*ProjectTemplate, error) {
	if previous == nil {
		return nil, ErrInvalidTemplateID
	}

	if strings.TrimSpace(document.ID) != previous.ID() {
		return nil, ErrInvalidTemplateID
	}

	if document.Version.Compare(previous.Version()) <= 0 {
		return nil, ErrTemplateVersionNotAdvanced
	}

	return NewProjectTemplate(document)
}

// ParseProjectTemplate decodes strict JSON and validates the resulting document.
func ParseProjectTemplate(data []byte) (*ProjectTemplate, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var document ProjectTemplateDocument

	if err := decoder.Decode(&document); err != nil {
		return nil, fmt.Errorf(
			"%w: %v",
			ErrInvalidTemplateJSON,
			err,
		)
	}

	var trailing any

	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf(
				"%w: multiple JSON values",
				ErrInvalidTemplateJSON,
			)
		}

		return nil, fmt.Errorf(
			"%w: %v",
			ErrInvalidTemplateJSON,
			err,
		)
	}

	return NewProjectTemplate(document)
}

// EncodeProjectTemplate returns the canonical indented JSON representation.
func EncodeProjectTemplate(
	template *ProjectTemplate,
) ([]byte, error) {
	if template == nil {
		return nil, ErrInvalidTemplateJSON
	}

	return json.MarshalIndent(
		template.document,
		"",
		"  ",
	)
}

// Document returns an independent copy that callers may customize.
func (t *ProjectTemplate) Document() ProjectTemplateDocument {
	if t == nil {
		return ProjectTemplateDocument{}
	}

	return cloneDocument(t.document)
}

func (t *ProjectTemplate) ID() string {
	if t == nil {
		return ""
	}
	return t.document.ID
}

func (t *ProjectTemplate) Version() Version {
	if t == nil {
		return Version{}
	}
	return t.document.Version
}

func (t *ProjectTemplate) Domain() ProjectDomain {
	if t == nil {
		return ""
	}
	return t.document.Domain
}

func (t *ProjectTemplate) Name() string {
	if t == nil {
		return ""
	}
	return t.document.Name
}

func cloneDocument(
	document ProjectTemplateDocument,
) ProjectTemplateDocument {
	cloned := document

	cloned.FactRequirements = append(
		[]FactRequirement(nil),
		document.FactRequirements...,
	)

	cloned.WorkItems = append(
		[]WorkItemTemplate(nil),
		document.WorkItems...,
	)

	for i := range cloned.WorkItems {
		cloned.WorkItems[i].FactKeys = append(
			[]string(nil),
			document.WorkItems[i].FactKeys...,
		)
	}

	return cloned
}

func trimStrings(values []string) []string {
	if values == nil {
		return nil
	}

	result := make([]string, len(values))

	for i, value := range values {
		result[i] = strings.TrimSpace(value)
	}

	return result
}

func validStableID(value string) bool {
	if value == "" ||
		len(value) > 80 ||
		value[0] == '-' ||
		value[len(value)-1] == '-' {
		return false
	}

	previousHyphen := false

	for i := 0; i < len(value); i++ {
		character := value[i]

		if character == '-' {
			if previousHyphen {
				return false
			}

			previousHyphen = true
			continue
		}

		previousHyphen = false

		if !((character >= 'a' && character <= 'z') ||
			(character >= '0' && character <= '9')) {
			return false
		}
	}

	return true
}

// Domain IDs are extensible keys, not enum values.
// Hyphens and underscores are allowed.
func validDomainID(value string) bool {
	if value == "" ||
		len(value) > 64 ||
		value[0] < 'a' ||
		value[0] > 'z' {
		return false
	}

	previousSeparator := false

	for i := 1; i < len(value); i++ {
		character := value[i]

		if character == '_' || character == '-' {
			if previousSeparator {
				return false
			}

			previousSeparator = true
			continue
		}

		previousSeparator = false

		if !((character >= 'a' && character <= 'z') ||
			(character >= '0' && character <= '9')) {
			return false
		}
	}

	return !previousSeparator
}

func validFactKey(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}

	for _, segment := range strings.Split(value, ".") {
		if segment == "" ||
			segment[0] < 'a' ||
			segment[0] > 'z' {
			return false
		}

		for i := 1; i < len(segment); i++ {
			character := segment[i]

			if !((character >= 'a' && character <= 'z') ||
				(character >= '0' && character <= '9') ||
				character == '_') {
				return false
			}
		}
	}

	return true
}
