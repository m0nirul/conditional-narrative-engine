package narrative

// Node represents a single point in the narrative flow.
// It could be a dialogue line, a choice point, or an event trigger.
type Node interface {
	GetID() string
	GetText() string	// GetChoices() []Choice // Future: for choice nodes
	// GetConditions() []Condition // Future: for conditional progression
	// GetEvents() []Event // Future: for event triggering
}

// SimpleNode is a basic implementation of a narrative node.
type SimpleNode struct {
	ID   string
	Text string
}

// GetID returns the unique identifier for the node.
func (sn SimpleNode) GetID() string {
	return sn.ID
}

// GetText returns the descriptive text for the node.
func (sn SimpleNode) GetText() string { // Corrected func signature
	return sn.Text
}

// NarrativeEngine manages the overall narrative flow,
// tracking current state, available nodes, and progression.
type NarrativeEngine struct {
	nodes         map[string]Node // All defined nodes
	currentNodeID string          // ID of the current active node
	// Future: conditions, events, flags, inventory, etc.
}

// NewEngine creates and returns a new NarrativeEngine instance.
// It now initializes the internal nodes map.
func NewEngine() *NarrativeEngine {
	return &NarrativeEngine{
		nodes: make(map[string]Node), // FIX: Initialize the nodes map to prevent nil panics
	}
}

// AddNode adds a new narrative node to the engine.
// It's safe to call after NewEngine as the map is guaranteed to be initialized.
func (e *NarrativeEngine) AddNode(node Node) {
	e.nodes[node.GetID()] = node
}
