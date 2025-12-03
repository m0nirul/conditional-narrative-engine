package narrative

import (
	"fmt"
)

// ConditionFunc defines the signature for a function that evaluates a condition.
// It takes the current narrative state and returns true if the condition is met, false otherwise.
type ConditionFunc func(state map[string]interface{}) bool

// EventHandlerFunc defines the signature for a function that handles an event.
// It takes the current narrative state, allowing modifications.
type EventHandlerFunc func(state map[string]interface{})

// Engine manages the narrative flow and state.
type Engine struct {
	Nodes          map[string]Node
	Conditions     map[string]ConditionFunc
	EventHandlers  map[string]EventHandlerFunc
	CurrentNodeID  string
	State          map[string]interface{}
}

// NewEngine creates and initializes a new narrative engine.
func NewEngine(nodes map[string]Node, initialNodeID string) (*Engine, error) {
	if _, ok := nodes[initialNodeID]; !ok {
		return nil, fmt.Errorf("initial node ID '%s' does not exist", initialNodeID)
	}
	return &Engine{
		Nodes:         nodes,
		Conditions:    make(map[string]ConditionFunc),
		EventHandlers: make(map[string]EventHandlerFunc),
		CurrentNodeID: initialNodeID,
		State:         make(map[string]interface{}),
	}, nil
}

// RegisterCondition registers a named condition function with the engine.
func (e *Engine) RegisterCondition(id string, fn ConditionFunc) {
	e.Conditions[id] = fn
}

// RegisterEventHandler registers a named event handler function with the engine.
func (e *Engine) RegisterEventHandler(id string, fn EventHandlerFunc) {
	e.EventHandlers[id] = fn
}

// GetCurrentNode returns the current node of the narrative.
func (e *Engine) GetCurrentNode() (Node, error) {
	node, ok := e.Nodes[e.CurrentNodeID]
	if !ok {
		return Node{}, fmt.Errorf("current node with ID '%s' not found", e.CurrentNodeID)
	}
	return node, nil
}

// GetAvailableChoices returns the choices from the current node that meet their conditions.
func (e *Engine) GetAvailableChoices() ([]Choice, error) {
	currentNode, err := e.GetCurrentNode()
	if err != nil {
		return nil, fmt.Errorf("could not get current node for choices: %w", err)
	}

	var availableChoices []Choice
	for _, choice := range currentNode.Choices {
		if choice.Condition == "" {
			availableChoices = append(availableChoices, choice)
			continue
		}

		if condFunc, ok := e.Conditions[choice.Condition]; ok {
			if condFunc(e.State) {
				availableChoices = append(availableChoices, choice)
			}
		} else {
			// If a condition is specified but not registered, treat it as unmet for safety.
			// This prevents choices from becoming available unexpectedly due to misconfiguration.
		}
	}
	return availableChoices, nil
}

// Advance progresses the narrative based on the chosen choice ID.
// It validates the choice, triggers associated events, and updates the current node.
func (e *Engine) Advance(choiceID string) error {
	currentNode, err := e.GetCurrentNode()
	if err != nil {
		return fmt.Errorf("could not get current node for advance: %w", err)
	}

	// Find the chosen choice among available choices (which already have conditions met)
	availableChoices, err := e.GetAvailableChoices()
	if err != nil {
		return fmt.Errorf("could not retrieve available choices for advance: %w", err)
	}

	var chosenChoice *Choice
	for _, choice := range availableChoices {
		if choice.ID == choiceID {
			chosenChoice = &choice
			break
		}
	}
	if chosenChoice == nil {
		// The choice ID either doesn't exist for this node, or its condition wasn't met.
		return fmt.Errorf("choice with ID '%s' is not available for current node '%s'", choiceID, currentNode.ID)
	}

	// Trigger events associated with the chosen choice.
	for _, eventID := range chosenChoice.Events {
		if handler, ok := e.EventHandlers[eventID]; ok {
			handler(e.State)
		} else {
			// If an event handler is referenced but not registered, it's a configuration error.
			return fmt.Errorf("unknown event handler '%s' for choice '%s'", eventID, choiceID)
		}
	}

	// Validate that the NextNodeID actually exists in the engine's nodes.
	// A blank NextNodeID signifies a terminal choice where the narrative ends or pauses.
	if chosenChoice.NextNodeID != "" {
		if _, ok := e.Nodes[chosenChoice.NextNodeID]; !ok {
			return fmt.Errorf("next node ID '%s' for choice '%s' does not exist in narrative nodes", chosenChoice.NextNodeID, choiceID)
		}
	}

	// Update the current node ID to progress the narrative.
	e.CurrentNodeID = chosenChoice.NextNodeID

	return nil
}

// GetState returns the current persistable narrative state.
func (e *Engine) GetState() NarrativeState {
	return NarrativeState{
		CurrentNodeID: e.CurrentNodeID,
		State:         e.State,
	}
}

// LoadState loads a previously saved narrative state into the engine.
// It validates the current node ID from the loaded state against the engine's nodes.
func (e *Engine) LoadState(state NarrativeState) error {
	if _, ok := e.Nodes[state.CurrentNodeID]; !ok {
		return fmt.Errorf("cannot load state: node with ID '%s' not found in engine's nodes", state.CurrentNodeID)
	}
	e.CurrentNodeID = state.CurrentNodeID
	e.State = state.State
	return nil
}
