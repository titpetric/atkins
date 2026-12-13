package treeview

// TreeNode represents a node in the execution tree (backward compatibility).
type TreeNode struct {
	*Node
}

// NewTreeNode returns a tree node whose child steps AddStep adds.
func NewTreeNode(name string) *TreeNode {
	return &TreeNode{
		Node: NewNode(name),
	}
}

// AddStep adds a step node to a job.
func (job *TreeNode) AddStep(stepName string) *TreeNode {
	node := &TreeNode{
		Node: &Node{
			Name:   stepName,
			Status: StatusRunning,
		},
	}
	job.Node.AddChild(node.Node)
	return node
}

// AddStepDeferred adds a deferred step node to a job.
func (job *TreeNode) AddStepDeferred(stepName string) *TreeNode {
	node := &TreeNode{
		Node: &Node{
			Name:     stepName,
			Status:   StatusRunning,
			Deferred: true,
		},
	}
	job.Node.AddChild(node.Node)
	return node
}

// SetStatus updates a node's status.
func (node *TreeNode) SetStatus(status Status) {
	node.Node.SetStatus(status)
}

// GetChildren returns a copy of the children as tree nodes.
func (node *TreeNode) GetChildren() []*TreeNode {
	children := node.Node.GetChildren()
	result := make([]*TreeNode, len(children))
	for i, child := range children {
		result[i] = &TreeNode{Node: child}
	}
	return result
}

// GetName returns the display name under the node's lock.
func (node *TreeNode) GetName() string {
	return node.Node.GetName()
}

// GetStatus returns the status, which StatusColor renders.
func (node *TreeNode) GetStatus() Status {
	return node.Node.GetStatus()
}
