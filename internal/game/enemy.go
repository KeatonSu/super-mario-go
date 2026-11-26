package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/KeatonSu/super-mario-go/internal/asset"
)

type EnemyKind string

const (
	EnemyGoomba  EnemyKind = "goomba"
	EnemyPiranha EnemyKind = "piranha"
)

type EnemyState int

const (
	EnemyAlive EnemyState = iota
	EnemySquashed
	EnemyFlipped
	EnemyDead
)

// Enemy represents Goombas (Kuribo) and Pipe Piranha Plants (Pakku).
type Enemy struct {
	Kind      EnemyKind
	State     EnemyState
	X, Y      float64
	VX, VY    float64
	W, H      float64
	Activated bool
	Timer     int
	AnimTick  int

	// Piranha-specific animation fields.
	BaseY        float64 // top surface of the pipe
	PiranhaPhase int     // 0=hidden, 1=rising, 2=exposed, 3=retracting
	PiranhaTimer int
}

func NewGoomba(col, row float64) *Enemy {
	return &Enemy{
		Kind:  EnemyGoomba,
		State: EnemyAlive,
		X:     ColToX(col),
		Y:     RowToY(row),
		VX:    -0.85,
		W:     16,
		H:     16,
	}
}

func NewPiranha(pipeCol, pipeTopRow int) *Enemy {
	baseY := RowToY(float64(pipeTopRow))
	return &Enemy{
		Kind:         EnemyPiranha,
		State:        EnemyAlive,
		X:            ColToX(float64(pipeCol)) + 8, // centered on 32px-wide pipe
		Y:            baseY + 2,                    // starts hidden inside pipe
		W:            16,
		H:            24,
		BaseY:        baseY,
		PiranhaPhase: 0,
		PiranhaTimer: 50,
		Activated:    true,
	}
}

func (e *Enemy) Bounds() Rect {
	if e.Kind == EnemyPiranha {
		// Only the portion protruding above the pipe is hazardous.
		visibleH := e.BaseY - e.Y
		if visibleH < 4 {
			return Rect{X: -9999, Y: -9999, W: 0, H: 0}
		}
		return Rect{X: e.X + 2, Y: e.Y + 2, W: e.W - 4, H: visibleH - 2}
	}
	return Rect{X: e.X + 1, Y: e.Y + 2, W: e.W - 2, H: e.H - 2}
}

func (e *Enemy) Stomp() {
	e.State = EnemySquashed
	e.VX = 0
	e.VY = 0
	e.Timer = 30
}

func (e *Enemy) FlipDefeat(dir float64) {
	e.State = EnemyFlipped
	e.VX = dir * 1.2
	e.VY = -3.8
	e.Timer = 90
}

func (e *Enemy) Update(w *World) {
	if e.State == EnemyDead {
		return
	}
	e.AnimTick++

	if e.State == EnemySquashed {
		e.Timer--
		if e.Timer <= 0 {
			e.State = EnemyDead
		}
		return
	}

	if e.State == EnemyFlipped {
		e.X += e.VX
		e.Y += e.VY
		e.VY += 0.30
		e.Timer--
		if e.Timer <= 0 || e.Y > float64(ScreenHeight)+48 {
			e.State = EnemyDead
		}
		return
	}

	if e.Kind == EnemyPiranha {
		e.updatePiranha(w)
		return
	}

	// Activate Goomba only when approaching the camera (classic SMB rule).
	if !e.Activated {
		if e.X < w.Camera.X+float64(ScreenWidth)+64 && e.X > w.Camera.X-64 {
			e.Activated = true
		} else {
			return
		}
	}

	// Horizontal movement & wall bounce.
	e.X += e.VX
	if e.X < 0 {
		e.X = 0
		e.VX = math.Abs(e.VX)
	}
	if hit, rect := w.CollidesSolid(e.Bounds()); hit {
		if e.VX > 0 {
			e.X = rect.X - e.W + 1
		} else {
			e.X = rect.X + rect.W - 1
		}
		e.VX = -e.VX
	}

	// Gravity & vertical landing.
	e.VY += NormalGravity
	if e.VY > MaxFallSpeed {
		e.VY = MaxFallSpeed
	}
	e.Y += e.VY
	if hit, rect := w.CollidesSolid(e.Bounds()); hit {
		if e.VY > 0 {
			e.Y = rect.Y - e.H
			e.VY = 0
		} else {
			e.Y = rect.Y + rect.H
			e.VY = 0
		}
	}

	if e.Y > float64(ScreenHeight)+48 {
		e.State = EnemyDead
	}
}

func (e *Enemy) updatePiranha(w *World) {
	const riseSpeed = 0.5
	exposedY := e.BaseY - e.H + 2
	hiddenY := e.BaseY + 2

	switch e.PiranhaPhase {
	case 0: // Hidden inside pipe
		e.Y = hiddenY
		// Classic Mario rule: don't emerge if Mario is standing right near/on top of the pipe.
		marioCenter := w.Player.X + w.Player.W/2
		pipeCenter := e.X + e.W/2
		if math.Abs(marioCenter-pipeCenter) < 26 {
			return
		}
		e.PiranhaTimer--
		if e.PiranhaTimer <= 0 {
			e.PiranhaPhase = 1
		}
	case 1: // Rising
		e.Y -= riseSpeed
		if e.Y <= exposedY {
			e.Y = exposedY
			e.PiranhaPhase = 2
			e.PiranhaTimer = 75
		}
	case 2: // Exposed chomping
		e.PiranhaTimer--
		if e.PiranhaTimer <= 0 {
			e.PiranhaPhase = 3
		}
	case 3: // Retracting
		e.Y += riseSpeed
		if e.Y >= hiddenY {
			e.Y = hiddenY
			e.PiranhaPhase = 0
			e.PiranhaTimer = 80
		}
	}
}

func (e *Enemy) Draw(screen *ebiten.Image, assets *asset.Manager, camX float64) {
	if e.State == EnemyDead {
		return
	}
	screenX := e.X - camX
	if screenX < -32 || screenX > float64(ScreenWidth)+32 {
		return
	}

	if e.Kind == EnemyPiranha {
		// Draw only the visible protruding slice above the pipe rim.
		visibleH := int(math.Round(e.BaseY - e.Y))
		if visibleH <= 0 {
			return
		}
		if visibleH > int(e.H) {
			visibleH = int(e.H)
		}
		key := "pakku1"
		if (e.AnimTick/10)%2 == 1 {
			key = "pakku2"
		}
		img := assets.Get(key)
		if img == nil {
			return
		}
		// Clip bottom portion that sits inside the pipe head.
		b := img.Bounds()
		clipRect := b
		clipRect.Max.Y = b.Min.Y + visibleH
		if clipRect.Dy() <= 0 {
			return
		}
		cropped := img.SubImage(clipRect).(*ebiten.Image)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(screenX, e.Y)
		screen.DrawImage(cropped, op)
		return
	}

	// Goomba rendering.
	if e.State == EnemySquashed {
		img := assets.Get("kuribouDead")
		if img != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(screenX, e.Y+8)
			screen.DrawImage(img, op)
		}
		return
	}

	key := "kuribou1"
	if (e.AnimTick/10)%2 == 1 {
		key = "kuribou2"
	}
	img := assets.Get(key)
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	if e.State == EnemyFlipped {
		op.GeoM.Scale(1, -1)
		op.GeoM.Translate(0, e.H)
	}
	op.GeoM.Translate(screenX, e.Y)
	screen.DrawImage(img, op)
}
