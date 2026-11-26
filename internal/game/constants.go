package game

const (
	ScreenWidth  = 400
	ScreenHeight = 280
	TileSize     = 16
	TPS          = 60

	// Player physics tuned for responsive 60 TPS platforming.
	WalkMaxSpeed = 2.2
	RunMaxSpeed  = 3.4
	GroundAccel  = 0.18
	RunAccel     = 0.24
	AirAccel     = 0.14
	GroundDecel  = 0.16
	SkidDecel    = 0.34

	JumpVelocity     = -6.3
	HoldJumpGravity  = 0.22
	NormalGravity    = 0.36
	ReleaseJumpGrav  = 0.52
	MaxFallSpeed     = 6.8
	StompBounceVel   = -4.3
	StompHoldVel     = -5.8

	CoyoteFrames     = 6
	JumpBufferFrames = 6
	HurtInvulnFrames = 120
	StarFrames       = 600
	MaxFireballs     = 2
)

// Rect is an axis-aligned bounding box in world pixel coordinates.
type Rect struct {
	X, Y, W, H float64
}

func (r Rect) Intersects(o Rect) bool {
	return r.X < o.X+o.W && r.X+r.W > o.X && r.Y < o.Y+o.H && r.Y+r.H > o.Y
}

// RowToY converts a 1-based row-from-bottom tile coordinate to world top-left Y pixel.
// Row 1 is the bottom floor row (y = ScreenHeight - 16), Row 3 is standing on ground.
func RowToY(row float64) float64 {
	return float64(ScreenHeight) - row*float64(TileSize)
}

// ColToX converts a tile column to world X pixel.
func ColToX(col float64) float64 {
	return col * float64(TileSize)
}
