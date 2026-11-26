package save

// State is a clean, engine-independent JSON snapshot of game progress.
// Unlike the original Java Serializable approach, no UI/rendering objects are serialized.
type State struct {
	Stage      int     `json:"stage"`
	Score      int     `json:"score"`
	HighScore  int     `json:"high_score"`
	Coins      int     `json:"coins"`
	Lives      int     `json:"lives"`
	TimeLeft   float64 `json:"time_left"`
	PlayerX    float64 `json:"player_x"`
	PlayerY    float64 `json:"player_y"`
	PowerState int     `json:"power_state"` // 0=Small, 1=Super, 2=Fire
	CameraX    float64 `json:"camera_x"`
	CameraLock bool    `json:"camera_lock"`
	UsedBlocks []string `json:"used_blocks,omitempty"`
	Broken     []string `json:"broken_blocks,omitempty"`
	TakenCoins []string `json:"taken_coins,omitempty"`
}
