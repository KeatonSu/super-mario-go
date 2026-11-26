package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/KeatonSu/super-mario-go/internal/asset"
)

type PowerState int

const (
	PowerSmall PowerState = iota
	PowerSuper
	PowerFire
)

// Player holds Mario's physics, animation, and power-up state.
type Player struct {
	X, Y         float64
	VX, VY       float64
	W, H         float64
	FacingRight  bool
	OnGround     bool
	Power        PowerState
	CoyoteTimer  int
	JumpBuffer   int
	InvulnTimer  int
	StarTimer    int
	FireCooldown int
	AnimTick     int
	WalkFrame    int
	Dead         bool
	DeathTimer   int
	Hidden       bool
}

func NewPlayer(col, row float64, power PowerState) *Player {
	h := 16.0
	if power != PowerSmall {
		h = 24.0
	}
	y := RowToY(row)
	if power != PowerSmall {
		y -= 8
	}
	return &Player{
		X:           ColToX(col),
		Y:           y,
		W:           14,
		H:           h,
		FacingRight: true,
		Power:       power,
	}
}

// Bounds returns Mario's tight collision box (slightly inset horizontally for fair platforming).
func (p *Player) Bounds() Rect {
	return Rect{X: p.X + 1, Y: p.Y, W: p.W, H: p.H}
}

// SetPower upgrades or downgrades Mario while keeping his feet planted.
func (p *Player) SetPower(next PowerState) {
	oldH := p.H
	p.Power = next
	if next == PowerSmall {
		p.H = 16
	} else {
		p.H = 24
	}
	p.Y += oldH - p.H
}

func (p *Player) TriggerDeath() {
	if p.Dead {
		return
	}
	p.Dead = true
	p.VX = 0
	p.VY = -5.6
	p.DeathTimer = 95
	p.StarTimer = 0
	p.InvulnTimer = 0
}

func (p *Player) UpdateDeath() bool {
	p.Y += p.VY
	p.VY += 0.25
	p.DeathTimer--
	return p.DeathTimer <= 0
}

func (p *Player) Update(w *World, in InputState) {
	if p.Dead {
		return
	}
	p.AnimTick++

	if p.InvulnTimer > 0 {
		p.InvulnTimer--
	}
	if p.StarTimer > 0 {
		p.StarTimer--
		if p.StarTimer == 0 && w.Audio != nil {
			w.Audio.PlayBGM(w.Level.BGM)
		}
	}
	if p.FireCooldown > 0 {
		p.FireCooldown--
	}

	// Horizontal movement with acceleration, friction, and turn skid.
	maxSpd := WalkMaxSpeed
	accel := GroundAccel
	if in.RunHeld {
		maxSpd = RunMaxSpeed
		accel = RunAccel
	}
	if !p.OnGround {
		accel = AirAccel
	}

	if in.Right && !in.Left {
		p.FacingRight = true
		if p.VX < 0 && p.OnGround {
			p.VX += SkidDecel
		} else {
			p.VX += accel
		}
		if p.VX > maxSpd {
			p.VX = maxSpd
		}
	} else if in.Left && !in.Right {
		p.FacingRight = false
		if p.VX > 0 && p.OnGround {
			p.VX -= SkidDecel
		} else {
			p.VX -= accel
		}
		if p.VX < -maxSpd {
			p.VX = -maxSpd
		}
	} else if p.OnGround {
		if math.Abs(p.VX) <= GroundDecel {
			p.VX = 0
		} else if p.VX > 0 {
			p.VX -= GroundDecel
		} else {
			p.VX += GroundDecel
		}
	}

	// Coyote time & jump buffering for crisp platforming feel.
	if p.OnGround {
		p.CoyoteTimer = CoyoteFrames
	} else if p.CoyoteTimer > 0 {
		p.CoyoteTimer--
	}
	if in.JumpPressed {
		p.JumpBuffer = JumpBufferFrames
	} else if p.JumpBuffer > 0 {
		p.JumpBuffer--
	}

	if p.JumpBuffer > 0 && p.CoyoteTimer > 0 {
		p.VY = JumpVelocity
		p.OnGround = false
		p.CoyoteTimer = 0
		p.JumpBuffer = 0
		if w.Audio != nil {
			w.Audio.PlaySFX("jump")
		}
	}

	// Fireball shooting for Fire Mario.
	if in.FirePressed && p.Power == PowerFire && p.FireCooldown == 0 && w.ActiveFireballCount() < MaxFireballs {
		fx := p.X + p.W
		if !p.FacingRight {
			fx = p.X - 6
		}
		w.Fireballs = append(w.Fireballs, NewFireball(fx, p.Y+6, p.FacingRight))
		p.FireCooldown = 14
		if w.Audio != nil {
			w.Audio.PlaySFX("jump")
		}
	}

	// Variable jump height gravity.
	grav := NormalGravity
	if p.VY < 0 {
		if in.JumpHeld {
			grav = HoldJumpGravity
		} else {
			grav = ReleaseJumpGrav
		}
	}
	p.VY += grav
	if p.VY > MaxFallSpeed {
		p.VY = MaxFallSpeed
	}

	// Horizontal axis move + solid resolution.
	p.X += p.VX
	if p.X < 0 {
		p.X = 0
		p.VX = 0
	}
	maxWorldX := float64(w.Level.WidthCols*TileSize) - p.W - 2
	if !w.Camera.Locked {
		mainLimit := float64((w.Level.MainMaxCol+1)*TileSize) - p.W - 2
		if mainLimit < maxWorldX {
			maxWorldX = mainLimit
		}
	}
	if p.X > maxWorldX {
		p.X = maxWorldX
		p.VX = 0
	}

	if hit, rect := w.CollidesSolid(p.Bounds()); hit {
		if p.VX > 0 {
			p.X = rect.X - p.W - 1
		} else if p.VX < 0 {
			p.X = rect.X + rect.W - 1
		}
		p.VX = 0
	}

	// Vertical axis move + solid/one-way resolution.
	prevBottom := p.Y + p.H
	p.Y += p.VY
	if p.Y < 0 {
		p.Y = 0
		if p.VY < 0 {
			p.VY = 0
		}
	}

	p.OnGround = false
	if p.VY >= 0 {
		// Check solid tiles + pipes first.
		if hit, rect := w.CollidesSolid(p.Bounds()); hit {
			p.Y = rect.Y - p.H
			p.VY = 0
			p.OnGround = true
		} else if hit, platY := w.CollidesOneWay(p.Bounds(), prevBottom); hit {
			// Land on one-way floating platform only when descending from above.
			p.Y = platY - p.H
			p.VY = 0
			p.OnGround = true
		}
	} else {
		// Moving upward: check ceiling tiles & trigger question/brick hits.
		if hit, rect, hitTile := w.CollidesSolidWithTile(p.Bounds()); hit {
			// Corner nudge: if barely clipping the edge (<= 4px), gently slide around it.
			playerLeft := p.X + 1
			playerRight := playerLeft + p.W
			nudged := false
			if playerRight-rect.X <= 4 && playerLeft < rect.X {
				testX := rect.X - p.W - 1
				if ok, _ := w.CollidesSolid(Rect{X: testX + 1, Y: p.Y, W: p.W, H: p.H}); !ok {
					p.X = testX
					nudged = true
				}
			} else if rect.X+rect.W-playerLeft <= 4 && playerRight > rect.X+rect.W {
				testX := rect.X + rect.W - 1
				if ok, _ := w.CollidesSolid(Rect{X: testX + 1, Y: p.Y, W: p.W, H: p.H}); !ok {
					p.X = testX
					nudged = true
				}
			}

			if !nudged {
				p.Y = rect.Y + rect.H
				p.VY = 0
				if hitTile != nil {
					w.HitBlockFromBelow(hitTile)
				}
			}
		}
	}

	// Update walk cycle animation.
	if p.OnGround && math.Abs(p.VX) > 0.25 {
		stepRate := 7
		if math.Abs(p.VX) > 2.4 {
			stepRate = 4
		}
		if p.AnimTick%stepRate == 0 {
			p.WalkFrame = (p.WalkFrame + 1) % 3
		}
	} else {
		p.WalkFrame = 0
	}
}

func (p *Player) Draw(screen *ebiten.Image, assets *asset.Manager, camX float64) {
	if p.Hidden {
		return
	}
	// Blink while hurt-invulnerable.
	if p.InvulnTimer > 0 && (p.InvulnTimer/4)%2 == 0 {
		return
	}

	var spriteKey string
	switch {
	case p.Dead:
		spriteKey = "marioDead"
	case !p.OnGround:
		if p.FacingRight {
			spriteKey = "jump_right"
		} else {
			spriteKey = "jump_left"
		}
	case math.Abs(p.VX) > 0.25:
		if p.FacingRight {
			keys := []string{"marioWalkRight1", "marioWalkRight2", "marioWalkRight3"}
			spriteKey = keys[p.WalkFrame%3]
		} else {
			keys := []string{"marioWalkLeft1", "marioWalkLeft2", "marioWalkLeft3"}
			spriteKey = keys[p.WalkFrame%3]
		}
	default:
		if p.FacingRight {
			spriteKey = "marioRight"
		} else {
			spriteKey = "marioLeft"
		}
	}

	img := assets.Get(spriteKey)
	if img == nil {
		return
	}

	op := &ebiten.DrawImageOptions{}
	scaleY := 1.0
	if p.Power != PowerSmall && !p.Dead {
		scaleY = 1.5 // 16px sprite cleanly scaled to 24px tall Super/Fire Mario
	}
	op.GeoM.Scale(1, scaleY)
	op.GeoM.Translate(p.X-camX, p.Y)

	if p.StarTimer > 0 {
		// Rainbow star invincibility flash.
		switch (p.AnimTick / 3) % 4 {
		case 0:
			op.ColorScale.Scale(1.3, 0.7, 0.7, 1)
		case 1:
			op.ColorScale.Scale(0.7, 1.3, 0.8, 1)
		case 2:
			op.ColorScale.Scale(0.7, 0.9, 1.4, 1)
		case 3:
			op.ColorScale.Scale(1.4, 1.3, 0.5, 1)
		}
	} else if p.Power == PowerFire {
		// Classic bright red/gold Fire Mario tint.
		op.ColorScale.Scale(1.35, 1.05, 0.85, 1)
	}

	screen.DrawImage(img, op)
}
