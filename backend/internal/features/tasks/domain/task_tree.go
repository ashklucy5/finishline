package domain

import (
	"sort"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TaskTreeNode struct {
	task     *Task
	children []*TaskTreeNode
}

type TaskTree struct {
	roots []*TaskTreeNode
	nodes map[id.UUID]*TaskTreeNode
}

type TaskTreeSummary struct {
	TotalTasks      int
	RootTasks       int
	ReadyTasks      int
	InProgressTasks int
	OnHoldTasks     int
	CompletedTasks  int
	CancelledTasks  int
	ArchivedTasks   int
	MaximumDepth    int
}

// BuildTaskTree constructs a complete task hierarchy.
//
// The supplied collection must include all parents of the supplied tasks.
// Archived tasks remain visible in historical hierarchies.
func BuildTaskTree(tasks []*Task) (*TaskTree, error) {
	tree := &TaskTree{
		roots: make([]*TaskTreeNode, 0),
		nodes: make(map[id.UUID]*TaskTreeNode, len(tasks)),
	}

	for _, task := range tasks {
		if task == nil {
			return nil, ErrTaskTreeNilTask
		}

		if _, exists := tree.nodes[task.ID()]; exists {
			return nil, ErrTaskTreeDuplicateID
		}

		tree.nodes[task.ID()] = &TaskTreeNode{
			task:     task,
			children: make([]*TaskTreeNode, 0),
		}
	}

	// Validate parent existence and Project consistency.
	for taskID, node := range tree.nodes {
		parentID := node.task.ParentTaskID()
		if parentID == nil {
			continue
		}

		parent, exists := tree.nodes[*parentID]
		if !exists {
			return nil, ErrTaskParentNotFound
		}

		if !equalUUID(
			node.task.ProjectID(),
			parent.task.ProjectID(),
		) {
			return nil, ErrTaskParentProjectMismatch
		}

		if taskID == parent.task.ID() {
			return nil, ErrTaskHierarchyCycle
		}
	}

	// Validate the complete parent graph before constructing children.
	// 0 = unseen, 1 = visiting, 2 = visited.
	state := make(map[id.UUID]uint8, len(tree.nodes))

	var visit func(id.UUID) error

	visit = func(taskID id.UUID) error {
		switch state[taskID] {
		case 1:
			return ErrTaskHierarchyCycle
		case 2:
			return nil
		}

		state[taskID] = 1

		node := tree.nodes[taskID]
		parentID := node.task.ParentTaskID()

		if parentID != nil {
			if err := visit(*parentID); err != nil {
				return err
			}
		}

		state[taskID] = 2
		return nil
	}

	for taskID := range tree.nodes {
		if err := visit(taskID); err != nil {
			return nil, err
		}
	}

	// Construct the actual tree.
	for _, node := range tree.nodes {
		parentID := node.task.ParentTaskID()

		if parentID == nil {
			tree.roots = append(tree.roots, node)
			continue
		}

		parent := tree.nodes[*parentID]
		parent.children = append(parent.children, node)
	}

	sortTaskTreeNodes(tree.roots)

	for _, node := range tree.nodes {
		sortTaskTreeNodes(node.children)
	}

	return tree, nil
}

func sortTaskTreeNodes(nodes []*TaskTreeNode) {
	sort.Slice(nodes, func(i, j int) bool {
		a := nodes[i].task
		b := nodes[j].task

		if !a.CreatedAt().Equal(b.CreatedAt()) {
			return a.CreatedAt().Before(b.CreatedAt())
		}

		return a.ID().String() < b.ID().String()
	})
}

// Task returns an independent snapshot of the node's task.
func (n *TaskTreeNode) Task() TaskSnapshot {
	return n.task.Snapshot()
}

// Children returns a copy of the child node collection.
func (n *TaskTreeNode) Children() []*TaskTreeNode {
	result := make([]*TaskTreeNode, len(n.children))
	copy(result, n.children)
	return result
}

func (n *TaskTreeNode) HasChildren() bool {
	return len(n.children) > 0
}

// Roots returns a copy of the root node collection.
func (t *TaskTree) Roots() []*TaskTreeNode {
	result := make([]*TaskTreeNode, len(t.roots))
	copy(result, t.roots)
	return result
}

// Find returns a node by task identifier.
func (t *TaskTree) Find(
	taskID id.UUID,
) (*TaskTreeNode, bool) {
	node, exists := t.nodes[taskID]
	return node, exists
}

// Summary calculates structural and execution statistics.
func (t *TaskTree) Summary() TaskTreeSummary {
	summary := TaskTreeSummary{
		RootTasks: len(t.roots),
	}

	var visit func(*TaskTreeNode, int)

	visit = func(node *TaskTreeNode, depth int) {
		task := node.task

		summary.TotalTasks++

		if task.IsArchived() {
			summary.ArchivedTasks++
		}

		switch task.Status() {
		case TaskStatusReady:
			summary.ReadyTasks++
		case TaskStatusInProgress:
			summary.InProgressTasks++
		case TaskStatusOnHold:
			summary.OnHoldTasks++
		case TaskStatusCompleted:
			summary.CompletedTasks++
		case TaskStatusCancelled:
			summary.CancelledTasks++
		}

		if depth > summary.MaximumDepth {
			summary.MaximumDepth = depth
		}

		for _, child := range node.children {
			visit(child, depth+1)
		}
	}

	for _, root := range t.roots {
		visit(root, 1)
	}

	return summary
}
