package narrative

import (
	"fmt"
)

// NodeID is a unique identifier for a narrative node.
type NodeID string

// Condition defines a function that takes the current game state
// and returns true if the condition is met, allowing a choice to be available.
type Condition func(gameState map[string]interface{}) bool

// Event defines a function that takes the current game state
// and modifies it, triggered upon a choice selection.
type Event func(gameState map[string]interface{})

// Choice represents a player's option at a given narrative node.
type Choice struct {
	Text       string      // The text displayed for this choice.
	NextNodeID NodeID      // The ID of the node to transition to if this choice is made.
	Conditions []Condition // A list of conditions that must all be true for this choice to be available.
	Events     []Event     // A list of events to execute if this choice is made.
}

// Node represents a point in the narrative with text and available choices.
type Node struct {
	ID      NodeID   // Unique identifier for this node.
	Text    string   // The narrative text displayed at this node.
	Choices []Choice // The list of choices available from this node.
}

// Engine manages the narrative flow, current state, and node definitions.
type Engine struct {
	nodes       map[NodeID]Node
	currentNode NodeID
	gameState   map[string]interface{}
}

// NewEngine creates and returns a new initialized Narrative Engine.
func NewEngine() *Engine {
	return &Engine{
		nodes:       make(map[NodeID]Node),
		currentNode: "", // No node selected initially
		gameState:   make(map[string]interface{}),
	}
}

// AddNode adds a new narrative node to the engine.
// It returns an error if a node with the same ID already exists.
func (e *Engine) AddNode(node Node) error {
	if _, exists := e.nodes[node.ID]; exists {
		return fmt.Errorf("node with ID '%s' already exists", node.ID)
	}
	e.nodes[node.ID] = node
	return nil
}

// StartNarrative initializes the narrative at a given starting node
// with an initial game state.
// Returns an error if the startNodeID does not exist.
func (e *Engine) StartNarrative(startNodeID NodeID, initialGameState map[string]interface{}) error {
	if _, exists := e.nodes[startNodeID]; !exists {
		return fmt.Errorf("start node with ID '%s' not found", startNodeID)
	}
	e.currentNode = startNodeID
	e.gameState = initialGameState
	return nil
}

// GetCurrentNode returns the current narrative node.
// Returns an empty Node if no node is currently active.
func (e *Engine) GetCurrentNode() Node {
	if e.currentNode == "" {
		return Node{}
	}
	return e.nodes[e.currentNode]
}

// GetValidChoices returns the list of choices for the current node that satisfy
// all their defined conditions based on the current game state.
func (e *Engine) GetValidChoices() []Choice {
	current := e.GetCurrentNode()
	if current.ID == "" {
		return nil // No active node
	}

	var validChoices []Choice
	for _, choice := range current.Choices {
		isValid := true
		for _, condition := range choice.Conditions {
			if !condition(e.gameState) {
				isValid = false
				break
			}
		}
		if isValid {
			validChoices = append(validChoices, choice)
		}
	}
	return validChoices
}

// Choose processes the selected choice by its index from the list of *valid* choices.
// It applies the choice's events and transitions the narrative to the next node.
// Returns an error if the choice index is out of bounds for valid choices.
func (e *Engine) Choose(choiceIndex int) error {
	validChoices := e.GetValidChoices()

	if choiceIndex < 0 || choiceIndex >= len(validChoices) {
		return fmt.Errorf("invalid choice index: %d. Only %d valid choices available", choiceIndex, len(validChoices))
	}

	chosen := validChoices[choiceIndex]

	// Execute events associated with the choice
	for _, event := range chosen.Events {
		event(e.gameState)
	}

	// Transition to the next node
	e.currentNode = chosen.NextNodeID

	return nil
}

// GetGameState returns a copy of the current game state map.
func (e *Engine) GetGameState() map[string]interface{} {
	// Return a copy to prevent external modification of the internal state without going through events.
	copyState := make(map[string]interface{}, len(e.gameState))
	for k, v := range e.gameState {
		copyState[k] = v
	}
	return copyState
}
