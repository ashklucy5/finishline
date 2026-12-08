package graph

import "errors"

var (
	ErrInvalidGraph                = errors.New("invalid dependency graph")
	ErrInvalidGraphNode            = errors.New("invalid dependency graph node")
	ErrDuplicateGraphNode          = errors.New("duplicate dependency graph node")
	ErrUnknownDependencyNode       = errors.New("dependency references an unknown graph node")
	ErrDuplicateGraphEdge          = errors.New("duplicate dependency graph edge")
	ErrDependencyCycle             = errors.New("dependency graph contains a cycle")
	ErrInvalidNodeState            = errors.New("invalid graph node state")
	ErrInvalidAnalysisInput        = errors.New("invalid graph analysis input")
	ErrInvalidRequirementTarget    = errors.New("requirement set target does not match graph node")
	ErrConflictingRequirementState = errors.New("conflicting graph and requirement states")
)
