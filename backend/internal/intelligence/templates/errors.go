package templates

import "errors"

var (
	ErrInvalidTemplateSchemaVersion = errors.New("unsupported project template schema version")
	ErrInvalidTemplateID            = errors.New("invalid project template identifier")
	ErrInvalidTemplateVersion       = errors.New("invalid project template version")
	ErrTemplateVersionNotAdvanced   = errors.New("project template revision must advance its version")
	ErrInvalidTemplateDomain        = errors.New("invalid project template domain")
	ErrInvalidTemplateName          = errors.New("invalid project template name")
	ErrInvalidTemplateDescription   = errors.New("invalid project template description")
	ErrInvalidFactRequirement       = errors.New("invalid project template fact requirement")
	ErrDuplicateFactRequirement     = errors.New("duplicate project template fact requirement")
	ErrInvalidWorkItem              = errors.New("invalid project template work item")
	ErrDuplicateWorkItemID          = errors.New("duplicate project template work item identifier")
	ErrInvalidWorkItemParent        = errors.New("invalid project template work item parent")
	ErrDuplicateWorkItemPosition    = errors.New("duplicate project template work item position")
	ErrUnknownWorkItemFact          = errors.New("project template work item references an unknown fact")
	ErrInvalidTemplateJSON          = errors.New("invalid project template JSON")
)
