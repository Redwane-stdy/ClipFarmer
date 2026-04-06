package pipeline

// EditRecipe defines the complete editing treatment for a clip based on event type.
type EditRecipe struct {
	// Cutting parameters
	PreRoll     float64
	PostRoll    float64
	MinDuration float64
	MaxDuration float64

	// Speed
	SpeedFactor  float64 // base speed multiplier (1.0 = normal)
	SlowMoStart  float64 // relative time to start slow-mo (-1 = disabled)
	SlowMoEnd    float64 // relative time to end slow-mo
	SlowMoFactor float64 // speed during slow-mo (0.5 = half speed)

	// Visual effects
	AddVignette    bool
	VignetteAngle  string  // FFmpeg vignette parameter, e.g. "PI/4"
	AddZoom        bool
	ZoomFactor     float64 // 1.3 = 30% zoom
	ZoomDuration   float64
	AddShake       bool
	ShakeIntensity float64 // pixels of displacement
	ShakeDuration  float64
	AddFlash       bool
	FlashDuration  float64
	AddGreyscale   bool
	GreyscaleDur   float64
	AddSkullOverlay bool
	BrightnessBoost float64 // 0 = none, 0.08 = 8% brighter

	// Audio
	SfxCategory string  // subfolder in sfx dir: "bass", "impact", "crowd"
	SfxVolume   float64
	MusicVolume float64
	OrigVolume  float64

	// Beat alignment
	AlignTo string // "drop", "downbeat", "beat", "none"
}

// DefaultRecipes returns the edit recipe for each event type.
func DefaultRecipes() map[EventType]EditRecipe {
	return map[EventType]EditRecipe{
		EventGoal: {
			PreRoll: 3.0, PostRoll: 8.0,
			MinDuration: 15.0, MaxDuration: 30.0,
			SpeedFactor: 1.05, SlowMoStart: -1,
			AddVignette: true, VignetteAngle: "PI/4",
			AddZoom: true, ZoomFactor: 1.3, ZoomDuration: 0.5,
			AddShake: true, ShakeIntensity: 8.0, ShakeDuration: 0.4,
			AddFlash: true, FlashDuration: 0.15,
			AddGreyscale: true, GreyscaleDur: 0.4,
			AddSkullOverlay: true,
			BrightnessBoost: 0.0,
			SfxCategory: "bass", SfxVolume: 0.9,
			MusicVolume: 0.30, OrigVolume: 0.08,
			AlignTo: "drop",
		},
		EventMissSave: {
			PreRoll: 4.0, PostRoll: 3.0,
			MinDuration: 10.0, MaxDuration: 20.0,
			SpeedFactor: 1.0, SlowMoStart: 2.0, SlowMoEnd: 5.0, SlowMoFactor: 0.5,
			AddVignette: true, VignetteAngle: "PI/5",
			AddZoom: false, AddShake: false, AddFlash: false,
			AddGreyscale: false, AddSkullOverlay: false,
			BrightnessBoost: 0.0,
			SfxCategory: "bass", SfxVolume: 0.7,
			MusicVolume: 0.35, OrigVolume: 0.06,
			AlignTo: "drop",
		},
		EventFoulCard: {
			PreRoll: 2.0, PostRoll: 4.0,
			MinDuration: 8.0, MaxDuration: 18.0,
			SpeedFactor: 1.15, SlowMoStart: -1,
			AddVignette: true, VignetteAngle: "PI/4",
			AddZoom: false, AddShake: false,
			AddFlash: true, FlashDuration: 0.1,
			AddGreyscale: false, AddSkullOverlay: false,
			BrightnessBoost: 0.0,
			SfxCategory: "impact", SfxVolume: 0.85,
			MusicVolume: 0.25, OrigVolume: 0.10,
			AlignTo: "downbeat",
		},
		EventCelebration: {
			PreRoll: 1.0, PostRoll: 6.0,
			MinDuration: 8.0, MaxDuration: 20.0,
			SpeedFactor: 1.0, SlowMoStart: -1,
			AddVignette: false,
			AddZoom: false, AddShake: false, AddFlash: false,
			AddGreyscale: false, AddSkullOverlay: false,
			BrightnessBoost: 0.08,
			SfxCategory: "crowd", SfxVolume: 0.6,
			MusicVolume: 0.20, OrigVolume: 0.15,
			AlignTo: "beat",
		},
		EventHighlight: {
			PreRoll: 2.0, PostRoll: 4.0,
			MinDuration: 10.0, MaxDuration: 25.0,
			SpeedFactor: 1.1, SlowMoStart: -1,
			AddVignette: true, VignetteAngle: "PI/5",
			AddZoom: false, AddShake: false, AddFlash: false,
			AddGreyscale: true, GreyscaleDur: 0.4,
			AddSkullOverlay: true,
			BrightnessBoost: 0.0,
			SfxCategory: "bass", SfxVolume: 0.8,
			MusicVolume: 0.25, OrigVolume: 0.05,
			AlignTo: "downbeat",
		},
	}
}
