package testconfig

import "go.mongodb.org/mongo-driver/bson/primitive"

var defaultTrackNames = []string{"Frontend", "Backend", "Fullstack", "Data"}

var defaultAIVoiceSeeds = []struct {
	Name string
	URL  string
}{
	{Name: "Calm", URL: ""},
	{Name: "Clarity", URL: ""},
	{Name: "Focused", URL: ""},
	{Name: "Balanced", URL: ""},
	{Name: "Precise", URL: ""},
}

var defaultScoringAgendaSeeds = []struct {
	Agenda      string
	Description string
}{
	{
		Agenda:      "Balanced evaluation",
		Description: "Broad signal across correctness, quality, and communication.",
	},
	{
		Agenda:      "Execution speed",
		Description: "Emphasize delivery pace and correctness under time pressure.",
	},
	{
		Agenda:      "Product thinking",
		Description: "Prioritize user impact, tradeoffs, and scope awareness.",
	},
	{
		Agenda:      "Systems reliability",
		Description: "Focus on resilience, observability, and failure modes.",
	},
	{
		Agenda:      "Analytical depth",
		Description: "Reward hypothesis, validation, and reasoning clarity.",
	},
}

var defaultScoringCriteriaSeeds = []struct {
	Name        string
	Description string
}{
	{
		Name:        "Code correctness",
		Description: "Does the solution work and pass expected cases?",
	},
	{
		Name:        "Code quality",
		Description: "Readability, structure, and maintainability.",
	},
	{
		Name:        "Communication",
		Description: "Clarity when explaining tradeoffs and steps.",
	},
	{
		Name:        "Problem solving",
		Description: "Approach selection and reasoning under constraints.",
	},
	{
		Name:        "Critical thinking",
		Description: "Edge case awareness and validation habits.",
	},
	{
		Name:        "Efficiency",
		Description: "Time and space complexity awareness.",
	},
	{
		Name:        "Testing discipline",
		Description: "Use of tests or validation strategies.",
	},
	{
		Name:        "System design",
		Description: "Architecture choices and scalability thinking.",
	},
	{
		Name:        "Debugging",
		Description: "Ability to diagnose issues quickly.",
	},
	{
		Name:        "Edge cases",
		Description: "Coverage of tricky inputs and constraints.",
	},
	{
		Name:        "Tradeoff analysis",
		Description: "Weighing options with clear reasoning.",
	},
}

func DefaultConfig(workspaceID primitive.ObjectID) *TestConfig {
	tracks := make([]TrackOption, 0, len(defaultTrackNames))
	for _, name := range defaultTrackNames {
		tracks = append(tracks, TrackOption{
			ID:   primitive.NewObjectID(),
			Name: name,
		})
	}

	voices := make([]AIVoiceOption, 0, len(defaultAIVoiceSeeds))
	for _, seed := range defaultAIVoiceSeeds {
		voices = append(voices, AIVoiceOption{
			ID:   primitive.NewObjectID(),
			Name: seed.Name,
			URL:  seed.URL,
		})
	}

	agendas := make([]ScoringAgendaOption, 0, len(defaultScoringAgendaSeeds))
	for _, seed := range defaultScoringAgendaSeeds {
		agendas = append(agendas, ScoringAgendaOption{
			ID:          primitive.NewObjectID(),
			Agenda:      seed.Agenda,
			Description: seed.Description,
		})
	}

	criteria := make([]ScoringCriteriaOption, 0, len(defaultScoringCriteriaSeeds))
	for _, seed := range defaultScoringCriteriaSeeds {
		criteria = append(criteria, ScoringCriteriaOption{
			ID:          primitive.NewObjectID(),
			Name:        seed.Name,
			Description: seed.Description,
		})
	}

	return &TestConfig{
		WorkspaceID:     workspaceID,
		Tracks:          tracks,
		AIVoices:        voices,
		ScoringAgendas:  agendas,
		ScoringCriteria: criteria,
	}
}
