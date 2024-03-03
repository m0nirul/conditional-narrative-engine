package narrative

import (
	"fmt"
)

// Engine manages the narrative flow, state, and evaluation of conditions/events.
type Engine struct {
	Nodes map[string]*Node // A map of all narrative nodes, keyed by their ID.
	State *State           // The current state of the narrative.
}

// NewEngine creates a new narrative engine with the given nodes and an initial state.
func NewEngine(nodes map[string]*Node, initialState *State) *Engine {
	return &Engine{
		Nodes: nodes,
		State: initialState,
	}
}

// GetCurrentNode returns the node corresponding to the current state's CurrentNodeID.
// Returns an error if the node is not found.
func (e *Engine) GetCurrentNode() (*Node, error) {
	node, ok := e.Nodes[e.State.CurrentNodeID]
	if !ok {
		return nil, fmt.Errorf("node with ID '%s' not found", e.State.CurrentNodeID)
	}
	return node, nil
}

// GetAvailableChoices returns the choices for the current node that satisfy their conditions.
func (e *Engine) GetAvailableChoices() ([]Choice, error) {
	currentNode, err := e.GetCurrentNode()
	if err != nil {
		return nil, err
	}

	var availableChoices []Choice
	for _, choice := range currentNode.Choices {
		if e.evaluateConditions(choice.Conditions) {
			availableChoices = append(availableChoices, choice)
		}
	}
	return availableChoices, nil
}

// SelectChoice processes the given choice, applying its events and moving to the target node.
// It validates the choice availability before processing.
func (e *Engine) SelectChoice(choiceID string) error {
	currentNode, err := e.GetCurrentNode()
	if err != nil {
		return err
	}

	var selectedChoice *Choice
	for i := range currentNode.Choices {
		if currentNode.Choices[i].ID == choiceID {
			selectedChoice = &currentNode.Choices[i]
			break
		}
	}

	if selectedChoice == nil {
		return fmt.Errorf("choice with ID '%s' not found in current node '%s'", choiceID, currentNode.ID)
	}

	if !e.evaluateConditions(selectedChoice.Conditions) {
		return fmt.Errorf("choice '%s' is not currently available", choiceID)
	}

	// Apply events associated with the choice
	for _, event := range selectedChoice.Events {
		if err := event.Apply(e.State); err != nil {
			return fmt.Errorf("failed to apply event for choice '%s': %w", choiceID, err)
		}
	}

	// Move to the target node
	// This assumes the target node exists. Validation can be added later.
	_, targetNodeExists := e.Nodes[selectedChoice.TargetNodeID]
	if !targetNodeExists {
		return fmt.Errorf("target node '%s' for choice '%s' does not exist", selectedChoice.TargetNodeID, choiceID)
	}
	e.State.CurrentNodeID = selectedChoice.TargetNodeID

	// Future: Trigger 'OnExit' events for the old node, 'OnEnter' events for the new node

	return nil
}

// evaluateConditions checks if all conditions in a slice are met.
// Returns true if all conditions evaluate to true, or if there are no conditions.
func (e *Engine) evaluateConditions(conditions []Condition) bool {
	for _, cond := range conditions {
		if !cond.Evaluate(e.State) {
			return false
		}
	}
	return true
}

// GetState returns a copy of the current narrative state, useful for saving.
func (e *Engine) GetState() *State {
	// TODO: Return a deep copy to prevent external modification
	return e.State
}

// SetState loads a new narrative state, useful for loading games.
func (e *Engine) SetState(newState *State) {
	// TODO: Validate the newState (e.g., current node ID must exist)
	e.State = newState
}
