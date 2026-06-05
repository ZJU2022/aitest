package export

// Bundle matches Nuwa scene export JSON (data.json structure).
type Bundle struct {
	ScenarioList      []Scenario      `json:"ScenarioList"`
	VariableGroupList []VariableGroup `json:"VariableGroupList"`
	FileList          []any           `json:"FileList"`
}

type Scenario struct {
	UUID      string     `json:"UUID"`
	Name      string     `json:"Name"`
	ProductID string     `json:"ProductID"`
	Type      string     `json:"Type"`
	Priority  string     `json:"Priority"`
	Stepper   []Step     `json:"Stepper"`
	Variable  []Variable `json:"Variable,omitempty"`
}

type VariableGroup struct {
	UUID              string     `json:"UUID"`
	Name              string     `json:"Name"`
	ScenarioUUID      string     `json:"ScenarioUUID"`
	VariableGroupType any        `json:"VariableGroupType"`
	Variable          []Variable `json:"Variable"`
}

type Variable struct {
	Name        string `json:"Name"`
	Type        any    `json:"Type"`
	Value       any    `json:"Value"`
	Description string `json:"Description,omitempty"`
}

// Step is a union of http / sql / if / for controllers.
type Step map[string]any
