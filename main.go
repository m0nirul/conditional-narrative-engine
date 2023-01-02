package main

import (
	"fmt"
	"github.com/yourusername/conditional-narrative-engine/narrative"
)

func main() {
	// Create a new narrative engine
	engine := narrative.NewEngine()

	// Define some initial game state variables
	gameState := make(map[string]interface{})
	gameState["hasSword"] = false
	gameState["gold"] = 10

	// --- Define Narrative Nodes ---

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
				Text:       "Proceed deeper (requires sword).",
				NextNodeID: "deep_cave",
				Conditions: []narrative.Condition{
					func(gs map[string]interface{}) bool {
						hasSword, ok := gs["hasSword"].(bool)
						return ok && hasSword
					},
				},
			},
			{
				Text:       "Flee the cave.",
				NextNodeID: "start",
			},
		},
	}

	deepCaveNode := narrative.Node{
		ID:   "deep_cave",
		Text: "You bravely enter the deep cave. It's empty... for now. You find a shiny object!",
		Choices: []narrative.Choice{
			{
				Text:       "Return to the crossroads.",
				NextNodeID: "start",
				Events: []narrative.Event{
					func(gs map[string]interface{}) { gs["foundShinyObject"] = true },
				},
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
					func(gs map[string]interface{}) bool {
						gold, ok := gs["gold"].(int)
						return ok && gold >= 5
					},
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

	villageSquareNode := narrative.Node{
		ID:   "village_square",
		Text: "You are in the bustling village square. A merchant offers a sword for 10 gold.",
		Choices: []narrative.Choice{
			{
				Text:       "Buy the sword (10 gold).",
				NextNodeID: "village_square", // Stay in square after purchase
				Conditions: []narrative.Condition{
					func(gs map[string]interface{}) bool {
						gold, ok := gs["gold"].(int)
						return ok && gold >= 10 && !gs["hasSword"].(bool)
					},
				},
				Events: []narrative.Event{
					func(gs map[string]interface{}) {
						gs["gold"] = gs["gold"].(int) - 10
						gs["hasSword"] = true
					},
				},
			},
			{
				Text:       "Return to the crossroads.",
				NextNodeID: "start",
			},
		},
	}

	// Add nodes to the engine
	engine.AddNode(startNode)
	engine.AddNode(caveEntranceNode)
	engine.AddNode(deepCaveNode)
	engine.AddNode(villageGateNode)
	engine.AddNode(villageSquareNode)

	// --- Simulate Narrative Flow ---

	fmt.Println("--- Starting Narrative ---")
	engine.StartNarrative("start", gameState)

	printCurrentState := func() {
		fmt.Printf("\n===========================\n")
		fmt.Printf("Current State: %v\n", gameState)
		currentNode := engine.GetCurrentNode()
		if currentNode.ID == "" {
			fmt.Println("Narrative ended or no current node.")
			return
		}
		fmt.Printf("Current Node: %s (ID: %s)\n", currentNode.Text, currentNode.ID)
		fmt.Println("Available Choices:")
		validChoices := engine.GetValidChoices()
		if len(validChoices) == 0 {
			fmt.Println("  (No valid choices currently available)")
		}
		for i, choice := range validChoices {
			fmt.Printf("  [%d] %s\n", i, choice.Text)
		}
	}

	printCurrentState()

	fmt.Println("\n--- Choosing 'Head to the village.' ---")
	engine.Choose(1) // Choice 1 from startNode (Head to village)
	printCurrentState()

	fmt.Println("\n--- Choosing 'Pay the toll (5 gold).' ---")
	engine.Choose(0) // Choice 0 from villageGateNode (Pay toll)
	printCurrentState()

	fmt.Println("\n--- Choosing 'Buy the sword (10 gold).' ---")
	engine.Choose(0) // Choice 0 from villageSquareNode (Buy sword)
	printCurrentState()

	fmt.Println("\n--- Choosing 'Return to the crossroads.' ---")
	engine.Choose(1) // Choice 1 from villageSquareNode (Return to crossroads)
	printCurrentState()

	fmt.Println("\n--- Choosing 'Enter the dark cave.' ---")
	engine.Choose(0) // Choice 0 from startNode (Enter dark cave)
	printCurrentState()

	fmt.Println("\n--- Choosing 'Proceed deeper (requires sword).' ---")
	engine.Choose(0) // Choice 0 from caveEntranceNode (Proceed deeper)
	printCurrentState()

	fmt.Println("\n--- Narrative Simulation Complete ---")
}
