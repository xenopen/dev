package main

type Guide struct {
	ID          int64  `json:"id"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	TitleJa     string `json:"title_ja,omitempty"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Difficulty  string `json:"difficulty"`
	UnlockReq   string `json:"unlock_req,omitempty"`
	HpTotal     string `json:"hp_total,omitempty"`
	TimeLimit   string `json:"time_limit,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

type Phase struct {
	ID        int64  `json:"id"`
	GuideID   int64  `json:"guide_id"`
	Name      string `json:"name"`
	HpRange   string `json:"hp_range"`
	SortOrder int    `json:"sort_order"`
	Summary   string `json:"summary,omitempty"`
}

type ActionStep struct {
	ID             int64  `json:"id"`
	PhaseID        int64  `json:"phase_id"`
	TriggerLabel   string `json:"trigger_label"`
	OmenName       string `json:"omen_name,omitempty"`
	ClearCondition string `json:"clear_condition"`
	PlayerAction   string `json:"player_action"`
	Notes          string `json:"notes,omitempty"`
	IsCritical     bool   `json:"is_critical"`
	SortOrder      int    `json:"sort_order"`
}

type PrepItem struct {
	ID          int64  `json:"id"`
	GuideID     int64  `json:"guide_id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	SortOrder   int    `json:"sort_order"`
}

type GuideDetail struct {
	Guide      Guide        `json:"guide"`
	Phases     []Phase      `json:"phases"`
	Steps      []ActionStep `json:"steps"`
	PrepItems  []PrepItem   `json:"prep_items"`
}
