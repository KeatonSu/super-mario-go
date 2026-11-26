package game

// Camera tracks the horizontal viewport over the stage and supports locking inside secret rooms.
type Camera struct {
	X      float64
	MaxX   float64
	Locked bool
}

func NewCamera(mainMaxCol int) *Camera {
	maxX := float64((mainMaxCol+1)*TileSize - ScreenWidth)
	if maxX < 0 {
		maxX = 0
	}
	return &Camera{MaxX: maxX}
}

// Follow smoothly tracks targetX while clamping inside main stage bounds unless locked.
func (c *Camera) Follow(targetX float64) {
	if c.Locked {
		return
	}
	desired := targetX - float64(ScreenWidth)*0.42
	if desired < 0 {
		desired = 0
	}
	if desired > c.MaxX {
		desired = c.MaxX
	}
	// Smooth approach with crisp responsiveness.
	diff := desired - c.X
	if diff > -0.5 && diff < 0.5 {
		c.X = desired
	} else {
		c.X += diff * 0.22
	}
}

// Snap immediately moves the camera to x (used for respawns, warps, and save loading).
func (c *Camera) Snap(x float64, lock bool) {
	c.Locked = lock
	if !lock {
		if x < 0 {
			x = 0
		}
		if x > c.MaxX {
			x = c.MaxX
		}
	}
	c.X = x
}
