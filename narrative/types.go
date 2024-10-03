package narrative

// EventType defines the type of event being triggered.
type EventType string

const (
	// InventoryEvent represents an event related to inventory changes.
	InventoryEvent EventType = "inventory"
	// QuestEvent represents an event related to quest state changes.
	QuestEvent EventType = "quest"
	// DialogueEvent represents an event related to dialogue-specific actions.
	DialogueEvent EventType = "dialogue"
	// GenericEvent for events without a specific predefined type.
	GenericEvent EventType = "generic"
)

// Event represents an action or change triggered by a narrative choice.
type Event struct {
	Type    EventType              `json:"type"`
	Payload map[string]interface{} `json:"payload"`
}

// ConditionType defines the type of condition to be evaluated.
type ConditionType string

const (
	// HasItemCondition checks if the player has a specific item.
	HasItemCondition ConditionType = "has_item"
	// QuestStateCondition checks the state of a quest.
	QuestStateCondition ConditionType = "quest_state"
	// AttributeCondition checks a player attribute (e.g., strength, charisma).
	AttributeCondition ConditionType = "attribute"
)

// Condition represents a requirement that must be met for a choice to be available or a path to open.
type Condition struct {
	Type    ConditionType          `json:"type"`
	Payload map[string]interface{} `json:"payload"`
}

// Choice represents an option a player can select to advance the narrative.
type Choice struct {
	ID         string      `json:"id"`
	Text       string      `json:"text"`
	NextNodeID string      `json:"nextNodeID"`
	Conditions []Condition `json:"conditions"` // Conditions that must be met for this choice to be available
	Events     []Event     `json:"events"`     // Events triggered when this choice is selected
}

// Node represents a point in the narrative flow.
type Node struct {
	ID      string   `json:"id"`
	Text    string   `json:"text"`
	Choices []Choice `json:"choices"`
}
