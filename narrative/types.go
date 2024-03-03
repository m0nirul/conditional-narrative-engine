package narrative

// Node represents a single point in the narrative flow, typically containing dialogue and choices.
type Node struct {
	ID      string
	Text    string
	Choices []Choice
	// Future: Add properties like 'OnEnterEvents', 'OnExitEvents', etc.
}

// Choice represents an option presented to the player, leading to another node.
type Choice struct {
	ID           string // Optional, for tracking or analytics. If empty, a unique one can be generated.
	Text         string
	TargetNodeID string
	Conditions   []Condition // Conditions that must be met for this choice to be available
	Events       []Event     // Events to trigger when this choice is selected
}

// Condition defines an interface for evaluating whether a choice or path is available.
// Concrete implementations will define specific conditions (e.g., flag set, item owned).
type Condition interface {
	Evaluate(state *State) bool
}

// Event defines an interface for actions that occur when a choice is made or a node is entered/exited.
// Concrete implementations will define specific actions (e.g., set flag, add item, change variable).
type Event interface {
	Apply(state *State) error
}

// State holds the current progress and variables of the narrative for a player session.
type State struct {
	CurrentNodeID string                 `json:"current_node_id"`
	Flags         map[string]bool        `json:"flags"`
	Variables     map[string]interface{} `json:"variables"` // Flexible storage for various game data
	// Future: Add inventory, quest states, etc.
}

// NewState creates a new initial narrative state.
func NewState(initialNodeID string) *State {
	return &State{
		CurrentNodeID: initialNodeID,
		Flags:         make(map[string]bool),
		Variables:     make(map[string]interface{}),
	}
}
