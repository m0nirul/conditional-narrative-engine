package narrative

import "fmt"

// Engine manages the narrative flow.
type Engine struct {
	nodes   map[string]Node
	current Node
}

// NewEngine creates a new narrative engine.
func NewEngine(nodes []Node, startNodeID string) (*Engine, error) {
	nodeMap := make(map[string]Node)
	for _, node := range nodes {
		nodeMap[node.ID] = node
	}

	startNode, ok := nodeMap[startNodeID]
	if !ok {
		return nil, fmt.Errorf("start node '%s' not found", startNodeID)
	}

	return &Engine{
		nodes:   nodeMap,
		current: startNode,
	}, nil
}

// GetCurrentNode returns the current narrative node.
func (e *Engine) GetCurrentNode() Node {
	return e.current
}

// Choose attempts to select a choice, advance the narrative, and returns any triggered events.
// It returns the new current Node, a slice of triggered Events, and an error if selection fails.
func (e *Engine) Choose(choiceID string) (Node, []Event, error) {
	for _, choice := range e.current.Choices {
		if choice.ID == choiceID {
			// In a future commit, condition evaluation will go here.
			// For now, assume conditions are met or not present.

			nextNode, ok := e.nodes[choice.NextNodeID]
			if !ok {
				return Node{}, nil, fmt.Errorf("next node '%s' for choice '%s' not found", choice.NextNodeID, choiceID)
			}
			e.current = nextNode
			return e.current, choice.Events, nil // Return the new node and triggered events
		}
	}
	return Node{}, nil, fmt.Errorf("choice '%s' not found in current node '%s'", choiceID, e.current.ID)
}
