# Conditional Narrative Engine (Go)

`conditional-narrative-engine` is a Go library designed to simplify the creation of dynamic, branching narrative flows and dialogue systems in games. It provides robust tools to define dialogue choices, apply conditional logic to story paths, and trigger in-game events based on player decisions, enabling complex interactive storytelling experiences.

## Features

*   **Node-based design**: Define dialogue and choices with branching paths.
*   **Conditional logic**: Apply arbitrary user-defined conditions to influence story and quest progression.
*   **Event triggering**: Execute custom events upon choice selection (e.g., inventory updates, quest state changes).
*   **Persistable state**: Designed to support saving and loading of narrative progress.

## Installation

To use this library in your Go project, you can install it using `go get`:

```bash
go get github.com/yourusername/conditional-narrative-engine
cd github.com/yourusername/conditional-narrative-engine
go mod tidy
```

Replace `github.com/yourusername` with the actual module path once published.

## Usage Example

Below is a basic example demonstrating how to define a simple narrative flow, add it to the engine, and simulate making a choice.

```go
package main

import (
	"fmt"
	"github.com/yourusername/conditional-narrative-engine/narrative"
)

func main() {
	// Create a new narrative engine
	engine := narrative.NewEngine()

	// Define some game state variables
	gameState := make(map[string]interface{})
	gameState["hasSword"] = false
	gameState["gold"] = 10

	// Define narrative nodes and choices
	startNode := narrative.Node{
		ID:   "start",
		Text: "You stand at a crossroads. A path leads to a dark cave, another to a bustling village.",
		Choices: []narrative.Choice{
			{
				Text:       "Enter the dark cave.",
				NextNodeID: "cave_entrance",
			},
			{
				Text:       "Head to the village.",
				NextNodeID: "village_gate",
			},
		},
	}

	caveEntranceNode := narrative.Node{
		ID:   "cave_entrance",
		Text: "The cave is dark and foreboding. You hear growling.",
		Choices: []narrative.Choice{
			{
				Text:       "Proceed deeper.",
				NextNodeID: "deep_cave",
				Conditions: []narrative.Condition{
					func(gs map[string]interface{}) bool { return gs["hasSword"].(bool) },
				},
			},
			{
				Text:       "Flee the cave.",
				NextNodeID: "start",
			},
		},
	}

	villageGateNode := narrative.Node{
		ID:   "village_gate",
		Text: "You arrive at the village gate. A guard asks for a toll of 5 gold.",
		Choices: []narrative.Choice{
			{
				Text:       "Pay the toll (5 gold).",
				NextNodeID: "village_square",
				Conditions: []narrative.Condition{
					func(gs map[string]interface{}) bool { return gs["gold"].(int) >= 5 },
				},
				Events: []narrative.Event{
					func(gs map[string]interface{}) { gs["gold"] = gs["gold"].(int) - 5 },
				},
			},
			{
				Text:       "Turn back.",
				NextNodeID: "start",
			},
		},
	}

	// Add nodes to the engine
	engine.AddNode(startNode)
	engine.AddNode(caveEntranceNode)
	engine.AddNode(villageGateNode)

	// Start the narrative
	fmt.Println("--- Starting Narrative ---")
	engine.StartNarrative("start", gameState)

	// Simulate choices
	fmt.Printf("Current State: %v\n", gameState)
	fmt.Printf("Current Node: %s\n", engine.GetCurrentNode().Text)

	fmt.Println("Making choice 1: Head to village")
	engine.Choose(1) // Head to village (index 1)
	fmt.Printf("Current State: %v\n", gameState)
	fmt.Printf("Current Node: %s\n", engine.GetCurrentNode().Text)

	fmt.Println("Making choice 0: Pay the toll")
	engine.Choose(0) // Pay the toll (index 0)
	fmt.Printf("Current State: %v\n", gameState)
	fmt.Printf("Current Node: %s\n", engine.GetCurrentNode().Text)

	fmt.Println("--- Narrative End (for example) ---")
}
```

To run this example:

```bash
go run main.go
```