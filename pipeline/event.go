package pipeline

// EventType classifies a detected football moment.
type EventType string

const (
	EventGoal        EventType = "goal"
	EventMissSave    EventType = "miss_save"
	EventFoulCard    EventType = "foul_card"
	EventCelebration EventType = "celebration"
	EventHighlight   EventType = "highlight"
)

// FootballEvent is a detected event from the football_detect.py script.
type FootballEvent struct {
	Time        float64   `json:"time"`
	EndTime     float64   `json:"end_time"`
	Duration    float64   `json:"duration"`
	Type        EventType `json:"type"`
	Confidence  float64   `json:"confidence"`
	CrowdEnergy float64   `json:"crowd_energy"`
	ScoreBefore string    `json:"score_before"`
	ScoreAfter  string    `json:"score_after"`
	SceneCuts   []float64 `json:"scene_cuts"`
}

// FootballDetectResult is the top-level JSON output from football_detect.py.
type FootballDetectResult struct {
	Events        []FootballEvent `json:"events"`
	VideoDuration float64         `json:"video_duration"`
}

// MusicStructure holds the output from music_analysis.py.
type MusicStructure struct {
	BPM           float64        `json:"bpm"`
	TimeSignature int            `json:"time_signature"`
	Beats         []float64      `json:"beats"`
	Downbeats     []float64      `json:"downbeats"`
	Drops         []MusicDrop    `json:"drops"`
	Buildups      []MusicRange   `json:"buildups"`
	Sections      []MusicSection `json:"sections"`
	Duration      float64        `json:"duration"`
}

// MusicDrop represents a detected musical drop point.
type MusicDrop struct {
	Time         float64 `json:"time"`
	Intensity    float64 `json:"intensity"`
	BuildupStart float64 `json:"buildup_start"`
}

// MusicRange represents a time range in the music (buildup, breakdown).
type MusicRange struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// MusicSection represents a structural section of the music.
type MusicSection struct {
	Start  float64 `json:"start"`
	End    float64 `json:"end"`
	Type   string  `json:"type"`
	Energy float64 `json:"energy"`
}
